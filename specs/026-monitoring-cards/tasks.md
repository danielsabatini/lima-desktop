---

description: "Task list for Monitoring Cards Layout (026)"
---

# Tasks: Monitoring Cards Layout

**Input**: Design documents from `specs/026-monitoring-cards/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [contracts/ui.md](contracts/ui.md)

**Tests**: obrigatórios pelo Princípio VI; complexidade cognitiva `<= 15` por função.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`)

---

## Phase 1: User Story 1 - Toggle Monitoring Reliably (Priority: P1)

- [X] T001 [US1] Escrever teste em `internal/ui/monitoring_ui_test.go` confirmando que o `*widget.Check` nativo está na árvore de **Resources** e da aba **Monitoring** e permanece marcado após o toque (FR-001)
- [X] T002 [US1] Remover o embedding de `*widget.Check` em `syncedCheck` (`internal/ui/details_monitoring.go`) e usar `syncedCheck.Check` em `internal/ui/resources_dialog.go` e `internal/ui/settings_dialog.go` (FR-001)

## Phase 2: User Story 2 - Read Instance Usage at a Glance (Priority: P1)

- [X] T003 [US2] Escrever teste de ausência de interseção entre títulos clicáveis e valores (`assertNoOverlap`) em `internal/ui/monitoring_ui_test.go` (FR-002, SC-002)
- [X] T004 [US2] Criar `usageBar`, `usageRow`, `metricTile`, `keyValueRow`, `cardHeader` e `showStatus` em `internal/ui/monitoring_card.go` (FR-007, FR-008)
- [X] T005 [US2] Adicionar `sizeName`, padding interno e indicador `›` a `metricTrigger` em `internal/ui/chart_trigger.go` (FR-002)
- [X] T006 [US2] Reescrever a aba **Monitoring** em `internal/ui/details_monitoring.go` com os campos da FR-003, removendo campos e formatadores da FR-004, e atualizar `internal/ui/monitoring_ui_test.go`, `internal/ui/monitoring_activity_ui_test.go` e `internal/ui/monitoring_host_ui_test.go`
- [X] T007 [US2] Trocar `compactBox` por espaçamento não negativo em `internal/ui/chart_dialog.go` (FR-002)

## Phase 3: User Story 3 - Read Host Usage at a Glance (Priority: P2)

- [X] T008 [US3] Reescrever `internal/ui/resources_dialog.go` com os cartões **Host overview** e **Instances summary**, sem taxas de I/O do computador (FR-005, FR-006, FR-007)
- [X] T009 [US3] Atualizar a descrição de **Instance monitoring** em `internal/ui/settings_dialog.go`

## Phase 4: Polish & Cross-Cutting Concerns

- [X] T010 [P] Atualizar `README.md`, `CHANGELOG.md` e `docs/learning/026-monitoring-cards.md`
- [X] T011 Executar `make verify` (incluindo SonarQube `PASSED`) e validar visualmente em `800 × 600` e `1024 × 768`, nos temas claro e escuro (SC-003)
