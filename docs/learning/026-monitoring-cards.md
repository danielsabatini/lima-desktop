# Monitoring Cards Layout Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[026-monitoring-cards](../../specs/026-monitoring-cards/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Embedding vs. composition of widgets | Embutir `*widget.Check` em uma struct sem `ExtendBaseWidget` coloca na árvore um objeto que o Fyne não associa ao renderer do checkbox, que então deixa de redesenhar; manter o `*widget.Check` como campo e inseri-lo diretamente no contêiner resolve | `internal/ui/details_monitoring.go` (`syncedCheck`) | [Extending widgets](https://docs.fyne.io/extend/extending-widgets) |
| Custom widget with a theme-aware renderer | `usageBar` estende `widget.BaseWidget` e relê `theme.ColorForWidget` em `Refresh`, de modo que as cores acompanham a troca entre tema claro e escuro | `internal/ui/monitoring_card.go` | [Custom widgets](https://docs.fyne.io/extend/custom-widget) |
| Layouts without negative padding | `layout.NewCustomPaddedVBoxLayout` com espaçamento negativo sobrepõe objetos e suas áreas de clique; o redesenho usa `container.NewVBox` e `container.NewBorder` para manter título e valor em retângulos separados | `internal/ui/monitoring_card.go`, `internal/ui/resources_dialog.go` | [`container` package](https://pkg.go.dev/fyne.io/fyne/v2/container) |
