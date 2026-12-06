# Visual Identity Learning Notes

Conceitos de Go e do Fyne usados na funcionalidade
[002-visual-identity](../../specs/002-visual-identity/spec.md), com o local no código e a
documentação oficial.

## Theme

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Implementing an interface | `brandTheme` satisfaz `fyne.Theme` incluindo o tema padrão e substituindo só `Color` | `internal/ui/theme.go` | [Custom theme](https://docs.fyne.io/extend/custom-theme/) |
| `encoding/binary` | Separa um número `0xRRGGBBAA` em quatro bytes sem conversões inseguras | `rgba` | [encoding/binary](https://pkg.go.dev/encoding/binary) |
| Named types | `themeChoice` é um texto com tipo próprio e método `variant` | `internal/ui/theme_choice.go` | [Type definitions](https://go.dev/ref/spec#Type_definitions) |
| Preferences | O toolkit guarda a escolha no diretório de configuração do usuário | `applyTheme` | [Preferences](https://docs.fyne.io/explore/preferences/) |

## Layout and Widgets

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Custom layout | `columns` implementa `Layout` e `MinSize`, as duas funções de um layout | `internal/ui/frame.go` | [Custom layout](https://docs.fyne.io/extend/custom-layout/) |
| Widget renderer | `frameRenderer` desenha a borda e relê a cor quando o tema muda | `internal/ui/frame.go` | [Custom widget](https://docs.fyne.io/extend/custom-widget/) |
| Variadic functions | `tightBox(lines...)` aceita qualquer quantidade de linhas | `internal/ui/details_view.go` | [Variadic functions](https://go.dev/ref/spec#Passing_arguments_to_..._parameters) |

## Embedding Files

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `go:embed` | O arquivo do ícone passa a fazer parte do programa compilado | `internal/ui/brand.go` | [embed](https://pkg.go.dev/embed) |
| Testing a script | O teste executa o script com um ambiente controlado e um diretório temporário | `internal/platform/desktop_script_linux_test.go` | [os/exec](https://pkg.go.dev/os/exec) |
