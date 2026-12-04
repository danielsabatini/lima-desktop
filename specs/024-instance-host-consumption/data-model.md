# Data Model: Instance Host Resource Consumption

**Feature**: [spec.md](spec.md) | **Research**: [research.md](research.md)

## 1. Platform Layer (`internal/platform`)

### `ProcessTarget`
Identifica uma instância cujo consumo de processos no host será medido:
- `Name string`
- `Dir string` — caminho absoluto do diretório da instância.
- `VMType string` — driver de virtualização (`"qemu"`, `"vz"`, etc.) para localizar `<vmType>.pid`.

### `ProcessTick`
Identidade imutável e contadores de CPU de um processo no host:
- `PID int`
- `StartTime uint64` — campo `starttime` de `/proc/<pid>/stat` (detecta reutilização de PID).
- `CPUTicks uint64` — soma `utime + stime` em ticks do kernel.

### `ProcessMemoryKind` (enum)
- `MemoryMethodNone`
- `MemoryMethodPSS` — `/proc/<pid>/smaps_rollup` (`Pss:`, sem dupla contagem de páginas compartilhadas).
- `MemoryMethodRSS` — fallback `/proc/<pid>/statm` (`VmRSS`, pode contar páginas compartilhadas).

### `InstanceProcessSample`
Medição bruta de processos no host para uma instância:
- `Supported bool` — `false` em `!linux` ou driver sem suporte conhecido de PID.
- `FoundAny bool` — `true` se ao menos um processo da árvore validada foi lido.
- `Complete bool` — `true` se todos os processos esperados (PIDs raiz presentes e árvore legível) foram lidos.
- `Processes []ProcessTick` — ordenado por PID para comparação determinística entre amostras.
- `MemoryBytes uint64`
- `MemoryMethod ProcessMemoryKind`
- `Limitation string` — explicação legível quando `!Supported`, `!Complete` ou `MemoryMethod == MemoryMethodRSS`.

### `HostProcessSnapshot`
Resultado de uma única varredura no host para um conjunto de instâncias:
- `HostCPUTicks uint64`, `HostCPUKnown bool` — total de ticks da linha `cpu ` em `/proc/stat`.
- `LogicalCPUs int`
- `Instances map[string]InstanceProcessSample`

---

## 2. Domain & History Layer (`internal/inventory`)

### `MeasurementAccuracy` (enum)
Classificação explícita de confiabilidade exigida por `FR-003`:
- `AccuracyUnavailable` (`"unavailable"`) — associação impossível ou sem suporte (`Not available`).
- `AccuracyExact` (`"exact"`) — todos os processos esperados lidos com PSS sem dupla contagem.
- `AccuracyPartial` (`"partial"`) — leitura incompleta da árvore de processos ou agregado com instâncias sem leitura completa.
- `AccuracyEstimated` (`"estimated"`) — fallback via RSS quando PSS não está disponível.

### `InstanceHostConsumption`
Consumo atual no host atribuível a uma instância:
- `CPUPercent MetricPercent` — `%` da capacidade total do computador (`0%`–`100%`).
- `EquivalentCPUs float64`, `EquivalentCPUsKnown bool` — núcleos lógicos equivalentes (`(CPUPercent / 100) * LogicalCPUs`).
- `MemoryBytes uint64`, `MemoryKnown bool`
- `Accuracy MeasurementAccuracy`
- `Limitation string` — descrição legível quando `Accuracy != AccuracyExact` (ex.: `"RSS fallback used; shared memory pages may be counted."`, `"PID files unavailable for this instance."`, etc.).

### `AggregatedInstanceConsumption`
Consumo agregado efetivo de todas as instâncias em execução no diálogo **Resources**:
- `RunningCount int` — quantidade total de instâncias em execução.
- `MeasuredCount int` — quantidade de instâncias em execução com leitura válida.
- `CPUPercent MetricPercent`
- `EquivalentCPUs float64`, `EquivalentCPUsKnown bool`
- `MemoryBytes uint64`, `MemoryKnown bool`
- `Accuracy MeasurementAccuracy`
- `Limitation string`

