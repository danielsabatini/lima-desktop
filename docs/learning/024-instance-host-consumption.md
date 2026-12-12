# Instance Host Resource Consumption Learning Notes

Conceitos de Go e Linux usados na funcionalidade
[024-instance-host-consumption](../../specs/024-instance-host-consumption/spec.md), com
localização no código e documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Symlink-safe PID file reading with `os.Root` | `os.OpenRoot(dir)` confina leituras ao diretório da instância, recusando symlinks e escapes antes de ler `ha.pid`, `<vmType>.pid` e `boot-session.tmp` | `internal/platform/process_metrics_unix.go` | [`os.OpenRoot`](https://pkg.go.dev/os#OpenRoot) |
| Safe `/proc/<pid>/stat` parsing | Nomes de processos podem conter espaços e `)`; localizar `strings.LastIndexByte(line, ')')` garante posição exata de `ppid`, `utime`, `stime` e `starttime` | `internal/platform/process_metrics.go` | [Linux `proc_pid_stat(5)`](https://man7.org/linux/man-pages/man5/proc_pid_stat.5.html) |
| Proportional memory (`Pss`) vs `RSS` | Ler `Pss:` de `/proc/<pid>/smaps_rollup` divide páginas compartilhadas proporcionalmente entre processos; quando `smaps_rollup` não pode ser lido, `readTreeMemory` usa o RSS de `statm` como fallback para aquele processo | `internal/platform/process_metrics_linux.go` | [Linux `smaps_rollup`](https://docs.kernel.org/filesystems/proc.html) |
| PID reuse detection via `starttime` | Comparar `(PID, StartTime)` entre amostras consecutivas evita atribuir ticks inválidos caso um processo reinicie ou o SO reutilize o PID | `internal/inventory/monitoring_host_processes.go` | [`computeInstanceHostConsumption`](../../internal/inventory/monitoring_host_processes.go) |
