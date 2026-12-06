# Monitoring Activity, History Charts and Collection Settings Learning Notes

Conceitos de Go, Linux e Fyne usados na funcionalidade
[023-monitoring-activity-history](../../specs/023-monitoring-activity-history/spec.md), com localização
no código e documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Whole-disk filtering via `/sys/block` | `/proc/diskstats` mistura discos e partições; cruzar com `/sys/block` (excluindo virtuais/empilhados) evita contabilizar I/O duas vezes | `internal/lima/guest_metrics.go` | [Linux `iostats.rst`](https://docs.kernel.org/admin-guide/iostats.html) |
| Bounded circular history with gaps | `HistorySeries` mantém timestamps reais com teto `MaxHistoryPoints` e janela de retenção configurável, preservando lacunas `Valid: false` sem interpolar | `internal/inventory/monitoring_history.go` | [`slices.Clone`](https://pkg.go.dev/slices#Clone) |
| Custom `canvas` chart widget | `timeSeriesChart` implementa `widget.BaseWidget` usando apenas `canvas.Rectangle`, `canvas.Line` e `canvas.Text`, evitando dependências externas e seguindo o tema | `internal/ui/chart_widget.go` | [Fyne Extending Widgets](https://docs.fyne.io/extend/custom-widget/) |
| Accessible clickable caption | `metricTrigger` implementa `fyne.Tappable`, `fyne.Focusable` e `desktop.Hoverable` para responder a clique, `Enter`, `Space` e `Esc` | `internal/ui/chart_trigger.go` | [`fyne.Focusable`](https://pkg.go.dev/fyne.io/fyne/v2#Focusable) |
