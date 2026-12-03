# Instance Details Tabs Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[019-instance-tabs](../../specs/019-instance-tabs/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Custom layout over a reference | `heightOf` dimensiona o quadro por um objeto mesmo oculto; `container.NewStack` ignoraria o oculto e a tela se moveria | `internal/ui/details_tabs.go` | [fyne.Layout](https://pkg.go.dev/fyne.io/fyne/v2#Layout) |
| Focusable controls | As abas do Fyne não recebem foco, então cada aba é um botão com `Space` e `Enter` | `newDetailTabs` | [fyne.Focusable](https://pkg.go.dev/fyne.io/fyne/v2#Focusable) |
| Custom widget and renderer | `tabMark` relê a cor do tema em `Refresh`; um retângulo solto não acompanharia a troca de tema | `tabMark` | [Custom widgets](https://docs.fyne.io/extend/custom-widget) |
| Fixed-size array | `[2]*keyButton`, indexado por `detailTab`, evita mapas e posições inválidas | `detailTabs` | [Array types](https://go.dev/ref/spec#Array_types) |
| Pointer for a tri-state field | `Mount *bool` distingue ausente (montado, o padrão) de `false` | `parseInstance` (`internal/lima/list.go`) | [encoding/json](https://pkg.go.dev/encoding/json) |
