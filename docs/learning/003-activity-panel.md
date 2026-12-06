# Activity Panel Learning Notes

Conceitos de Go e do Fyne usados na funcionalidade
[003-activity-panel](../../specs/003-activity-panel/spec.md), com o local no código e a documentação
oficial.

## Data

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `slices.DeleteFunc` e `slices.Delete` | Removem itens de uma lista mantendo a ordem | `internal/inventory/history.go` | [slices](https://pkg.go.dev/slices) |
| Copy before returning | `slices.Clone` entrega uma cópia, protegendo a lista guardada | `Tracker.History` | [slices.Clone](https://pkg.go.dev/slices#Clone) |
| Maps keyed by number | Cada linha é reencontrada pelo número da operação | `activityPanel.byID` | [Go maps in action](https://go.dev/blog/maps) |

## Interface

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Small interfaces | Implementar `Dragged`, `TypedKey` ou `Cursor` torna um widget arrastável, focável ou com cursor próprio | `internal/ui/resize_handle.go` | [fyne.Draggable](https://pkg.go.dev/fyne.io/fyne/v2#Draggable) |
| Custom layout | `activityLayout` divide a altura da janela sem fazê-la crescer | `internal/ui/resize_handle.go` | [Custom layout](https://docs.fyne.io/extend/custom-layout/) |
| Update in place | As linhas são alteradas, não recriadas, preservando foco e rolagem | `activityPanel.show` | [Widgets](https://docs.fyne.io/explore/widgets/) |
| `math.IsNaN` | Um número lido de fora pode não ser um número válido | `activityPanel.restore` | [math.IsNaN](https://pkg.go.dev/math#IsNaN) |
