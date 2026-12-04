# Research: Resource Monitoring

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-03 no código-fonte vigente do Lima Desktop (`internal/lima`, `internal/platform`, `internal/inventory`, `internal/ui`), nos arquivos `/proc` e `statfs` do Linux AMD64 e nas convenções já validadas do Lima (**2.0.0** a **2.3.0**).

## R1. Host Metrics Collection Without External Dependencies

- **Finding**: O pacote `internal/platform` já lê `/proc/meminfo` (`HostMemory`) e `syscall.Statfs` (`FreeSpace`) no Linux usando exclusivamente a biblioteca padrão do Go (`os`, `syscall`), com fallback explícito (`ok = false`) em `resources_other.go` (`//go:build !linux`). Para monitoramento do host, faltam apenas:
  1. contadores de CPU em `/proc/stat` (linha `cpu ` com 8 campos principais: `user`, `nice`, `system`, `idle`, `iowait`, `irq`, `softirq`, `steal` — no kernel Linux, `guest` e `guest_nice` já vêm somados em `user` e `nice`, portanto **não** devem ser somados novamente ao total);
  2. memória disponível em `/proc/meminfo` (`MemAvailable`, disponível em todo Linux >= 3.14, com fallback `MemFree + Buffers + Cached` apenas se `MemAvailable` estiver ausente);
  3. capacidade total, utilizada e disponível do sistema de arquivos onde reside `LIMA_HOME` via `syscall.Statfs(dir, &stats)` (caminhando para o diretório pai mais próximo caso `LIMA_HOME` ainda não exista, igual a `FreeSpace`).
- **Decision**: Adicionar leitores somente leitura em `internal/platform` (`host_metrics_linux.go` e `host_metrics_other.go`), sem introduzir dependências externas (`gopsutil` etc.), preservando `GOOS=darwin` e `GOOS=windows` com retorno explícito `ok = false` (Princípios II e VII).
- **Alternatives considered**: Adotar `github.com/shirou/gopsutil` (rejeitado: adiciona dependência externa extensa com cgo/syscalls variados para um conjunto pequeno de métricas que a biblioteca padrão já atende no Linux de forma trivial e auditável); executar `top`/`free`/`df` no host via subprocesso (rejeitado: custo de fork/exec, variação de locale/flags e superfície de parsing desnecessária).

## R2. Single-Command Read-Only Guest Metrics Collection (`limactl shell --start=false`)

- **Finding**: O Lima não oferece comando nativo de métricas de uso interno do guest (`limactl list --json` informa apenas recursos alocados). As funcionalidades `001` (`GuestOS`), `015` (`GuestGraphics`) e `018` (`GuestAddresses`) já utilizam a interface oficial `limactl shell --start=false --workdir=/ <name> ...` com validação prévia via `ValidateName(name)` e limite rígido de saída (`StdoutLimit`).
  - No Linux (Ubuntu, Debian, Fedora e Alpine/BusyBox), todas as métricas da `022` estão disponíveis de forma portátil em `/proc` e no `df` POSIX:
    - `/proc/stat`: linha `cpu ` (contadores acumulados de CPU) e linhas `cpu0`, `cpu1`, ... (quantidade de vCPUs reconhecidas pelo guest);
    - `/proc/loadavg`: 3 primeiros campos (`1m`, `5m`, `15m`);
    - `/proc/meminfo`: `MemTotal`, `MemAvailable` (fallback `MemFree + Buffers + Cached`), `SwapTotal`, `SwapFree`;
    - `/proc/uptime`: 1º campo (segundos de atividade desde o boot);
    - `/proc/sys/kernel/osrelease`: versão do kernel sem exigir binário externo;
    - `LC_ALL=C df -P -k /`: formato POSIX (presente em GNU coreutils e BusyBox/Alpine), com `LC_ALL=C` evitando cabeçalhos/números localizados e consultando exclusivamente `/` (excluindo automaticamente `tmpfs`, `proc`, `sysfs` e pastas compartilhadas montadas em outros pontos).
