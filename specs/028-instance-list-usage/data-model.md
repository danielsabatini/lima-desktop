# Data Model: Instance List Usage Summary

## Inventory (`internal/inventory`)

- `InstanceUsage`: `CPU`, `Memory`, `Storage` (`MetricPercent`, cada um conhecido ou não, `0`–`100`).
- `ComputeInstanceUsage(resources lima.Resources, consumption InstanceHostConsumption, diskUsed uint64, diskUsedKnown bool) InstanceUsage` — função pura.
- `MonitorState` (estado interno): `instanceHostCons map[string]InstanceHostConsumption`, `instanceDiskUsed map[string]uint64`, zerados ao desabilitar o host.
- `MonitorState.RecordInstanceDiskUsage(gen uint64, used map[string]uint64)`.
- `MonitorState.InstanceUsage(instance lima.Instance) (InstanceUsage, bool)` — `false` com **Host monitoring** desabilitado; instâncias fora de execução retornam valores desconhecidos.

## UI (`internal/ui`)

- `usageLevel`: `usageNormal`, `usageWarning`, `usageCritical`; `usageLevelFor(percent float64) usageLevel`.
- `rowState` (estendido): `usageShown bool`, `usage inventory.InstanceUsage`.
- `instanceList.usageVisible bool` e `instanceList.summary` (contagem acima da lista).
