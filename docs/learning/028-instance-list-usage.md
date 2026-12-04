# Instance List Usage Summary Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[028-instance-list-usage](../../specs/028-instance-list-usage/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Row height of `widget.List` | O `widget.List` mede a altura de todas as linhas em um item novo criado por `CreateItem` a cada `Refresh`; por isso a lista cria as linhas já com a faixa de uso visível ou oculta | `internal/ui/instance_list.go` (`setUsageVisible`) | [`widget.List`](https://pkg.go.dev/fyne.io/fyne/v2/widget#List) |
| Typed enumerations with `iota` | `usageLevel` nomeia os níveis normal, alerta e crítico, e um `switch` escolhe a cor do tema de cada um | `internal/ui/monitoring_card.go` | [Iota](https://go.dev/ref/spec#Iota) |
| Pure functions over shared state | `ComputeInstanceUsage` não acessa o estado; `MonitorState.InstanceUsage` só lê os mapas sob o mutex e delega o cálculo, o que facilita os testes | `internal/inventory/monitoring_instance_usage.go` | [`sync.Mutex`](https://pkg.go.dev/sync#Mutex) |
