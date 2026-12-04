# Validation: Instance List Usage Summary

**Date**: 2026-12-04 | **Branch**: `028-instance-list-usage`

## Automated

| Check | Result |
|---|---|
| `gofmt`, `go vet` (Linux, `GOOS=darwin`, `GOOS=windows`) | Aprovado |
| `golangci-lint` | `0 issues` |
| `go test -race` e integração Lima | Aprovado |
| Cobertura | `internal/ui` 95,9%; `internal/inventory` 93,3% |
| SonarQube | `QUALITY GATE STATUS: PASSED` |

## Success Criteria

| Criterion | Evidence |
|---|---|
| SC-001 | `TestInstanceListShowsUsageWithHostMonitoring`, `TestMonitorStateInstanceUsage` |
| SC-002 | `TestUsageLevelFor`, `TestInstanceListUsageColorsAndFit` |
| SC-003 | Coleta somente por `ReadHostProcesses` e `AllocatedDirSize` no ciclo do host; nenhuma chamada a `limactl shell` |
| SC-004 | `make verify`; `TestInstanceListUsageColorsAndFit` em `800 × 600` e `1024 × 768`, claro/escuro |

## Manual

- Capturas da lista renderizadas com o Fyne de teste em `1024 × 768` e `800 × 600`, temas claro e escuro, revisadas pelo responsável.
