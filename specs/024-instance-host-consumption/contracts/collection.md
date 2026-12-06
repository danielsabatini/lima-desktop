# Contract: Host Process Attribution and Consumption Collection

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

## 1. Platform Process Attribution (`internal/platform`)

### Security & PID File Validation (Linux)
1. O diretório da instância `target.Dir` MUST ser um caminho absoluto válido (`os.Lstat`, deve ser diretório real e não symlink, pertencente ao UID atual `os.Getuid()`).
2. Se `<target.Dir>/boot-session.tmp` existir:
   - MUST ser arquivo regular (não symlink), `<= 128` bytes, pertencente ao UID atual.
   - Seu conteúdo (`strings.TrimSpace`) MUST ser igual a `/proc/sys/kernel/random/boot_id` (`strings.TrimSpace`); se diferir, todos os arquivos PID desse diretório são considerados obsoletos de um boot anterior (`FoundAny = false`, `Limitation = "PID files belong to an earlier host boot."`).
3. Os arquivos PID candidatos no diretório da instância são exclusivamente:
   - `ha.pid` (`hostagent`);
   - `<target.VMType>.pid` (quando `target.VMType` for identificador seguro `[a-z0-9._-]+`, ex.: `qemu.pid`);
   - `<name>.drv.pid` (arquivos regulares terminados em `.drv.pid` diretamente em `target.Dir`, para drivers externos).
4. Para cada arquivo PID candidato:
   - `os.Lstat` MUST confirmar arquivo regular (`Mode().IsRegular()`), tamanho `<= 64` bytes e `stat.Uid == os.Getuid()`.
   - Conteúdo parseado como inteiro positivo `> 1`.
5. **Proibição de heurística por nome**: nenhum processo é atribuído apenas pelo nome do executável (`comm` / `cmdline`).

### Process Tree & Metrics Reading (`/proc`)
- Em uma única varredura dos diretórios numéricos `/proc/<pid>` pertencentes ao UID atual (`stat.Uid == os.Getuid()`):
  - Lê `/proc/<pid>/stat`, localizando o último `)` para extrair com segurança `ppid`, `utime`, `stime` e `starttime`.
  - Constrói o grafo `ppid -> []childPID`.
- Para cada instância alvo:
  - Parte dos PIDs raiz validados encontrados nos arquivos PID (que realmente existam na tabela de processos do usuário atual) e expande por busca em largura (`BFS`) todos os processos descendentes na árvore do usuário (capturando `qemu`, `virtiofsd`, `swtpm`, `ssh` etc., sem depender dos nomes).
  - Verifica completude: se `ha.pid` existir no disco mas seu PID não estiver vivo na tabela, ou se houver erro de leitura em algum processo da árvore, marca `Complete = false`.
  - Para cada PID da árvore da instância:
    - Tenta ler `/proc/<pid>/smaps_rollup` (`Pss:` em KiB `* 1024`).
    - Se `smaps_rollup` estiver indisponível ou ilegível, faz fallback para `/proc/<pid>/statm` (`fields[1] * os.Getpagesize()`) e rebaixa `MemoryMethod` para `MemoryMethodRSS`.
- Lê também a linha `cpu ` de `/proc/stat` (`HostCPUTicks`) e `runtime.NumCPU()`.

### Non-Linux / Unsupported Driver Fallback
- Em `process_metrics_other.go` (`//go:build !linux`): `ReadHostProcessesSample` retorna `Supported = false` e `Limitation = "Instance host process attribution is currently supported on Linux only."`.
- Para drivers desconhecidos onde nenhum arquivo PID exista e `VMType != "qemu"` e `VMType != ""`: quando não houver PIDs encontrados, retorna `Supported = false` / `Unavailable` com explicação clara (`"No validated Lima PID files found for this instance."`).

## 2. Domain Calculation & Accuracy Rules (`internal/inventory`)

- **Host CPU %**: `hostPct = clamp(float64(deltaProcTicks) / float64(deltaHostTicks) * 100, 0, 100)`.
- **Equivalent CPUs**: `equivalentCPUs = (hostPct / 100) * float64(logicalCPUs)`.
- **Baseline invalidation**:
  - 1ª amostra → `CPUPercent.Known = false`;
  - Qualquer mudança no conjunto de PIDs ou mudança de `starttime` de qualquer PID → `CPUPercent.Known = false` e reinicia baseline;
  - `deltaHostTicks <= 0` ou `gap <= 0` ou `gap > MaxGapForInterval(interval)` → `CPUPercent.Known = false` e reinicia baseline.
- **Accuracy precedence**:
  - `Unavailable` > `Partial` > `Estimated` > `Exact`.
- **Aggregated consumption (`Resources`)**:
  - Executa apenas quando **Host monitoring** está habilitado e `InstancesKnown == true`.
  - Quando `RunningCount == 0`: `AccuracyExact`, CPU `0.0% of host (0.0 CPUs)`, memória `0 B`.
  - Quando `RunningCount > 0`: soma instâncias com leitura válida e propaga `Partial` caso qualquer instância em execução esteja sem leitura completa (`MeasuredCount < RunningCount` ou alguma instância `Partial` ou sem CPU válida após estabilização inicial).
