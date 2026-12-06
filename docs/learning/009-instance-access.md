# Instance Access Details Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[009-instance-access](../../specs/009-instance-access/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Allow-listed JSON decoding | Decodificar apenas campos explícitos em `listEntry` garante que campos sensíveis como `IdentityFile` nunca entrem na memória da aplicação | `internal/lima/list.go` | [`encoding/json`](https://pkg.go.dev/encoding/json) |
| Zero value vs. known state | `Access.Known` distingue uma instância sem configuração reportada de uma instância com `LoadDotSSHPubKeys == false` | `internal/lima/access.go`, `internal/ui/details_view.go` | [Zero values](https://go.dev/tour/basics/12) |
| Pure formatting function | `formatSSHAccess` deriva o texto apenas do estado observado de `lima.Instance`, sem I/O e fácil de testar em tabela | `internal/ui/details_view.go` | [Effective Go](https://go.dev/doc/effective_go) |
| Safe shell quoting | `shellQuote` envolve caminhos com espaços ou caracteres especiais em aspas simples seguras antes de exibi-los para cópia | `internal/lima/access.go` | [POSIX Quoting](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html#tag_18_02_02) |
