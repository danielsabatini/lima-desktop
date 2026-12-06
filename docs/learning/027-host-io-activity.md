# Host Disk and Network I/O Activity Learning Notes

Conceitos de Go e Linux usados na funcionalidade
[027-host-io-activity](../../specs/027-host-io-activity/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Physical devices through sysfs | Discos e interfaces físicos têm o link `device` em `/sys/block/<name>` e `/sys/class/net/<name>`; dispositivos virtuais ficam em `/sys/devices/virtual` sem ele | `internal/platform/host_io_linux.go` | [Linux sysfs rules](https://docs.kernel.org/admin-guide/sysfs-rules.html) |
| `/proc/diskstats` sectors | Os campos de setores lidos e escritos usam sempre unidades de 512 bytes, independentemente do tamanho físico do setor | `internal/platform/host_io.go` | [I/O statistics fields](https://docs.kernel.org/admin-guide/iostats.html) |
| Functions as dependencies | Os parsers recebem `func(string) bool` para decidir se um dispositivo é físico, o que permite testá-los com conteúdos fixos sem `/sys` real | `internal/platform/host_io.go` | [Function types](https://go.dev/ref/spec#Function_types) |
| Per-device rate baselines | Guardar contadores por dispositivo (`map[string]DiskCounters`) permite detectar dispositivos adicionados ou removidos e evitar taxas negativas | `internal/inventory/monitoring.go` (`updateHostActivity`) | [`maps.Clone`](https://pkg.go.dev/maps#Clone) |
