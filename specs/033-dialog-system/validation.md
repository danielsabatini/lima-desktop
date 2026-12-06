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

## Review by the Maintainer

O responsável aprovou os protótipos interativos em HTML (**Proposta B** para diálogos e
**Proposta 2** para selos da **Activity**), revisou as telas no aplicativo em sessão gráfica com
instâncias, discos e redes reais e aprovou o encerramento após os ajustes finais em **Resources**,
**Instance monitoring**, **Delete disk**, divisórias, margem de rolagem, estados vazios e selos da
**Activity**.

## Not Verified

- Execução gráfica em macOS e Windows (apenas `go vet` multiplataforma dos pacotes sem Fyne).
