# Global Monitoring Toggle Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[029-global-monitoring-toggle](../../specs/029-global-monitoring-toggle/spec.md), com localização no
código e documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Anonymous interface as parameter | `openMonitoringSettings` recebe `interface{ Hide() }`: aceita qualquer valor com o método `Hide`, sem declarar um tipo com nome nem depender do tipo concreto da tela que está à frente. Uma interface só é `nil` quando não guarda nenhum valor; um ponteiro `nil` com tipo guardado nela não é igual a `nil` | `internal/ui/settings_dialog.go` (`openMonitoringSettings`) | [Interface types](https://go.dev/ref/spec#Interface_types), [Go FAQ: nil error](https://go.dev/doc/faq#nil_error) |
| Untyped constants for indexes | `troubleshootSection` e `monitoringSection` nomeiam as posições da lista de seções; `showSettingsSection` recebe a seção inicial e a seleciona com `list.Select(initial)` | `internal/ui/settings_dialog.go` | [Constants](https://go.dev/ref/spec#Constants) |
| Button importance | `widget.Button.Importance` escolhe a cor do botão no tema: `LowImportance` não tem fundo e `HighImportance` usa a cor principal. Depois de mudar o campo, `Refresh` redesenha o botão; a comparação antes da troca evita redesenhar sem necessidade | `internal/ui/monitoring_loop.go` (`highlightHostMonitoring`, `highlightInstanceMonitoring`), `internal/ui/actions.go` | [`widget.Importance`](https://pkg.go.dev/fyne.io/fyne/v2/widget#Importance) |
| If with a short statement | `if button := w.bar.resources; button.Importance != importance` declara `button` só dentro do `if` | `internal/ui/monitoring_loop.go` | [If statements](https://go.dev/ref/spec#If_statements) |
| Custom padded layouts | `layout.NewCustomPaddedLayout` define o espaço em cada lado (alinha **Open Settings** com o texto da nota), e `layout.NewCustomPaddedVBoxLayout` define o espaço entre os itens de uma coluna | `internal/ui/monitoring_card.go` (`newDisabledNote`), `internal/ui/settings_dialog.go` | [`layout`](https://pkg.go.dev/fyne.io/fyne/v2/layout) |
| Minimum width with a transparent rectangle | Um `canvas.Rectangle` transparente com `SetMinSize`, empilhado com o campo em `container.NewStack`, garante a largura mínima do campo **Collection interval** | `internal/ui/settings_dialog.go` (`monitoringSettingsContent`) | [`canvas.Rectangle`](https://pkg.go.dev/fyne.io/fyne/v2/canvas#Rectangle), [`container.NewStack`](https://pkg.go.dev/fyne.io/fyne/v2/container#NewStack) |
