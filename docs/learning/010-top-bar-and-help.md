# Top Bar Refinement and Help Dialog Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[010-top-bar-and-help](../../specs/010-top-bar-and-help/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Segmented icon switcher | Três `*widget.Button` alternam entre `MediumImportance` (selecionado) e `LowImportance` (inativo) ao clicar, gravando a escolha em `Preferences` | `themeSwitcher` (`internal/ui/theme_choice.go`) | [`widget.ButtonImportance`](https://pkg.go.dev/fyne.io/fyne/v2/widget#ButtonImportance) |
| Theme-reactive divider | `barDivider` estende `widget.BaseWidget` para reler `theme.Color(theme.ColorNameSeparator)` automaticamente em `Refresh()` ao mudar de tema | `internal/ui/environment_bar.go` | [Extending Widgets](https://docs.fyne.io/extend/custom-widget/) |
| Custom `ThemeSizeName` + `Bold` | Combinar `SizeName = sizeDetailText` (`12 pt`) com `TextStyle{Bold: true}` destaca valores sem aumentar a altura das linhas | `internal/ui/details_view.go`, `internal/ui/theme.go` | [`widget.Label`](https://pkg.go.dev/fyne.io/fyne/v2/widget#Label) |
| Focus return on modal close | `showSizedDialog(..., opener, nil)` devolve o foco do teclado ao botão **Help** quando o usuário fecha o diálogo com `Esc` ou **Close** | `internal/ui/help_dialog.go` | [`fyne.Focusable`](https://pkg.go.dev/fyne.io/fyne/v2#Focusable) |
