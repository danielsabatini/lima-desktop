# Validation: Host I/O Activity and Simple Monitoring Screens

**Date**: 2026-12-04 | **Branch**: `027-host-io-activity`

## Automated

| Check | Result |
|---|---|
| `gofmt`, `go vet` (Linux, `GOOS=darwin`, `GOOS=windows`) | Aprovado |
| `golangci-lint` | `0 issues` |
| `go test -race` e integração Lima | Aprovado |
| Cobertura | `internal/ui` 95,9%; `internal/inventory` 93,3%; `internal/platform` 82,3% |
| SonarQube | `QUALITY GATE STATUS: PASSED` |

## Success Criteria

| Criterion | Evidence |
|---|---|
| SC-001 | `TestParseHostDiskStats`, `TestParseHostNetDev`, `TestHostDeviceNameFilters`, `TestSysfsHasDevice` |
| SC-002 | `TestRecordHostComputesIORates`, `TestRecordHostIOBaselineResets` |
| SC-003 | `TestResourcesShowsHostIORates`, `TestResourcesHidesHostIOWhenUnsupported`; nenhum título clicável no código |
| SC-004 | `make verify`; `TestHostIOLayoutFit`, `TestMonitoringScreensFitWindowSizesAndThemes` |
| SC-005 | `TestSelectedInstanceGuestMonitoringFlowAndEdgeCases` (ícone, cabeçalho, estado e notas); abas em `TestDetailsTabsWorkFromTheKeyboard` |

## Manual

- Capturas renderizadas com o Fyne de teste em `1024 × 768`, temas claro e escuro, de **Resources** e **Instance monitoring**, revisadas pelo responsável.
- Na máquina de desenvolvimento, `/sys` identificou como físicos apenas `nvme0n1` e `enp4s0`, excluindo `loop*`, `zram0`, `docker0`, `br-*`, `veth*` e `virbr0`.
