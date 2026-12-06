---

description: "Task list for Global Monitoring Toggle (029)"
---

# Tasks: Global Monitoring Toggle

**Input**: Design documents from `specs/029-global-monitoring-toggle/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md)

**Tests**: obrigatórios pelo Princípio VI.

## Format: `[ID] [P?] [Story] Description`

## Phase 1: User Story 1 - Enable Monitoring in One Place (Priority: P1)

- [X] T001 [US1] Escrever testes em `internal/ui/monitoring_ui_test.go`: nota e **Open Settings** nas duas telas, sem checkbox; **Open Settings** fecha a tela e abre **Settings → Monitoring**; métricas após habilitar (FR-001–FR-003)
- [X] T002 [US1] Remover os checkboxes e adicionar `newDisabledNote` em `internal/ui/monitoring_card.go`, `internal/ui/details_monitoring.go`, `internal/ui/resources_dialog.go` e `internal/ui/instance_monitoring_dialog.go`; `showSettingsSection` e `openMonitoringSettings` em `internal/ui/settings_dialog.go` (depende de T001)
- [X] T003 [US1] Trocar os toques nos checkboxes das telas por `toggleHostMonitoring`/`toggleInstanceMonitoring` nos testes de `internal/ui`

## Phase 2: User Story 2 - See at a Glance Whether Monitoring Is On (Priority: P2)

- [X] T004 [US2] Escrever `TestMonitoringButtonsHighlightWhenEnabled` em `internal/ui/monitoring_ui_test.go` (FR-004)
- [X] T005 [US2] Implementar `highlightHostMonitoring` e `highlightInstanceMonitoring` em `internal/ui/monitoring_loop.go` e o destaque inicial em `internal/ui/window.go` (depende de T004)

## Phase 3: User Story 3 - Readable Monitoring Settings (Priority: P2)

- [X] T006 [US3] Reorganizar **Settings → Monitoring** em `internal/ui/settings_dialog.go` e validar por captura em `800 × 600` (FR-005)

- [X] T009 [US2] Usar `LowImportance` nos botões de ícone de `internal/ui/actions.go` e como estado desligado em `internal/ui/snapshot_status.go` e `internal/ui/monitoring_loop.go`; ajustar `TestMonitoringButtonsHighlightWhenEnabled` (FR-006)

## Phase 4: Polish & Cross-Cutting Concerns

- [X] T007 [P] Atualizar `README.md` e `CHANGELOG.md`
- [X] T008 Executar `make verify` (SonarQube `PASSED`) e registrar em `specs/029-global-monitoring-toggle/validation.md` (SC-001–SC-004)
