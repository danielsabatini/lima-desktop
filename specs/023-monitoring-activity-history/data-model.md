# Data Model: Monitoring Activity, History Charts and Collection Settings

**Feature**: [spec.md](spec.md) | **Research**: [research.md](research.md)

## 1. Lima Integration Layer (`internal/lima`)

Extensões de `GuestMetricsSample` em `internal/lima/guest_metrics.go`:

### `GuestDiskCounters`
- `ReadBytes uint64` — setores lidos acumulados multiplicados por 512.
- `WriteBytes uint64` — setores escritos acumulados multiplicados por 512.

### `GuestNetCounters`
- `RXBytes uint64` — bytes recebidos acumulados desde a inicialização da interface/VM.
- `TXBytes uint64` — bytes transmitidos acumulados desde a inicialização da interface/VM.

### `GuestMetricsSample` (extended fields)
- `PerCPU []GuestCPUTicks` — contadores acumulados por vCPU ordenados por índice (`cpu0`, `cpu1`, ...); `PerCPUKnown bool`.
- `DiskIO map[string]GuestDiskCounters` — contadores por dispositivo de bloco elegível (sem partições nem virtuais/empilhados); `DiskIOKnown bool`.
- `NetIO map[string]GuestNetCounters` — contadores por interface de rede elegível (sem loopback nem interfaces virtuais/bridges/containers); `NetIOKnown bool`.

**Validation Rules**:
- Nomes de dispositivos de bloco e interfaces de rede passam por validação estrita (caracteres seguros, sem controle/ANSI).
- Valores inválidos em uma seção invalidam apenas aquela seção (`*Known = false`), preservando coleta parcial.

---

## 2. Domain & History Layer (`internal/inventory`)

### `MonitoringLimits` (constants)
- `DefaultCollectionInterval = 5 * time.Second` (`MinCollectionInterval = 2 * time.Second`, `MaxCollectionInterval = 60 * time.Second`).
- `DefaultHistoryRetention = 15 * time.Minute` (`MinHistoryRetention = 5 * time.Minute`, `MaxHistoryRetention = 60 * time.Minute`).
- `MaxHistoryPoints = 1800` (teto rígido por série = `60 min / 2 s`).
- `MaxTrackedInstanceHistories = 16` (teto de instâncias com histórico recente retido em memória na sessão).

### `StorageActivity`
- `ReadBytesPerSec float64` — taxa de leitura em bytes/s (`>= 0`).
- `WriteBytesPerSec float64` — taxa de escrita em bytes/s (`>= 0`).
- `Known bool` — `false` na 1ª amostra ou após reset/mudança de dispositivos.

### `NetworkActivity`
- `RXBitsPerSec float64` — taxa de recebimento em bits/s (`>= 0`).
- `TXBitsPerSec float64` — taxa de transmissão em bits/s (`>= 0`).
- `RatesKnown bool` — `false` na 1ª amostra ou após adição/remoção/reset de interface.
- `TotalRXBytes uint64` — acumulado de bytes recebidos nas interfaces elegíveis atuais.
- `TotalTXBytes uint64` — acumulado de bytes transmitidos nas interfaces elegíveis atuais.
- `TotalsKnown bool` — `true` desde a 1ª amostra válida de `/proc/net/dev`.

### `PerVCPUUsage`
- `Index int` — índice da vCPU (`0`, `1`, ...).
- `Percent MetricPercent` — percentual normalizado `[0, 100]` (`Known = false` na 1ª amostra ou reset).

### `GuestSample` (extended fields)
- `PerCPU []CPUTicks`, `PerCPUKnown bool`
- `DiskIO map[string]DiskCounters`, `DiskIOKnown bool`
- `NetIO map[string]NetCounters`, `NetIOKnown bool`

### `DiskCounters` / `NetCounters`
- `DiskCounters`: `ReadBytes uint64`, `WriteBytes uint64`
- `NetCounters`: `RXBytes uint64`, `TXBytes uint64`

### `InstanceMonitorSnapshot` (extended fields)
- `PerCPU []PerVCPUUsage`
- `StorageIO StorageActivity`
- `NetworkIO NetworkActivity`
- `HasHistory bool` — `true` se existir ao menos 1 ponto válido não expirado no histórico da instância (inclusive enquanto `Stopped`).

