---

description: "Task list for Monitoring Cleanup (030)"
---

# Tasks: Monitoring Cleanup

**Input**: Design documents from `specs/030-monitoring-cleanup/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md)

## Format: `[ID] [P?] [Story] Description`

## Phase 1: User Story 1 - Same Screens With Less Work (Priority: P1)

- [X] T001 [US1] Levantar código sem uso com `deadcode`, `golangci-lint` e revisão dos fluxos sem exibição
- [X] T002 [P] [US1] Remover load, kernel, swap e CPU por vCPU de `internal/lima/guest_metrics.go`, ajustar `internal/lima/guest_metrics_test.go` e as fixtures em `internal/lima/testdata/guest/` (FR-002)
- [X] T003 [P] [US1] Simplificar `InstanceProcessSample` em `internal/platform/process_metrics*.go` (FR-005)
- [X] T004 [US1] Remover histórico, retenção, resumo de alocação, consumo agregado, precisão, totais de rede e consumo/disco da instância selecionada de `internal/inventory`, com os testes (FR-001, FR-003–FR-005)
- [X] T005 [US1] Ajustar `internal/ui/monitoring_loop.go`, `internal/ui/monitoring_prefs.go`, `internal/ui/settings_dialog.go`, `internal/ui/window.go`, `cmd/lima-desktop/main.go` e os testes de UI (FR-001, FR-004, FR-006)

## Phase 2: Polish & Cross-Cutting Concerns

- [X] T006 Executar `make verify` (SonarQube `PASSED`) e registrar em `specs/030-monitoring-cleanup/validation.md` (SC-001–SC-003)
