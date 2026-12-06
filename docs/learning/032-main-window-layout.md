# Main Window Layout Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[032-main-window-layout](../../specs/032-main-window-layout/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Negative padding in a layout | Cada `widget.Label` tem margem interna; um `CustomPaddedHBoxLayout` com margem negativa faz três rótulos, um deles colorido, serem lidos como uma só linha | `internal/ui/instance_list.go` | [`layout`](https://pkg.go.dev/fyne.io/fyne/v2/layout#NewCustomPaddedHBoxLayout) |
| Measuring text in tests | `fyne.MeasureText` compara a largura do texto com a do widget e detecta, sem captura de tela, um valor que seria cortado com reticências | `internal/ui/details_test.go` | [`fyne.MeasureText`](https://pkg.go.dev/fyne.io/fyne/v2#MeasureText) |
| Untyped constant expressions | `bootDiskText` é composto em tempo de compilação a partir de `fieldSeparator` | `internal/ui/details_storage.go` | [Constant expressions](https://go.dev/ref/spec#Constant_expressions) |
