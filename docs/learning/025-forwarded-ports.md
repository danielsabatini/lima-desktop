# Forwarded Ports Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[025-forwarded-ports](../../specs/025-forwarded-ports/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Sanitization of untrusted input | Sequências ANSI CSI e caracteres de controle são removidos e caminhos pessoais redigidos antes de sair de `internal/lima` | `parsePortForward`, `cleanWatchValue` (`internal/lima/watch.go`) | [regexp](https://pkg.go.dev/regexp) |
| Idempotent state machine | `PortForwards.Apply` indexa por `(protocol, guestAddr)` para absorver reemissões do `hostagent` e só remover dual-stack quando IPv4 e IPv6 pararem | `PortForwards` (`internal/inventory/ports.go`) | [sync.Mutex](https://pkg.go.dev/sync#Mutex) |
| Deduplication with comparable structs | Como `ForwardedPort` só tem campos comparáveis, um `map[ForwardedPort]struct{}` elimina duplicatas de projeção sem código extra | `PortForwards.List` (`internal/inventory/ports.go`) | [Comparison operators](https://go.dev/ref/spec#Comparison_operators) |
| Deterministic ordering with `cmp.Compare` | `slices.SortFunc` ordena ativas antes de falhas, por protocolo (`tcp`, `udp`, `unix`) e por número de porta | `compareForwardedPorts` (`internal/inventory/ports.go`) | [cmp](https://pkg.go.dev/cmp) |
| Loopback vs LAN detection | `net.SplitHostPort` + `netip.ParseAddr` distinguem `127.0.0.1`/`::1` de `0.0.0.0`/`::` usando só a biblioteca padrão | `ForwardedPort.Loopback`, `ExposedBeyondLoopback` (`internal/inventory/ports.go`) | [net/netip](https://pkg.go.dev/net/netip) |
| Reactive UI updates off the main goroutine | O callback de `watch` só agenda `onUI` quando `ports.Apply` muda algo e só redesenha se o evento for da instância selecionada | `Window.startWatch` (`internal/ui/window.go`) | [fyne.Do](https://pkg.go.dev/fyne.io/fyne/v2#Do) |
