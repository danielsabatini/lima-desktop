# Contract: Host I/O Collection

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

## 1. `platform.ReadHostSample` (Linux)

- Lê `/proc/diskstats` e `/proc/net/dev` no mesmo ciclo de CPU, memória e armazenamento, somente quando **Host monitoring** está habilitado (o ciclo só existe nesse caso).
- Disco elegível: nome seguro, presente em `/sys/block`, com `/sys/block/<name>/device` e sem prefixo `loop`, `ram`, `zram`, `sr`, `fd`, `nbd`, `dm-` ou `md`.
- Interface elegível: nome seguro, com `/sys/class/net/<name>/device`, diferente de `lo` e sem prefixo de bridge, VM, container ou túnel (`br`, `virbr`, `tap`, `vnet`, `tun`, `wg`, `veth`, `docker`, `podman`, `cni`, `flannel`, `cali`, `kube`, `nerdctl`, `cilium`, `lxcbr`, `incusbr`, `dummy`, `tunl`, `sit`, `ip6tnl`, `gre`).
- `DisksKnown`/`NetworksKnown` falsos quando o arquivo é ilegível ou nenhum dispositivo é elegível.
- `IOSupported = true`.

## 2. `platform.ReadHostSample` (macOS, Windows)

- `IOSupported = false`; mapas vazios.

## 3. `inventory.MonitorState.RecordHost`

- Calcula `HostSnapshot.StorageIO` (B/s) e `HostSnapshot.NetworkIO` (bits/s) com `ComputeStorageActivity` e `ComputeNetworkActivity`.
- Não registra histórico das taxas; em erro de coleta, mantém a base anterior.
