# Validation: Settings Dialog

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Barra superior com ícone de engrenagem (`SettingsIcon`), ordem dos botões e legenda do **Help** sem chave inglesa | `internal/ui/topbar_test.go` (`TestTopBarIconsAndOrder`, `TestHelpDialogContentAndFocus`) | Aprovado com `-race` |
| Diálogo **Settings** abre com **Troubleshoot** selecionado, conteúdo completo, **Open logs folder**, falha ao abrir pasta, última falha, avisos, **Check environment again** (e estado desabilitado durante descoberta) | `internal/ui/settings_test.go`, `internal/ui/lifecycle_ui_test.go` | Aprovado com `-race` |
| Navegação por `Tab` até a lista de seções, teclas na lista, fechamento por `Esc` e **Close** devolvendo o foco ao botão **Settings**, sem abertura duplicada | `internal/ui/settings_test.go` (`TestSettingsCloseAndTabNavigationReturnFocus`, `TestSettingsAvailableInSetupViewAndNotDuplicated`) | Aprovado com `-race` |
| Encaixe em 800 × 600 e 1024 × 768 nos temas claro e escuro, disponibilidade na tela de setup | `internal/ui/settings_test.go`, `internal/ui/readability_test.go` | Aprovado com `-race` |

## Quality Gates

- `make fmt-check`: aprovado.
- `make vet` e `make vet-portable` (`darwin` e `windows`): aprovados.
- `make lint` (`golangci-lint`): aprovado (0 issues).
- `make test` (`go test -race -covermode=atomic ./...`): aprovado (`internal/ui` com 96,4% de cobertura; `settings_dialog.go` 100%, `openSettings` 100%, `showHelp` 100%, `troubleshootContent` 97,3%).
- `make test-integration` (Lima 2.0.0 e 2.3.0): aprovado nas duas versões.
- `make vuln` (`govulncheck`): aprovado (sem vulnerabilidades).
- `make sonar`: não executado neste ambiente porque `SONAR_TOKEN` não está definido.

Por isso, a tarefa `T009` permanece aberta em [tasks.md](tasks.md). O quality gate do SonarQube não
foi executado nesta entrega; ele foi aprovado na entrega seguinte, sobre o código que já incluía
esta funcionalidade ([017-disk-management](../017-disk-management/validation.md), SonarQube
**PASSED**). Registro adicionado em 2026-12-10 pela
[035-docs-consistency](../035-docs-consistency/spec.md).

## Captures

Capturas da implementação final geradas via `go test -overlay`, mantidas fora do controle de versão
e não preservadas como evidência (o caminho local foi retirado,
nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)):

- `settings-light-1024x768.png`
- `settings-dark-1024x768.png`
- `settings-light-800x600.png`
- `help-light-1024x768.png`

## Manual Validation

Aprovado pelo responsável em 2026-12-02 (incluindo a validação visual das capturas e a
dispensa da execução de `make sonar` nesta sessão).