### `ChartMetric` (enum)
Identifica a métrica exibida no diálogo de gráfico:
- `ChartHostCPU` — `%` (`0`–`100`)
- `ChartHostMemory` — `%` (`0`–`100`)
- `ChartGuestCPU` — `%` (`0`–`100`, acompanha `PerCPU`)
- `ChartGuestMemory` — `%` (`0`–`100`)
- `ChartGuestStorageIO` — série dupla: `Value` = Read (bytes/s), `Secondary` = Write (bytes/s)
- `ChartGuestNetworkIO` — série dupla: `Value` = RX (bits/s), `Secondary` = TX (bits/s)

### `HistoryPoint`
- `At time.Time` — timestamp real da coleta.
- `Value float64` — valor da série primária (CPU %, Memória %, Read B/s ou RX bps).
- `Secondary float64` — valor da série secundária (Write B/s ou TX bps; `0` em séries simples).
- `Valid bool` — `false` marca uma lacuna explícita sem dados (nunca interpolada).

### `HistorySeries`
- `Points []HistoryPoint` — ordenado cronologicamente, limitado a `MaxHistoryPoints` e à janela `Retention`.
- Métodos puros:
  - `Append(point HistoryPoint, retention time.Duration)` — insere e expira pontos fora da janela ou acima de `MaxHistoryPoints`.
  - `AppendGap(at time.Time, retention time.Duration)` — insere marcador `Valid: false` (evitando duplicar lacunas consecutivas desnecessárias) e aplica expiração.
  - `Trim(now time.Time, retention time.Duration)` — descarta pontos anteriores a `now.Add(-retention)`.
  - `Summary()` → `Current`, `Min`, `Max`, `CurrentSecondary`, `MinSecondary`, `MaxSecondary`, `ValidCount int`.

### `HistoryView`
Projeção imutável retornada para o diálogo de gráfico (`MonitorState.HistorySnapshot(target, metric, now)`):
- `TargetName string` (`"Host"` ou nome da instância)
- `Metric ChartMetric`
- `Retention time.Duration`
- `Interval time.Duration`
- `Status CollectionStatus`
- `HistoricalOnly bool` — `true` quando o alvo está parado/desabilitado mas há pontos recentes válidos na janela (`FR-009`).
- `Points []HistoryPoint` — cópia imutável já aparada para `[now - Retention, now]`.
- `PerCPU []PerVCPUUsage` — preenchido para `ChartGuestCPU`.
- `LastUpdated time.Time`

### `MonitorState` (extensions)
- `interval time.Duration` (padrão `5s`, validado `[2s, 60s]`)
- `retention time.Duration` (padrão `15m`, validado `[5m, 60m]`)
- `hostHistory map[ChartMetric]*HistorySeries`
- `instanceHistories map[string]map[ChartMetric]*HistorySeries` (limitado a `MaxTrackedInstanceHistories`)
- Baselines adicionais para instância selecionada: `guestPrevPerCPU []CPUTicks`, `guestPrevDisk map[string]DiskCounters`, `guestPrevNet map[string]NetCounters`.
- Transições novas:
  - `SetTiming(interval, retention time.Duration, now time.Time) error` — valida faixas, atualiza configuração e chama `Trim(now, retention)` em todas as séries.
  - `RecordHost`: grava ponto em `ChartHostCPU` (se `CPUPercent.Known`, senão `AppendGap` após baseline perdida/erro) e `ChartHostMemory` (se `Memory.Known`, senão `AppendGap`).
  - `RecordInstance`: calcula `PerCPU`, `StorageIO` e `NetworkIO`, grava pontos/lacunas nas 4 séries da instância (`ChartGuestCPU`, `ChartGuestMemory`, `ChartGuestStorageIO`, `ChartGuestNetworkIO`).
  - Ao parar instância (`Stopped`): limpa valores atuais e baselines do guest, chama `AppendGap` nas séries da instância e **preserva** o histórico até expirar pela janela (`FR-009`).
  - Ao excluir instância (ausente na listagem): remove imediatamente a entrada de `instanceHistories[name]` (`FR-009`).

---

## 3. UI Preferences & Chart State (`internal/ui`)

### `MonitoringPreferences` (extended)
- `HostEnabled bool` — chave `"monitoring.host"`, padrão `false`.
- `InstanceEnabled bool` — chave `"monitoring.instance"`, padrão `false`.
- `IntervalSeconds int` — chave `"monitoring.interval_seconds"`, padrão `5`, faixa válida `[2, 60]`.
- `RetentionMinutes int` — chave `"monitoring.retention_minutes"`, padrão `15`, faixa válida `[5, 60]`.
- Validação pura `ParseMonitoringInterval(raw string) (int, error)` e `ParseMonitoringRetention(raw string) (int, error)`; leitura corrompida reverte para padrão.
