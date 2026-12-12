# Settings Dialog Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[016-settings-window](../../specs/016-settings-window/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Master-detail with `widget.List` | `widget.List` à esquerda seleciona a seção e troca o conteúdo de um `container.NewStack`; `modalSplitLayout` posiciona barra lateral, divisória e painel | `internal/ui/settings_dialog.go`, `internal/ui/modal.go` | [`widget.List`](https://pkg.go.dev/fyne.io/fyne/v2/widget#List) |
| Width spacer without height inflation | Um `canvas.Rectangle` transparente em `container.NewStack` garante a largura da barra lateral sem inflar a altura mínima do diálogo | `modalSidebar` (`internal/ui/modal.go`) | [`fyne.CanvasObject`](https://pkg.go.dev/fyne.io/fyne/v2#CanvasObject) |
| Custom `TypedKey` on `widget.List` | `keyList` incorpora `widget.List` via `ExtendBaseWidget` para interceptar `Esc` enquanto a lista tem foco e delegar as setas | `internal/ui/settings_dialog.go` | [Extending Widgets](https://docs.fyne.io/extend/custom-widget/) |
| Custom modal with `Esc` | `buildModal` monta o diálogo sobre `widget.NewModalPopUp`, com botões `newKeyButton` que fecham com `Esc` mesmo focados; `showSizedDialog` trata `Esc` no canvas | `internal/ui/modal.go`, `internal/ui/dialogs.go` | [`widget.NewModalPopUp`](https://pkg.go.dev/fyne.io/fyne/v2/widget#NewModalPopUp) |
