# Data Model: Resource Monitoring

**Feature**: [spec.md](spec.md) | **Research**: [research.md](research.md)

## 1. Platform Layer (`internal/platform`)

Estruturas de leitura local de baixo nível, somente leitura e isoladas por plataforma (`//go:build linux` / `unix` com fallbacks explícitos retornando `ok = false`).

### `CPUTicks`
- `Total uint64` — soma dos 8 campos de `/proc/stat` (`user + nice + system + idle + iowait + irq + softirq + steal`).
- `Idle uint64` — soma de `idle + iowait`.

### `MemoryStats`
- `Total uint64` — memória total em bytes (`MemTotal`).
- `Available uint64` — memória disponível para novas alocações em bytes (`MemAvailable`, ou fallback `MemFree + Buffers + Cached`).

### `FilesystemUsage`
- `Total uint64` — capacidade total do sistema de arquivos em bytes (`Blocks * Bsize`).
- `Used uint64` — espaço ocupado em bytes (`(Blocks - Bfree) * Bsize`).
- `Available uint64` — espaço disponível para o usuário corrente em bytes (`Bavail * Bsize`).

### `HostSample`
- `LogicalCPUs int` — quantidade de CPUs lógicas (`runtime.NumCPU()`).
- `CPU CPUTicks`, `CPUKnown bool`
- `Memory MemoryStats`, `MemoryKnown bool`
- `Storage FilesystemUsage`, `StorageKnown bool`

### `AllocatedDirSize(dir string) (uint64, bool)`
- Soma de `st_blocks * 512` dos arquivos regulares em `dir`, sem seguir symlinks e deduplicando hardlinks por `(st_dev, st_ino)`. Retorna `(0, false)` se o caminho não for absoluto, não puder ser lido ou em plataformas `!unix`.

---

## 2. Lima Integration Layer (`internal/lima`)

### `GuestCPUTicks`
- `Total uint64` — soma dos 8 campos da linha `cpu ` em `/proc/stat`.
- `Idle uint64` — `idle + iowait`.

### `GuestLoadAverage`
- `One float64`
- `Five float64`
- `Fifteen float64`

### `GuestMemorySample`
- `Total uint64`
- `Available uint64`
- `SwapTotal uint64`
- `SwapFree uint64`
- `SwapKnown bool` — diferencia swap ausente confirmado (`SwapKnown && SwapTotal == 0`) de leitura indisponível (`!SwapKnown`).

### `GuestStorageSample`
- `Total uint64` — bytes totais do sistema de arquivos raiz (`/`).
- `Used uint64` — bytes utilizados em `/`.
- `Available uint64` — bytes disponíveis em `/`.

### `GuestMetricsSample`
- `CPU GuestCPUTicks`, `CPUKnown bool`
- `VCPUs int`, `VCPUsKnown bool` — quantidade de linhas `cpu<N>` em `/proc/stat`.
- `Load GuestLoadAverage`, `LoadKnown bool`
- `Memory GuestMemorySample`, `MemoryKnown bool`
- `RootStorage GuestStorageSample`, `RootStorageKnown bool`
- `Kernel string`, `KernelKnown bool` — sanitizado (sem controle/ANSI, até 80 caracteres) e redigido.
- `UptimeSeconds float64`, `UptimeKnown bool` — segundos finitos `>= 0`.

**Validation Rules**:
- Rejeitar qualquer comando se `ValidateName(name) != nil`.
- Aceitar amostra parcial desde que pelo menos um campo `*Known` seja `true`; se nenhum campo puder ser interpretado, retornar erro estruturado (`unreadableOutput`).
- Valores numéricos negativos, `NaN`, `Inf` ou com overflow invalidam apenas a métrica afetada (`*Known = false`).

---

## 3. Domain & State Layer (`internal/inventory`)

