# Instance Display Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[015-instance-display](../../specs/015-instance-display/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Secrets out of arguments | Os argumentos de um processo são visíveis a outros usuários da máquina; a senha vai num arquivo `0600`, dentro de um diretório `0700`, e o visualizador recebe só o caminho | `writeConnectionFile` (`internal/platform/viewer.go`) | [os.OpenFile](https://pkg.go.dev/os#OpenFile) |
| Exclusive file creation | `O_EXCL` com `O_CREATE` falha se o arquivo já existir, então nunca se escreve por cima de um arquivo ou link alheio | `writePrivate` | [os.O_EXCL](https://pkg.go.dev/os#pkg-constants) |
| `Stringer` that hides data | `DisplaySession.String` omite a senha, de modo que registrá-la por engano não a revela | `internal/lima/display.go` | [fmt.Stringer](https://pkg.go.dev/fmt#Stringer) |
| Lstat instead of Stat | `os.Lstat` descreve o próprio caminho; confirmar `Mode().IsRegular()` impede que um link seja lido como se fosse o arquivo de senha | `regularFile` | [os.Lstat](https://pkg.go.dev/os#Lstat) |
| Bounded reads | `io.LimitReader` limita quanto se lê de um arquivo que não é nosso | `readSessionFile` | [io.LimitReader](https://pkg.go.dev/io#LimitReader) |
| Injecting the lookup | `openViewer` recebe a função que procura o programa; o teste entrega um script que registra seus argumentos | `internal/platform/viewer_test.go` | [os/exec](https://pkg.go.dev/os/exec) |
| Reasons for a disabled button | Uma função pura devolve o primeiro requisito que falta; a janela acrescenta o que só o computador sabe (o visualizador instalado) | `displayReason`, `Window.check` | [Switch](https://go.dev/ref/spec#Switch_statements) |
| Two questions, one round | `askGuests` pergunta o sistema e o driver de vídeo na mesma rodada em segundo plano, com o mesmo controle de repetição e de espera após falha | `internal/ui/window.go` | [sync/atomic](https://pkg.go.dev/sync/atomic) |