### `ChartMetric` (extensions in `internal/inventory/monitoring_history.go`)
- `ChartInstanceHostCPU` (`"instance-host-cpu"`) — `% of host` (`0`–`100%`).
- `ChartInstanceHostMemory` (`"instance-host-memory"`) — memória no host em bytes (auto-escalado em IEC `B`–`TiB`).

### `InstanceMonitorSnapshot` (extended fields)
- `HostConsumption InstanceHostConsumption` — consumo atual de CPU e memória no host atribuível à instância selecionada.

### `AllocationSummary` (extended fields)
- `EffectiveConsumption AggregatedInstanceConsumption` — consumo agregado efetivo das instâncias em execução (preenchido quando **Host monitoring** estiver habilitado; separado dos campos `RunningCPUs` / `RunningMemory` de recursos configurados).

### `MonitorState` (extensions in `internal/inventory/monitoring.go`)
- Baselines anteriores de processos por instância (`prevInstanceProcs map[string]instanceProcBaseline`), contendo:
  - `hostTotalTicks uint64`
  - `procs map[int]uint64` (`pid -> lastCPUTicks`)
  - `starts map[int]uint64` (`pid -> starttime`)
- **Regras de cálculo e transição**:
  1. Se `!sample.Supported`: limpa baseline da instância, retorna `AccuracyUnavailable`.
  2. Se `!sample.FoundAny`: limpa baseline, retorna `AccuracyUnavailable`.
  3. **Memória**: `MemoryBytes = sample.MemoryBytes`, `MemoryKnown = true`.
  4. **CPU**: compara `sample.Processes` com `prev.procs` / `prev.starts` e `hostTotalTicks`:
     - se `!hasPrev` ou algum PID mudou `starttime` ou o conjunto de PIDs mudou ou `currHostTicks <= prevHostTicks` ou `gap > maxGap`: `CPUPercent.Known = false`, atualiza baseline e grava lacuna em `ChartInstanceHostCPU`.
     - caso contrário: soma `deltaProcTicks` (rejeitando qualquer `curr < prev`), calcula `hostPct = clamp(float64(deltaProcTicks)/float64(deltaHostTicks)*100, 0, 100)` e `equivalentCPUs = (hostPct/100)*float64(logicalCPUs)` e grava ponto em `ChartInstanceHostCPU`.
  5. **Accuracy**:
     - `!sample.Complete` → `AccuracyPartial`;
     - `sample.MemoryMethod == MemoryMethodRSS` → `AccuracyEstimated`;
     - caso contrário → `AccuracyExact`.
  6. Grava ponto (ou lacuna se indisponível) em `ChartInstanceHostMemory` (`HistoryStore`) e em `ChartInstanceHostCPU`.
  7. Ao desligar (`Stopped` / `Broken`) ou excluir instância: limpa baselines de processos da instância, marca lacuna ao desligar (mantendo histórico retido até expirar) e limpa imediatamente o histórico ao excluir.
  8. No agregado de `HostSnapshot` (`RecordHost` + `RecordHostProcesses`):
     - soma `MemoryBytes` de todas as instâncias `Running` com `MemoryKnown == true`;
     - soma `CPUPercent.Value` e `EquivalentCPUs` de todas as instâncias `Running` com `CPUPercent.Known == true`;
     - se `RunningCount == 0`: `AccuracyExact`, `MemoryBytes = 0`, `MemoryKnown = true`, `CPUPercent = MetricPercent{Value: 0, Known: true}`;
     - se `MeasuredCount == 0` (com `RunningCount > 0`): `AccuracyUnavailable`;
     - se `MeasuredCount < RunningCount` ou alguma instância tiver `AccuracyPartial`: `AccuracyPartial`;
     - se alguma instância tiver `AccuracyEstimated`: `AccuracyEstimated`;
     - senão: `AccuracyExact`.