### `CollectionStatus` (enum)
Valores explícitos e mutuamente exclusivos:
- `MonitorDisabled` — monitoramento desabilitado nas preferências.
- `MonitorIdle` — sem alvo elegível (ex.: nenhuma instância selecionada).
- `MonitorNotRunning` — instância selecionada em estado diferente de `Running` e diferente de `Starting` (ex.: `Stopped`, `Broken`).
- `MonitorStarting` — instância selecionada em inicialização (`Starting`) ou recém-iniciada aguardando acessibilidade.
- `MonitorUnsupportedOS` — instância selecionada não é Linux (`Windows`, `FreeBSD` ou desconhecido).
- `MonitorCollecting` — coleta inicial em andamento, ainda sem amostra válida.
- `MonitorCurrent` — última coleta concluída com sucesso.
- `MonitorStale` — coleta mais recente falhou, mantendo a última amostra válida anterior acompanhada do horário e do erro.
- `MonitorFailed` — falha de coleta sem amostra válida anterior.

### `MetricPercent`
- `Value float64` — percentual normalizado `[0, 100]`.
- `Known bool` — `false` na 1ª amostra temporal, após reset de contadores ou falha.

### `MemoryUsage`
- `Total uint64`
- `Used uint64` — `Total - Available` (clamped `>= 0`).
- `Available uint64`
- `Percent float64`
- `Known bool`

### `SwapUsage`
- `Total uint64`
- `Used uint64`
- `Known bool` — `true` com `Total == 0` indica explicitamente ausência de swap (`None`).

### `StorageUsage`
- `Total uint64`
- `Used uint64`
- `Available uint64`
- `Percent float64` — `Used / (Used + Available) * 100` (fallback `Used / Total * 100` se `Used + Available == 0 && Total > 0`).
- `Known bool`

### `HostSnapshot`
- `Enabled bool`
- `Status CollectionStatus`
- `LogicalCPUs int`, `LogicalCPUsKnown bool`
- `CPUPercent MetricPercent`
- `Memory MemoryUsage`
- `Storage StorageUsage`
- `LastUpdated time.Time` (zero se nunca coletado com sucesso)
- `Error string` (mensagem estruturada/redigida quando `Status` for `MonitorStale` ou `MonitorFailed`)

### `AllocationSummary`
- `InstancesKnown bool` — `false` quando o inventário do Lima não estiver disponível.
- `TotalInstances int`
- `RunningInstances int`
- `StoppedInstances int`
- `RunningCPUs int`, `RunningCPUsPartial bool`
- `RunningMemory uint64`, `RunningMemoryPartial bool`
- `HostCPUs int`, `HostCPUsKnown bool`
- `HostMemory uint64`, `HostMemoryKnown bool`
- `CPUsOvercommitted bool` — `HostCPUsKnown && RunningCPUs > HostCPUs`
- `MemoryOvercommitted bool` — `HostMemoryKnown && RunningMemory > HostMemory`

### `InstanceMonitorSnapshot`
- `Enabled bool`
- `InstanceName string`
- `Status CollectionStatus`
- `CPUPercent MetricPercent`
- `GuestVCPUs int`, `GuestVCPUsKnown bool`
- `Load lima.GuestLoadAverage`, `LoadKnown bool`
- `Memory MemoryUsage`
- `Swap SwapUsage`
- `RootStorage StorageUsage`
- `HostDiskBytes uint64`, `HostDiskKnown bool` — espaço real em blocos do diretório da instância no host (excluindo discos adicionais).
- `Kernel string`, `KernelKnown bool`
- `Uptime time.Duration`, `UptimeKnown bool`
- `LastUpdated time.Time`
- `Error string`

### `MonitorState` (thread-safe, `sync.Mutex`)
Mantém em memória estritamente o estado atual e a baseline anterior (NFR-004):
- **Host**: `hostEnabled`, `hostGen uint64`, `hostPrevCPU`, `hostPrevAt time.Time`, `hostHasPrev bool`, `host HostSnapshot`.
- **Instance**: `instanceEnabled`, `instanceGen uint64`, `selectedName`, `selectedState`, `selectedOS`, `selectedDir`, `guestPrevCPU`, `guestPrevUptime`, `guestPrevAt time.Time`, `guestHasPrev bool`, `instance InstanceMonitorSnapshot`.

