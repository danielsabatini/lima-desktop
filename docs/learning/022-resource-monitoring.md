# Resource Monitoring Learning Notes

Conceitos de Go, Linux e Fyne usados na funcionalidade
[022-resource-monitoring](../../specs/022-resource-monitoring/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Real disk blocks via `syscall.Stat_t` | Em arquivos esparsos (*thin-provisioned*), `info.Size()` mede o tamanho lógico; multiplicar `stat.Blocks * 512` e deduplicar `(Dev, Ino)` mede o espaço real no disco | `internal/platform/allocated_size_unix.go` | [`syscall.Stat_t`](https://pkg.go.dev/syscall#Stat_t) |
| Build tags (`unix` / `linux` / `!linux`) | Leituras de `/proc/stat`, `/proc/meminfo` e `statfs` ficam isoladas em arquivos específicos de plataforma com fallback explícito (`Known = false`) para `darwin` e `windows` | `internal/platform/host_metrics_linux.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| Pure state & generation token | `MonitorState` centraliza cálculo de CPU % (com descarte de reset/reboot/salto temporal) e usa geração monotônica para descartar amostras obsoletas | `internal/inventory/monitoring.go` | [`sync.Mutex`](https://pkg.go.dev/sync#Mutex) |
| Non-overlapping polling with `context` | `inventory.Poll` e contextos filhos canceláveis garantem uma única leitura por ciclo, sem filas e com encerramento determinístico em `Window.Close` | `internal/ui/monitoring_loop.go` | [`context.WithCancel`](https://pkg.go.dev/context#WithCancel) |
| Programmatic checkbox sync guard | `syncedCheck` evita que atualizações vindas de `Settings` ou de preferências disparem novamente `OnChanged` em cascata | `internal/ui/details_monitoring.go` | [`widget.Check`](https://pkg.go.dev/fyne.io/fyne/v2/widget#Check) |
