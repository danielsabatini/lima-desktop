# Instance Console Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[008-instance-console](../../specs/008-instance-console/spec.md), com localização no código e
documentação oficial.

## Unix Sockets and Terminal I/O

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `os.Lstat` vs `os.Stat` | `Lstat` inspeciona o próprio arquivo sem seguir links simbólicos, permitindo rejeitar symlinks e confirmar `fs.ModeSocket` | `platform.ValidateSerialSocket` (`internal/platform/console.go`) | [`os.Lstat`](https://pkg.go.dev/os#Lstat) |
| Unix domain socket dial | `net.Dialer.DialContext(ctx, "unix", path)` conecta ao socket local do QEMU com timeout e cancelamento | `platform.RunSerialConsole` (`internal/platform/console.go`) | [`net.Dialer`](https://pkg.go.dev/net#Dialer) |
| Raw TTY via `termios` | `unix.IoctlGetTermios` e `IoctlSetTermios` desativam eco local, modo canônico e `ISIG` (repassando `Ctrl+C` à VM) e restauram via `defer` | `enterRawTerminal` (`internal/platform/console_unix.go`) | [`golang.org/x/sys/unix`](https://pkg.go.dev/golang.org/x/sys/unix) |
| Build tags for portability | `//go:build linux || darwin` compartilha o modo raw; `console_termios_{linux,darwin}.go` definem os `ioctl` de cada sistema e `//go:build !linux && !darwin` mantém o pacote compilável no Windows (`make vet-portable`) | `internal/platform/console_unix.go`, `console_termios_linux.go`, `console_termios_darwin.go`, `console_other.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| Channel close as synchronization | Fechar `socketDone` garante que a goroutine de leitura terminou antes de gravar a mensagem final em `out`, evitando data race | `bridgeConsole` (`internal/platform/console.go`) | [Go Memory Model](https://go.dev/ref/mem) |

## Fyne Theme and Custom Widget

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Custom `ThemeColorName` | `colorRestart` e `colorForegroundOnRestart` participam do tema claro/escuro e dos testes automáticos de contraste WCAG | `internal/ui/theme.go`, `theme_test.go` | [`fyne.Theme`](https://pkg.go.dev/fyne.io/fyne/v2#Theme) |
| Theme-reactive `BaseWidget` | `restartSurface` redesenha o fundo amarelo (ou transparente quando desabilitado) automaticamente ao trocar de tema ou estado | `internal/ui/restart_button.go` | [Extending Widgets](https://docs.fyne.io/extend/custom-widget/) |
