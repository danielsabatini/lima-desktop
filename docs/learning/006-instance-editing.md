# Instance Editing Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[006-instance-editing](../../specs/006-instance-editing/spec.md), com o local no código e a
documentação oficial.

## Optional Fields and Validation

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Pointer fields for optional changes | `*int` e `*bool` distinguem "não alterado" (`nil`) de zero ou falso | `lima.EditRequest` | [Pointers](https://go.dev/tour/moretypes/1) |
| Rounding up in powers of 2 | `((bytes - 1) >> 30) + 1` converte bytes positivos para GiB inteiros arredondando para cima, sem somar ao valor em bytes e arriscar estouro | `inventory.wholeGiBRoundedUp` | [Arithmetic operators](https://go.dev/ref/spec#Arithmetic_operators) |
| Custom confirmation callback | `Request.Confirm` confirma que o Lima já lista os valores editados sem acoplar `Tracker` a `EditRequest` | `inventory.ConfirmEdit` | [Function types](https://go.dev/ref/spec#Function_types) |

## Interface

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Equal-width buttons | `container.NewGridWithColumns(2, edit, commands)` dá a **Edit** e **CLI** a mesma largura | `internal/ui/details_view.go` | [Grid layout](https://docs.fyne.io/container/grid/) |
