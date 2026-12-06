# Instance Shell Learning Notes

Conceitos usados na [spec 007](../../specs/007-instance-shell/spec.md):

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Argument vector | O caminho do programa e cada argumento são valores separados. Um espaço no caminho do executável não cria outro argumento. | `internal/lima/shell.go` | [`os/exec`](https://pkg.go.dev/os/exec) |
| Context and process lifetime | A procura do terminal tem prazo; o processo interativo já iniciado não é cancelado com a janela da aplicação. | `internal/platform/terminal.go` | [`context.WithTimeout`](https://pkg.go.dev/context#WithTimeout) |
| Starting and reaping | `Start` entrega a abertura ao sistema operacional; `Wait` recolhe o processo depois, em uma goroutine, sem segurar a interface. | `internal/platform/terminal.go` | [`Cmd.Start`](https://pkg.go.dev/os/exec#Cmd.Start), [`Cmd.Wait`](https://pkg.go.dev/os/exec#Cmd.Wait) |
| Observed state | A listagem anterior à abertura confirma que a VM está ligada. O sucesso do lançamento não comprova que o SSH conectou. | `internal/inventory/operations.go` | [Lima Usage](https://lima-vm.io/docs/usage/) |
