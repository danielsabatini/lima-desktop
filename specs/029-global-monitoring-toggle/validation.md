# Validation: Global Monitoring Toggle

**Date**: 2026-12-04 | **Branch**: `029-global-monitoring-toggle`

## Automated

| Check | Result |
|---|---|
| `gofmt`, `go vet` (Linux, `GOOS=darwin`, `GOOS=windows`) | Aprovado |
| `golangci-lint` | `0 issues` |
| `go test -race` e integração Lima | Aprovado |
| Cobertura | `internal/ui` 96,0% |
| SonarQube | `QUALITY GATE STATUS: PASSED` |

## Success Criteria

| Criterion | Evidence |
|---|---|
| SC-001 | `TestMonitoringDisabledByDefaultZeroCollections` (sem `Enable … monitoring` nas telas) |
| SC-002 | `TestMonitoringDisabledByDefaultZeroCollections` (**Open Settings** nas duas telas) |
| SC-003 | `TestMonitoringButtonsHighlightWhenEnabled`, testes de **Snapshots** em `internal/ui/snapshot_status_test.go` e `internal/ui/details_tabs_test.go` |
| SC-004 | `make verify`; `TestMonitoringScreensFitWindowSizesAndThemes`, `TestActivityAndSettingsFitWindowSizesAndThemes` |

## Manual

- Capturas das telas desabilitadas, de **Settings → Monitoring** com erro de validação em `800 × 600` e das barras de ícones nos temas claro e escuro, revisadas pelo responsável.
