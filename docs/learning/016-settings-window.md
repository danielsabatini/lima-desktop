# Settings Dialog Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[016-settings-window](../../specs/016-settings-window/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Master-detail with `widget.List` | `widget.List` à esquerda seleciona a seção e atualiza o conteúdo em `container.NewStack` dentro de `container.NewBorder` | `internal/ui/settings_dialog.go` | [`widget.List`](https://pkg.go.dev/fyne.io/fyne/v2/widget#List) |
| Width spacer without height inflation | Um `canvas.Rectangle` transparente em `container.NewStack` garante a largura da barra lateral sem inflar a altura mínima do diálogo | `internal/ui/settings_dialog.go` | [`fyne.CanvasObject`](https://pkg.go.dev/fyne.io/fyne/v2#CanvasObject) |
| Custom `TypedKey` on `widget.List` | `keyList` incorpora `widget.List` via `ExtendBaseWidget` para interceptar `Esc` enquanto a lista tem foco e delegar as setas | `internal/ui/settings_dialog.go` | [Extending Widgets](https://docs.fyne.io/extend/custom-widget/) |
| Custom close button with `Esc` | `dialog.NewCustomWithoutButtons` com `SetButtons` usando `newKeyButton` garante que `Esc` feche mesmo com o botão focado | `internal/ui/settings_dialog.go` | [`dialog.NewCustomWithoutButtons`](https://pkg.go.dev/fyne.io/fyne/v2/dialog#NewCustomWithoutButtons) |
