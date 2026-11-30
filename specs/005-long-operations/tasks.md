# Tasks: Long Operations

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste antes da implementação correspondente.

## Phase 2: Foundational

- [X] T001 Escrever os testes da leitura linha a linha e dos eventos em `internal/lima/runner_test.go` e `internal/lima/watch_test.go` para `data-model.md` `Event.Instance` e `Event.Description` (contracts/limactl.md)
- [X] T002 Implementar em `internal/lima/runner.go` e `internal/lima/watch.go` (research.md R2)
- [X] T003 Escrever os testes das operações por número em `internal/inventory/operations_test.go`
- [X] T004 Refatorar `internal/inventory/operations.go` para atualizar operações pelo número

## Phase 3: User Story 1 - Recognize Operations in Progress (Priority: P1)

- [X] T005 [US1] Escrever os testes das fases e do reconhecimento em `internal/inventory/phases_test.go` e `recognize_test.go` para `data-model.md` `Phase` e `Operation.Recognized` (spec FR-001–FR-004)
- [X] T006 [US1] Implementar em `internal/inventory/phases.go` e `recognize.go` (research.md R5)
- [X] T007 [US1] Escrever testes da interface em `internal/ui/recognize_test.go` (contracts/ui.md; spec FR-002, FR-003, FR-005, SC-001, SC-002)
- [X] T008 [US1] Ligar a observação em `internal/ui/window.go`, `app.go` e `cmd/lima-desktop/main.go` e marcar os itens em `internal/ui/activity_panel.go`

## Phase 4: User Story 2 - Follow a Shutdown (Priority: P2)

- [X] T009 [US2] Escrever os testes das etapas e do estado `Forced` em `internal/lima/progress_test.go` e `internal/inventory/operations_test.go` (spec FR-006, FR-007)
- [X] T010 [US2] Implementar em `internal/lima/progress.go`, `internal/inventory/operations.go` e `internal/ui/operation_feedback.go` (research.md R7)

## Phase 5: User Story 3 - Stop an Instance That Is Starting (Priority: P3)

- [X] T011 [US3] Escrever os testes em `internal/inventory/availability_test.go`, `operations_test.go` e `internal/ui/lifecycle_ui_test.go` para `data-model.md` `Operation.Interrupted` (spec FR-008, FR-009)
- [X] T012 [US3] Implementar em `internal/inventory/availability.go`, `operations.go` e `internal/ui/dialogs.go` (research.md R6)

## Phase 6: Polish

- [X] T013 Integração: watch e etapas do desligamento no Lima 2.0.0 e 2.3.0 em `internal/lima/watch_integration_test.go` e `lifecycle_integration_test.go` (spec SC-001, SC-003)
- [X] T014 Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/005-long-operations.md`
- [X] T015 Executar `make verify` (spec FR-010, SC-004)
- [X] T016 Validar `quickstart.md` com o responsável e registrar em `validation.md`

## Dependencies

T001–T004 → US1 → US2 → US3 → Polish. Commits somente com aprovação do responsável.