### State Transitions (`MonitorState`)
1. `SetHostEnabled(false)` → `hostGen++`, limpa `hostPrev*` e amostra atual, `Status = MonitorDisabled`.
2. `SetHostEnabled(true)` → `hostGen++`, limpa `hostPrev*`, `Status = MonitorCollecting`.
3. `SetInstanceEnabled(false)` → `instanceGen++`, limpa `guestPrev*` e amostra atual, `Status = MonitorDisabled`.
4. `SetInstanceEnabled(true)` → `instanceGen++`, limpa `guestPrev*`, recalcula status conforme instância selecionada (`MonitorIdle`, `MonitorNotRunning`, `MonitorStarting`, `MonitorUnsupportedOS` ou `MonitorCollecting`).
5. `SelectInstance(instance *lima.Instance)` → se mudou o nome da instância, `instanceGen++`, limpa `guestPrev*` e métricas da instância anterior, e calcula o status inicial da nova seleção.
6. `ObserveInstances(instances []lima.Instance)` → acompanha o ciclo de vida da instância selecionada:
   - removida da lista → `instanceGen++`, limpa métricas e baseline, `Status = MonitorIdle`;
   - deixou de ser `Running` (ex.: `Stopped`) → `instanceGen++`, limpa métricas do guest e baseline (`Status = MonitorNotRunning` ou `MonitorStarting`), preservando apenas o que couber quando reavaliado (footprint no host);
   - mudou de `Stopped`/`Starting` para `Running` → `instanceGen++`, limpa baseline, `Status = MonitorCollecting` (se Linux e habilitado).
7. `RecordHost(gen, sample, err, now)`:
   - se `!hostEnabled || gen != hostGen` → ignora (amostra obsoleta, FR-017);
   - se `err != nil` → se `LastUpdated` não é zero, `Status = MonitorStale` + `Error`; senão `Status = MonitorFailed` + `Error`;
   - se `err == nil` → calcula CPU % comparando com `hostPrevCPU` (respeitando `maxSampleGap = 30s` e monotonicidade), atualiza baseline, `LastUpdated = now`, `Status = MonitorCurrent`, limpa `Error`.
8. `RecordInstance(name, gen, guestSample, guestErr, hostDisk, hostDiskKnown, now)`:
   - se `!instanceEnabled || gen != instanceGen || name != selectedName` → ignora (amostra obsoleta, FR-017);
   - atualiza `HostDiskBytes`/`HostDiskKnown` independentemente do guest;
   - se a instância não for elegível para guest (`NotRunning`, `Starting`, `UnsupportedOS`), mantém o status apropriado sem registrar erro falso;
   - se `guestErr != nil` → se `LastUpdated` não é zero, `Status = MonitorStale` + `Error`; senão `Status = MonitorFailed` + `Error`;
   - se `guestErr == nil` → detecta reboot (`UptimeKnown && prevUptimeKnown && currUptime < prevUptime`) ou reset de contador/salto temporal (`> 30s` ou `<= 0`) descartando CPU % e redefinindo baseline; atualiza métricas disponíveis, `LastUpdated = now`, `Status = MonitorCurrent`, limpa `Error`.

---

## 4. UI Preferences (`internal/ui`)

### `MonitoringPreferences`
- `HostEnabled bool` — chave `"monitoring.host"`, valores válidos `"enabled"` / `"disabled"`, padrão `false`.
- `InstanceEnabled bool` — chave `"monitoring.instance"`, valores válidos `"enabled"` / `"disabled"`, padrão `false`.
- Qualquer valor desconhecido lido de `fyne.Preferences` é tratado como `false` (desabilitado).
