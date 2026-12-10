# macOS Support Learning Notes

Conceitos de Go usados na funcionalidade
[036-macos-support](../../specs/036-macos-support/spec.md), com localização no código e documentação
oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Build constraints and file suffixes | O sufixo `_darwin` e a linha `//go:build` escolhem o arquivo de cada sistema; `darwin && cgo` e `darwin && !cgo` separam o código que chama o sistema do que só devolve "desconhecido". Um arquivo comum (`_unix`) guarda o que Linux e macOS compartilham | `internal/platform/process_metrics_unix.go`, `host_metrics_darwin.go`, `host_metrics_darwin_nocgo.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| cgo | O comentário antes de `import "C"` contém o código C que a ponte compila; os tipos e as funções viram `C.nome`. Cada chamada ao sistema fica em uma função C pequena, e o Go converte o resultado em tipos próprios | `internal/platform/darwin_cgo.go` | [cgo](https://pkg.go.dev/cmd/cgo) |
| Keeping rules apart from system calls | As conversões de unidade, a conta de memória e os filtros ficam em funções puras, sem cgo, e por isso são testadas em qualquer momento | `internal/platform/darwin_units.go` | [Testing](https://pkg.go.dev/testing) |
| 128-bit arithmetic without overflow | `bits.Mul64` e `bits.Div64` calculam `a*b/c` sem estourar 64 bits, necessário para o tempo de CPU de processos longos | `internal/platform/darwin_units.go` (`mulDiv`) | [`math/bits`](https://pkg.go.dev/math/bits) |
| `sysctl` without cgo | `unix.SysctlKinfoProcSlice` e `unix.Sysctl` leem a tabela de processos e o identificador do boot com o módulo `golang.org/x/sys` | `internal/platform/process_metrics_darwin.go` | [`unix.Sysctl`](https://pkg.go.dev/golang.org/x/sys/unix#Sysctl) |
| `syscall.Exec` | Substitui o processo atual por outro programa, sem criar um processo filho nem passar por shell | `internal/platform/terminal_request.go` (`execProgram`) | [`syscall.Exec`](https://pkg.go.dev/syscall#Exec) |
| Dependencies as a struct | Uma `struct` de funções e valores (`terminalRequestDeps`, `screenSharingDeps`) substitui o terminal, o relógio e o disco nos testes, sem interfaces nem bibliotecas de teste | `internal/platform/terminal_request.go`, `viewer_screensharing.go` | [Effective Go](https://go.dev/doc/effective_go) |
| Files created exclusively | `os.O_EXCL` falha se o arquivo já existe, e `O_NOFOLLOW` recusa um link simbólico; juntos impedem escrever ou ler por um atalho | `internal/platform/terminal_request.go` (`createPrivateFile`, `readTerminalRequest`) | [`os.OpenFile`](https://pkg.go.dev/os#OpenFile) |
| Strict JSON decoding | `DisallowUnknownFields` recusa campos que a aplicação não conhece, e `decoder.More` detecta texto depois do documento | `internal/platform/terminal_request.go` | [`json.Decoder`](https://pkg.go.dev/encoding/json#Decoder) |
| Escaping for two formats | Uma senha vai dentro de uma URL (`url.UserPassword` escapa `@ : / %`) que vai dentro de um XML (`xml.EscapeText` escapa `& < >`) | `internal/platform/viewer_screensharing.go` (`vnclocContent`) | [`net/url`](https://pkg.go.dev/net/url), [`encoding/xml`](https://pkg.go.dev/encoding/xml) |
| Quoting for a shell | `shellQuote` envolve o texto em aspas simples e escapa só a aspa simples; é usado apenas em caminhos que a aplicação mesma gerou, nunca em texto do usuário | `internal/platform/terminal_request.go` | [POSIX quoting](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/V3_chap02.html#tag_19_02_02) |
| Table tests with maps | `map[string]struct{...}` descreve casos com nome, e o nome aparece na falha | `internal/platform/darwin_units_test.go`, `terminal_request_test.go` | [Table-driven tests](https://go.dev/wiki/TableDrivenTests) |
