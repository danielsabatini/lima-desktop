# Instance Snapshot Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[013-instance-snapshot](../../specs/013-instance-snapshot/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Iterating over lines | `strings.Lines` (Go 1.24) devolve um iterador usado em `for line := range`, sem criar uma fatia intermediária | `Snapshots` (`internal/lima/snapshot.go`) | [strings.Lines](https://pkg.go.dev/strings#Lines) |
| Map of fixed-size arrays | `map[lima.Action][2]string` guarda as duas palavras de cada ação (em andamento e concluída) sem criar um tipo novo | `snapshotVerbs` (`internal/ui/operation_feedback.go`) | [Array types](https://go.dev/ref/spec#Array_types) |
| Function field as a dependency | `Request.Snapshots` entrega ao rastreador como listar os nomes; os testes passam um método de um tipo falso | `internal/inventory/snapshots.go` | [Method values](https://go.dev/ref/spec#Method_values) |
| Check before, confirm after | O mesmo listador revalida antes do comando e confirma depois; `apply` não tem como ser verificado e é declarado assim | `checkSnapshot`, `snapshotConfirmed`, `unverifiable` | [Context](https://pkg.go.dev/context) |
| Stacked dialogs | A confirmação abre sobre a lista; o foco vai para **Cancel** e fechar a lista fecha antes a confirmação | `confirmSnapshot` (`internal/ui/snapshot_dialog.go`) | [Fyne dialogs](https://docs.fyne.io/explore/dialogs) |
| Swapping content in a container | `container.NewStack` com `Objects` trocados alterna entre carregando, lista e falha sem recriar o diálogo | `showList` (`internal/ui/snapshot_dialog.go`) | [Stack layout](https://pkg.go.dev/fyne.io/fyne/v2/container#NewStack) |
| Fake clocks in tests | O relógio simulado não anda sozinho: uma espera por confirmação só vence se o teste avançar o tempo | `TestSnapshotDelete` (`internal/ui/snapshot_test.go`) | [testing](https://pkg.go.dev/testing) |
| Custom layout | `thirds` implementa `fyne.Layout` (`Layout` e `MinSize`) para dar dois terços ao primeiro objeto e um terço ao segundo, alinhado à terceira coluna de uma grade | `internal/ui/frame.go` | [fyne.Layout](https://pkg.go.dev/fyne.io/fyne/v2#Layout) |
| Colour by importance | `widget.Button.Importance` troca a cor do botão pelo tema, sem widget novo; a cor nunca é a única informação, pois o campo traz o número | `highlightSnapshots` (`internal/ui/snapshot_status.go`) | [widget.Importance](https://pkg.go.dev/fyne.io/fyne/v2/widget#Importance) |
| Discarding stale results | Cada leitura recebe uma geração; o resultado só vale se a entrada ainda tem a mesma geração, então uma leitura antiga nunca sobrescreve uma nova | `snapshotCountRead` (`internal/ui/snapshot_status.go`) | [sync/atomic](https://pkg.go.dev/sync/atomic) |
| Reading only when needed | A tela é atualizada a cada 2 s, mas a leitura só ocorre quando nada é conhecido; a seleção, o fim de operações e a atualização manual apagam o que se sabe | `showSnapshotCount` (`internal/ui/snapshot_status.go`) | [Maps](https://go.dev/blog/maps) |