- **Decision**: Coletar todas as métricas do guest Linux em **uma única chamada** `limactl shell --start=false --workdir=/ <name> sh -c <script constante>`, sem nenhuma interpolação de entrada do usuário, emitindo seções delimitadas por marcadores fixos (`===STAT===`, `===LOAD===`, `===MEM===`, `===UPTIME===`, `===KERNEL===`, `===ROOTFS===`). Cada subcomando termina com `|| true` para permitir **coleta parcial**: se uma fonte falhar, as demais métricas continuam válidas e somente a ausente fica `Not available`.
- **Alternatives considered**: Executar 5–6 chamadas `limactl shell` separadas por ciclo (rejeitado: multiplica em 6× o custo de subprocessos/SSH por ciclo, contra NFR-003); instalar agente ou usar APIs internas de guestagent do Lima (rejeitado: viola Princípio IV e *Out of Scope*).

## R3. Metric Calculation Semantics, Normalization and Counter-Reset Handling

- **Finding**:
  - **CPU % (host e guest):** a partir de duas amostras consecutivas `(prev, curr)` com `total = user + nice + system + idle + iowait + irq + softirq + steal` e `idle = idle + iowait`:
    - 1ª amostra (sem baseline): `CPUAvailable = false` (`Not available`, nunca `0%`);
    - `curr.Total <= prev.Total` ou `curr.Idle < prev.Idle` ou `deltaIdle > deltaTotal` (reinício de contadores ou reboot): descarta o percentual (`Not available`) e adota `curr` como nova baseline;
    - intervalo de tempo inválido (`deltaTime <= 0`, regressão de relógio ou lacuna superior a `maxSampleGap = 30s`, como retorno de suspensão do host): descarta o percentual (`Not available`) e adota `curr` como nova baseline;
    - caso válido: `percent = float64(deltaTotal - deltaIdle) / float64(deltaTotal) * 100`, limitado a `[0, 100]` (normalizado sobre a capacidade total do host ou sobre todas as vCPUs do guest).
    - Para o guest, também detecta reinicialização se `curr.Uptime < prev.Uptime` (caso o reboot aconteça entre dois ciclos de 5 s), forçando descarte do delta de CPU.
  - **Memória (host e guest):** `used = total - available` (com proteção contra underflow se `available > total`), `percent = float64(used) / float64(total) * 100`. Isso considera caches recuperáveis como memória disponível, alinhado à especificação.
  - **Swap (guest):** distingue explicitamente `SwapKnown == false` (`Not available`), `SwapKnown == true && SwapTotal == 0` (`None`, sem swap configurado) e `SwapTotal > 0` (`SwapUsed = SwapTotal - SwapFree`).
  - **Armazenamento (host `LIMA_HOME` e guest `/`):**
    - Em `statfs` (host) e `df -P -k /` (guest): `Used` representa blocos ocupados (`Blocks - Bfree` no `statfs`; coluna 3 em `df`), e `Available` representa blocos disponíveis para usuários não-root (`Bavail` no `statfs`; coluna 4 em `df`).
    - Percentual: `float64(used) / float64(used + available) * 100` (mesma fórmula do `df`, garantindo que `Available == 0` corresponda a `100%` mesmo com 5% reservados para root em `ext4`; fallback para `used / total` apenas se `used + available == 0 && total > 0`).
- **Decision**: Centralizar todas as funções de cálculo e validação como funções puras e determinísticas em `internal/inventory/monitoring.go`, facilitando 100% de cobertura unitária sem I/O (Princípio V e NFR-009).
- **Alternatives considered**: Calcular percentuais na camada `ui` ou `lima` (rejeitado: fragmentaria a regra de negócio e dificultaria testes determinísticos de transições de baseline e reset).

## R4. Real Host Disk Footprint (`st_blocks` vs Apparent Size)

