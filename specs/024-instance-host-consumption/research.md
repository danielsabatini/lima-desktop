# Research: Instance Host Resource Consumption

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-04 na documentação oficial do Lima ([Internal data structure](https://lima-vm.io/docs/dev/internals/)), no código-fonte oficial do Lima (`v2.0.0` e `v2.3.0`: `pkg/limatype/filenames/filenames.go`, `pkg/store/instance.go`, `pkg/driver/qemu/qemu_driver.go`), em `/proc/self/stat`, `/proc/self/smaps_rollup`, `/proc/sys/kernel/random/boot_id` e nos arquivos reais de `~/.lima/lab-0` neste host Linux AMD64.

## R1. Reliable Process Attribution via Lima PID Files and OS Process Tree (Principle IV Justification)

- **Finding**: `limactl list --json` não inclui `HostAgentPID` nem `DriverPID` (`json:"-"` em `pkg/store/instance.go`). Entretanto, a documentação oficial do Lima (`docs/dev/internals/` e `pkg/limatype/filenames/filenames.go`, idênticos em `2.0.0` e `2.3.0`) define os arquivos de PID gravados no diretório da instância enquanto ela está ativa:
  - `ha.pid`: PID do processo `hostagent`;
  - `<vmType>.pid` (ex.: `qemu.pid`, `vz.pid`): PID do processo do driver/hipervisor;
  - `<driver>.drv.pid` (opcional): PID de servidor gRPC de driver externo.
  Além disso, `pkg/driver/qemu/qemu_driver.go` mostra que processos auxiliares (`virtiofsd`, `swtpm`) são iniciados pelo próprio `hostagent` como processos filhos no sistema operacional.
  Em instâncias Lima >= 2.1 (verificado em `~/.lima/lab-0/boot-session.tmp`), o Lima grava também `boot-session.tmp` contendo o UUID de `/proc/sys/kernel/random/boot_id` para invalidar PIDs de boots anteriores do computador.
- **Constitution Principle IV Justification**: O Princípio IV proíbe depender de arquivos internos sem contrato público estável sem justificativa documentada. A leitura dos arquivos PID é justificada aqui exatamente como `serial.sock` (`008`) e `vncdisplay`/`vncpassword` (`015`) porque: (1) não existe subcomando `limactl` nem campo em `limactl list --json` que exponha os PIDs ou o consumo no host por instância; (2) os arquivos `ha.pid` e `<vmType>.pid` constam na documentação oficial `Internal data structure` do Lima; (3) associar processos por nome do executável (`qemu-system-*`) é ambíguo e proibido pela especificação; e (4) toda leitura fica isolada em `internal/platform`, validada contra symlinks e titularidade do usuário corrente (`stat.Uid == os.Getuid()`), com degradação explícita para `Not available` caso um driver futuro mude ou omita esses arquivos.
- **Decision**:
  1. Validar `<instance.Dir>` (absoluto, diretório real, sem symlink, pertencente ao UID atual).
  2. Se `boot-session.tmp` existir como arquivo regular do usuário, conferir que seu conteúdo coincide com `/proc/sys/kernel/random/boot_id`; se divergir, rejeitar os arquivos PID como obsoletos (`Unavailable`).
  3. Ler `ha.pid`, `<vmType>.pid` (quando `vmType != ""`) e eventuais `*.drv.pid` regulares no diretório da instância, recusando symlinks, tamanhos > 64 bytes, PIDs `<= 0` e UIDs diferentes de `os.Getuid()`.
  4. Percorrer `/proc/<pid>/stat` dos processos do usuário corrente (somente UID atual, evitando varredura privilegiada) para construir a subárvore descendente enraizada nos PIDs validados da instância (`ppid` em `/proc/<pid>/stat`), coletando também `qemu`, `hostagent`, `virtiofsd`, `swtpm` e filhos diretos/indiretos sem nenhuma heurística por nome.
  5. Para instâncias ainda sem driver suportado ou fora do Linux (`!linux`), retornar `Accuracy: Unavailable` com explicação clara.
- **Alternatives considered**: Buscar processos por `cmdline` contendo o nome da instância ou caminho (rejeitado: frágil se houver nomes prefixados ou caracteres especiais, além de proibido pela especificação como heurística ambígua); executar `limactl` adicional ou `ps` (rejeitado: `limactl` não expõe PIDs e `ps` adicionaria custo de subprocesso).

## R2. Linux `/proc/<pid>/stat` Parsing, CPU Reference and PID Reuse Protection

- **Finding**:
  - Em `/proc/<pid>/stat`, o campo 2 (`comm`) vem entre parênteses e pode conter espaços ou `)`. Usar `strings.LastIndexByte(line, ')')` localiza com segurança os campos posteriores a partir do índice 0 (`state`), sendo `ppid` no índice `1`, `utime` no índice `11`, `stime` no índice `12` e `starttime` no índice `19`.
  - No kernel Linux, `utime + stime` já inclui todas as threads do processo, e `starttime` (em ticks desde o boot) identifica unicamente a instância daquele PID (impedindo misturar um processo novo com um antigo caso o SO reutilize o mesmo PID).
  - Na mesma leitura no host, lê-se a linha agregada `cpu ` de `/proc/stat` (total de ticks em todas as `LogicalCPUs` do computador) e `runtime.NumCPU()`.
  - **Cálculo e referência clara**:
    - `hostPercent = clamp(float64(deltaProcTicks) / float64(deltaHostTotalTicks) * 100, 0, 100)` (fração da capacidade total do host, garantindo que a soma das instâncias nunca ultrapasse 100%).
    - `equivalentCPUs = (hostPercent / 100) * float64(logicalCPUs)` (núcleos lógicos individuais equivalentes, ex.: `12.5% of host · 1.0 CPUs`).
  - Se o conjunto de `(pid, starttime)` mudar entre duas amostras consecutivas (ex.: restart da instância ou saída de processo filho) ou `deltaHostTotalTicks <= 0` ou `gap > maxGap`, a variação de CPU daquele ciclo é descartada (`CPUKnown = false`) e a nova baseline é gravada.
- **Decision**: Implementar o leitor e construtor de árvore de processos do usuário em `internal/platform/process_metrics_linux.go` (`//go:build linux`) e fallback explícito em `internal/platform/process_metrics_other.go` (`//go:build !linux`), mantendo o cálculo puro de delta e precisão em `internal/inventory/monitoring_host_processes.go`.
- **Alternatives considered**: Usar `syscall.Getrusage` (rejeitado: só funciona para o próprio processo ou seus filhos diretos, não para processos do Lima iniciados fora ou em sessões separadas).

## R3. Memory Accounting Without Shared-Page Double Counting (PSS vs RSS)

- **Finding**: Em Linux >= 4.14 (verificado localmente em `/proc/self/smaps_rollup`), cada processo do usuário corrente expõe `Pss:` (*Proportional Set Size*, em KiB), que divide páginas compartilhadas proporcionalmente entre os processos que as mapeiam. Somar `Pss` entre `qemu`, `hostagent` e `virtiofsd` — e entre múltiplas instâncias — elimina a dupla contagem de bibliotecas e páginas compartilhadas.
- **Decision**:
  - Tentar `/proc/<pid>/smaps_rollup` (`Pss:`): se todos os processos esperados (ao menos o `hostagent` ou o processo do driver quando `ha.pid` e `<vmType>.pid` existirem) tiverem `Pss` lido com sucesso, classificar como `Exact`.
  - Se `smaps_rollup` falhar para algum processo, usar fallback `/proc/<pid>/statm` (`VmRSS = pages * os.Getpagesize()`) e classificar como `Estimated` (`"Shared memory pages may be counted multiple times (PSS unavailable)."`).
  - Se algum processo esperado estiver ausente ou ilegível, mas pelo menos um processo da árvore for lido com sucesso, classificar como `Partial`.
  - Se nenhum processo puder ser associado ou lido, classificar como `Unavailable`.
- **Alternatives considered**: Somar `VmRSS` diretamente (rejeitado: superestima memória quando processos auxiliares compartilham bibliotecas ou páginas com o host/outras VMs, violando o princípio de evitar dupla contagem).

## R4. Low-Overhead Single-Scan Process Tree Aggregation

- **Finding**: Na visão **Resources** (com **Host monitoring** habilitado), é preciso medir o consumo agregado de **todas** as instâncias `Running`. Escanear `/proc` uma vez por instância multiplicaria I/O. Em vez disso, ler uma única vez os processos do usuário corrente em `/proc` (`readUserProcessTable()`, ignorando diretórios não numéricos e processos cujo UID != `os.Getuid()`) constrói o mapa `pid -> {ppid, utime+stime, starttime}` em um único passo (~poucas dezenas de processos do usuário) e permite resolver a árvore de **todas** as instâncias `Running` em memória em < 1 ms!
- **Decision**: Criar `platform.ReadHostProcessesSample(limaHome string, instances []ProcessTarget)` que faz **uma única leitura** de `/proc/stat` + tabela de processos do usuário e lê `smaps_rollup` apenas para os PIDs realmente vinculados às instâncias alvo!
  - Quando **Host monitoring** está habilitado, `collectHostOnce` chama também a coleta de processos no host para todas as instâncias `Running` do inventário atual (sem `limactl shell`, zero custo dentro das VMs!) e atualiza `AggregatedInstanceConsumption` no `MonitorState`.
  - Quando **Instance monitoring** está habilitado e `Host monitoring` está desabilitado, `collectInstanceHostOnce` lê apenas para a instância selecionada (usando o mesmo helper seguro em `platform`), garantindo que nenhuma coleta periódica de outras instâncias ocorra desnecessariamente.
- **Alternatives considered**: Rodar uma goroutine separada por instância ligada (rejeitado: desnecessário e multiplicaria varreduras em `/proc`).

## R5. UI Integration Preserving Fixed Tab Height and Readability

- **Finding**:
  - Na aba **Monitoring** (`internal/ui/details_monitoring.go`), a grade 4×3 atual cabe confortavelmente dentro do `container.NewVScroll` com altura fixa (`heightOf{reference: overview}`).
  - Acrescentar uma 5ª linha à grade (`Host CPU ↗`, `Host memory ↗`, spacer ou `Host disk used` reorganizado) — ou **Row 4**: `Host CPU ↗`, `Host memory ↗`, `Host disk used`; **Row 5**: `Kernel`, `Uptime`, `Last updated` — agrupa logicamente todo o impacto no host na mesma linha, mantém 100% textual, preserva a altura fixa do quadro de abas (`019` FR-008) e permite abrir os gráficos de **Host CPU** (`ChartInstanceHostCPU`) e **Host memory** (`ChartInstanceHostMemory`) via `metricTrigger`!
  - Para convidados não-Linux em execução (`MonitorUnsupportedOS`) com associação de host válida, a grade permanece visível exibindo `Linux guests only` na nota, `Not available` nos campos do guest, e valores reais em `Host CPU ↗`, `Host memory ↗` e `Host disk used` (`FR-007`).
  - No diálogo **Resources** (`internal/ui/resources_dialog.go`), a seção **Instances summary** ganha 2 células na 2ª linha da grade (`Instances host CPU`, `Instances host memory`) e uma nota explicando parcialidade/limitações quando `Accuracy != Exact`. Mantendo `body` em `container.NewVScroll` e layout compacto, o diálogo continua cabendo perfeitamente em `800 × 600` e `1024 × 768` claro/escuro.
- **Decision**: Seguir exatamente o padrão visual de `metricTrigger`, `timeSeriesChart` e `resourcesDialog` já validados na `022` e `023`, estendendo `ChartMetric` com `ChartInstanceHostCPU` e `ChartInstanceHostMemory`.
- **Alternatives considered**: Criar uma 5ª aba para consumo no host (rejeitado: fragmentaria a experiência de monitoramento e apertaria a barra de títulos das abas em `800 × 600`).
