# Data Model: Host Disk and Network I/O Activity

## 1. Platform (`internal/platform`)

- `HostDiskCounters`: `ReadBytes`, `WriteBytes` (`uint64`, setores × 512).
- `HostNetCounters`: `RXBytes`, `TXBytes` (`uint64`).
- `HostSample` (estendida):
  - `IOSupported bool` — verdadeiro no Linux;
  - `Disks map[string]HostDiskCounters`, `DisksKnown bool`;
  - `Networks map[string]HostNetCounters`, `NetworksKnown bool`.

## 2. Inventory (`internal/inventory`)

- `HostSample` (estendida): `IOSupported`, `DiskIO map[string]DiskCounters`, `DiskIOKnown`, `NetIO map[string]NetCounters`, `NetIOKnown`.
- `HostSnapshot` (estendida): `IOSupported bool`, `StorageIO StorageActivity`, `NetworkIO NetworkActivity`.
- `MonitorState` (estado interno): `hostPrevDisk`, `hostPrevNet`, `hostPrevIOAt`, zerados em `SetHostEnabled`.

## 3. Rules

- Taxa conhecida somente com base anterior válida, mesmo conjunto de dispositivos, contadores não decrescentes e `0 < gap <= MaxGapForInterval(interval)`.
- Taxas do host não têm histórico; uma falha de coleta mantém a base anterior.
