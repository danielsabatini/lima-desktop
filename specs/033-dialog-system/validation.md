# Validation: Dialog System

Validação em 2026-12-05, Linux AMD64.

## Automated

Executado sobre o conjunto final das mudanças: `make verify` aprovado (`exit 0`), com:
- `gofmt`, `go vet ./...` e `go vet` multiplataforma (`darwin`, `windows`);
- `golangci-lint`: `0 issues`;
- testes unitários e `-race` (`internal/ui`, `internal/inventory` e demais pacotes);
- testes de integração com Lima 2.0.0 e 2.3.0;
- `govulncheck`: nenhuma vulnerabilidade encontrada;
- SonarQube: `QUALITY GATE STATUS: PASSED` (0 novas violações, cobertura em código novo > 90%).

## Results

| Criterion | Evidence | Result |
|---|---|---|
| FR-001–FR-004, FR-008: componente modal Flat Editorial (`modal.go`), barra lateral sem frestas e `modalScroll` | `TestStopModalUsesTheWarningActionInTheFooter`, `TestSettingsHeaderCloseReturnsFocus`, `TestDeleteConfirmationsFitWithoutVerticalScroll` | Aprovado |
| FR-005: confirmações sem barra de rolagem vertical (`showAutoHeightModal`) | `TestDeleteConfirmationsFitWithoutVerticalScroll`, `TestStopModalUsesTheWarningActionInTheFooter`, `lifecycle_ui_test.go`, `delete_dialog_test.go` | Aprovado |
| FR-006: **Settings** com barra lateral e caminho do log quebrando linha sem `HScroll` | `TestSettings*`, `TestLogPathWrapsWithoutHorizontalScrolling` | Aprovado |
| FR-007: **Help** (com barra lateral), **CLI commands** e **Operation details** | `TestHelpDialogContentAndFocus`, `TestCommandsOfEveryActionInOneDialog`, `activity_test.go` | Aprovado |
| FR-009, SC-001: **Edit**, **New instance**, **Clone**, **Snapshots**, **Disks**, **Networks**, **Resources** e **Instance monitoring** migrados sem `dialog.NewCustom*` | `TestEdit*`, `TestCreation*`, `TestDisk*`, `TestNetwork*`, `TestSnapshot*`, `TestClone*`, `TestHostIOLayoutFit`, `TestSelectedInstanceGuestMonitoringFlowAndEdgeCases` | Aprovado |
| FR-010: valores padrão de **New instance** (`1` vCPU, `2` GiB, `10` GiB) | `TestDefaultsRespectTheComputer`, `TestCreationDialogStartsSafe`, `TestCreationIsFollowedInTheActivity` | Aprovado |
| FR-011: selos suaves tingidos (**Proposta 2**) na **Activity** | `TestDialogSurfaceContrast`, `TestStartingStaysAVerb`, `TestSlowOperationIsAWarningWithDetails`, `TestErrorAndWarningIconsDiffer`, `steps_test.go` | Aprovado |
| FR-012: estado sem seleção unificado em **Instances**, **Disks** e **Networks** (`instanceIcon`) | `TestWindowShowsTheInventory`, `TestDisk*`, `TestNetwork*` e inspeção visual | Aprovado |
| NFR-001, SC-002: contraste WCAG AA (`>= 4,5:1`) das novas superfícies nos temas claro e escuro | `TestDialogSurfaceContrast`, `TestThemeContrast` | Aprovado |
| NFR-002, SC-003: encaixe em `800 × 600` e `1024 × 768`, claro e escuro (linha acrescentada em 2026-12-11) | `TestSettingsFitsWindowSizesAndThemes` (**Settings** nos dois tamanhos e temas), `TestDeleteConfirmationsFitWithoutVerticalScroll`, `TestLogPathWrapsWithoutHorizontalScrolling` | Parcial: sem evidência registrada de teste ou captura para cada diálogo migrado nos dois tamanhos e temas |
| NFR-003: `Tab`, `Shift+Tab`, `Esc`, `Enter` e retorno de foco (linha acrescentada em 2026-12-11) | `TestSettingsCloseAndTabNavigationReturnFocus`, `TestSettingsHeaderCloseReturnsFocus`, `TestHelpDialogContentAndFocus` | Parcial: regressão em **Disks** e **Networks**, corrigida na `037` (ver nota abaixo) |
| NFR-004: modal isolado em `internal/ui`, sem dependência nova (linha acrescentada em 2026-12-11) | `internal/ui/modal.go`; `go.mod` sem alteração desde o commit `0cac222` (2026-11-30), anterior a esta entrega | Aprovado |

> Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): as três últimas linhas foram
> acrescentadas somente com evidência existente no repositório; não houve nova execução. O retorno de
> foco do NFR-003 tinha regressão em `internal/ui/disk_dialog.go` e `internal/ui/network_dialog.go`:
> os diálogos de confirmação e de **CLI commands** recebiam `&d.*.Button` em vez do `*keyButton` como
> `opener`, e o foco não voltava ao botão de origem. A correção, com testes de regressão em
> `internal/ui/disk_test.go` e `internal/ui/network_test.go`, foi feita na
> [037](../037-macos-dmg-release/tasks.md) (T022, commit `bc00b0b`).

## Review by the Maintainer

O responsável aprovou os protótipos interativos em HTML (**Proposta B** para diálogos e
**Proposta 2** para selos da **Activity**), revisou as telas no aplicativo em sessão gráfica com
instâncias, discos e redes reais e aprovou o encerramento após os ajustes finais em **Resources**,
**Instance monitoring**, **Delete disk**, divisórias, margem de rolagem, estados vazios e selos da
**Activity**.

## Not Verified

- Execução gráfica em macOS e Windows (apenas `go vet` multiplataforma dos pacotes sem Fyne).