- **Finding**: `internal/platform/size.go` (`DirSize`, usado em `012-instance-clone`) soma `info.Size()`, que é o **tamanho aparente/lógico** dos arquivos. Em discos *sparse* / *thin-provisioned* (`raw` ou `qcow2`), o tamanho aparente pode ser muito maior que o espaço efetivamente ocupado no disco do host. No Linux/Unix (`syscall.Stat_t`), `st.Blocks * 512` sempre representa o espaço real alocado em blocos de 512 bytes (como `du`), independentemente de `st.Blksize`. Além disso, deduplicar por `(st.Dev, st.Ino)` evita dupla contagem de hardlinks, e ignorar symlinks (`!entry.Type().IsRegular()`) preserva segurança e fidelidade.
- **Decision**: Criar `platform.AllocatedDirSize(dir string) (uint64, bool)` em `internal/platform/allocated_size_unix.go` (`//go:build unix`, reutilizável em Linux e macOS) e fallback `allocated_size_other.go` (`//go:build !unix` retornando `0, false`), sem alterar o contrato existente de `DirSize` (usado para estimativa conservadora de cópia em `Clone`). Na UI, exibir explicitamente o valor como espaço real do diretório da instância excluindo discos adicionais (`_disks/`).
- **Alternatives considered**: Reutilizar `DirSize` diretamente (rejeitado: violaria o requisito de distinguir espaço real alocado de provisionamento *thin*/*sparse*); executar `du -sb`/`du -sk` via subprocesso (rejeitado: desnecessário quando `WalkDir` + `Stat_t.Blocks` já existe na biblioteca padrão).

## R5. Polling Architecture, Isolation, Overhead and Clean Shutdown

- **Finding**:
  - A especificação define intervalo fixo inicial de **5 s**, ambos os monitoramentos **desabilitados por padrão**, coleta do guest **somente para a instância selecionada** (Linux e `Running`) e **zero** coletas periódicas quando desabilitado (`FR-015`, `SC-001`).
  - O `Window` já possui `w.ctx`, `w.cancel` e `w.group` (`sync.WaitGroup`) que cancelam e aguardam todas as leituras ao fechar a janela (`window.Close()`).
  - Timeouts menores que o intervalo de 5 s evitam sobreposição: `hostCollectTimeout = 2 * time.Second`, `guestCollectTimeout = 4 * time.Second`.
  - Cada coletor (Host e Instância) roda no máximo uma leitura por vez em sua própria goroutine dedicada (iniciada apenas quando habilitado e cancelada imediatamente ao desabilitar ou ao fechar a janela). Assim, se uma coleta demorar perto do timeout, o ciclo seguinte nunca se sobrepõe nem acumula fila.
  - Um número de geração monotônico (`generation uint64`) no `MonitorState` é incrementado em toda mudança de habilitação, troca de instância selecionada ou reinício/parada da instância, descartando qualquer resultado tardio/obsoleto (`FR-017`).
- **Overhead (NFR-003)**:
  - Coleta do host: 3 leituras locais em memória do kernel (`/proc/stat`, `/proc/meminfo`, `statfs`) a cada 5 s — custo sub-milissegundo, sem fork/exec.
  - Coleta da instância: 1 invocação `limactl shell --start=false` a cada 5 s apenas para a instância Linux selecionada (que reutiliza o `ControlMaster` SSH do Lima) + `AllocatedDirSize` no diretório da instância (~poucos arquivos). Com monitoramento desabilitado por padrão, overhead é estritamente zero.
- **Decision**: Implementar dois coletores independentes e canceláveis (`hostMonitor` e `instanceMonitor`) coordenados por `Window`, vinculados a `w.ctx`/`w.group` e protegidos por `generation` em `inventory.MonitorState`.
- **Alternatives considered**: Reutilizar o polling de 2 s de `limactl list` (rejeitado: acoplaria o inventário ao monitoramento, quebraria o intervalo de 5 s e o isolamento de falhas de `NFR-005`).

## R6. Preferences Storage and Validation (`002` FR-023 Extension)

- **Finding**: `fyne.Preferences` já armazena `theme` (`theme_choice.go`) e estado da barra de atividade (`activity_panel.go`). Armazenar as preferências de monitoramento como strings explícitas (`"enabled"` / `"disabled"`) sob chaves dedicadas (`"monitoring.host"` e `"monitoring.instance"`) permite detectar e ignorar valores desconhecidos ou corrompidos, revertendo sempre com segurança para o padrão `"disabled"` (ao contrário de `Preferences.Bool`, onde ausência e `false` não se distinguem de um texto inválido, embora também caia em `false`).
- **Decision**: Usar strings explícitas `"enabled"` / `"disabled"` com função pura `parseMonitoringPref(raw string) bool` que só retorna `true` para `"enabled"`; qualquer outro valor (vazio ou corrompido) retorna `false` (desabilitado). Ambos os pontos da UI (**Settings → Monitoring** e controles rápidos no diálogo **Resources** e na aba **Monitoring**) leem e gravam a mesma preferência através de um único método do `Window`, garantindo sincronização imediata (`FR-013`, `FR-014`).
- **Alternatives considered**: Arquivo JSON próprio em `$XDG_CONFIG_HOME` (rejeitado: duplicaria mecanismo de preferências que o Fyne já fornece e gerencia por plataforma, contra Princípio II).

## R7. UI Fit in `800 × 600` and `1024 × 768` (Fixed Tab Height & Dialog Sizing)

- **Finding**:
  - A barra superior atual tem: `[System][Light][Dark] | [Disks][Networks] | [Refresh][Settings][Help]`. Adicionar `[Resources]` (30×30 px) no grupo central acrescenta apenas ~34 px, cabendo com ampla folga em `800 px` de largura.
  - O quadro de abas do painel de detalhes usa `heightOf{reference: overview}` (`details_tabs.go`), fixando a altura em 3 linhas de campos (`~140 px`) e envolvendo abas maiores em `container.NewVScroll` (como `Storage` e `Network`).
  - A barra de títulos das abas terá 4 botões: `Overview`, `Storage (N)`, `Network (N)`, `Monitoring`. Em `800 × 600`, o painel direito tem ~420 px de largura; os 4 rótulos curtos cabem confortavelmente em uma linha horizontal.
  - Dentro da aba **Monitoring**, 1 linha compacta de controle/status (checkbox `Enable instance monitoring` + rótulo de status) seguida de uma grade textual de 3 colunas (3 linhas de células `caption + bold selectable label`, igual a `Overview`/`Network`) dentro de `container.NewVScroll` preserva a altura fixa da `019` FR-008 sem mover nada no painel e permite que cada célula evolua para clicável na `023`.
  - O diálogo modal **Resources** usa `showSizedDialog` no mesmo padrão de **Settings** (`680 × ~480`, com conteúdo em `container.NewVScroll`), garantindo que botões e conteúdo caibam em `800 × 600` e `1024 × 768` nos temas claro e escuro, com fechamento por `Esc`/`Close` devolvendo foco ao botão **Resources**.
- **Decision**: Seguir exatamente os padrões já testados em `details_tabs.go`, `details_network.go`, `settings_dialog.go` e `readability_test.go`, adicionando testes automatizados de encaixe em `800 × 600` e `1024 × 768` nos temas claro e escuro.
- **Alternatives considered**: Expandir a altura do quadro de abas quando `Monitoring` estiver selecionada (rejeitado: violaria `019` FR-008 e faria o painel saltar ao trocar de aba).

## R8. Security and Untrusted Guest Output

- **Finding**: A saída de `limactl shell` vem do sistema operacional convidado e pode conter caracteres de controle, sequências de escape ANSI, saída excessiva ou caminhos pessoais.
- **Decision**:
  - Validar o nome da instância com `lima.ValidateName` antes de montar argumentos; passar argumentos explícitos e separados (nunca interpolar o nome da instância no script shell).
  - Limitar a saída do comando do guest em `64 KiB` (`StdoutLimit`).
  - Tratar cada número com `strconv.ParseUint` / `strconv.ParseFloat` rejeitando `NaN`, `Inf` e valores negativos.
  - Sanitizar a versão do kernel com o sanitizador já existente em `internal/lima` (removendo caracteres de controle/ANSI, limitando a 80 caracteres) e aplicar `Redactor.Redact` em strings e mensagens de erro.
- **Alternatives considered**: Exibir saída bruta do guest na interface (rejeitado: viola Princípio I e `FR-021`).
