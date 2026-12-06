# Dialog System Learning Notes

Conceitos usados na [spec 033](../../specs/033-dialog-system/spec.md):

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Small interfaces | Os diálogos do Fyne e os novos modais compartilham apenas os métodos que o aplicativo usa para abrir, dimensionar e fechar. | `internal/ui/dialogs.go` | [Interfaces em Go](https://go.dev/ref/spec#Interface_types) |
| Modal popups | O Fyne bloqueia a janela de fundo; o aplicativo organiza cabeçalho, conteúdo rolável e rodapé e restaura o foco ao fechar. | `internal/ui/modal.go` | [`widget.NewModalPopUp`](https://pkg.go.dev/fyne.io/fyne/v2/widget#NewModalPopUp) |
| Theme refresh | O renderizador resolve a cor de fundo novamente no `Refresh`, permitindo acompanhar o tema. | `internal/ui/modal.go` | [`fyne.WidgetRenderer`](https://pkg.go.dev/fyne.io/fyne/v2#WidgetRenderer) |
