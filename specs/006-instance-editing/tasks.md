# Tasks: Instance Editing

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste antes da implementação correspondente.

## Phase 2: Foundational

- [X] T001 Escrever os testes do comando e comando equivalente em `internal/lima/edit_test.go` para `data-model.md` `EditRequest` (contracts/limactl.md; spec FR-007, FR-010, FR-013)
- [X] T002 Implementar a edição em `internal/lima/edit.go` e `ActionEdit` em `internal/lima/actions.go` (research.md R1; `data-model.md`: `EditRequest.Name`, `EditRequest.CPUs`, `EditRequest.MemoryGiB`, `EditRequest.DiskGiB`, `EditRequest.ShareHome` e `EditRequest.Home`)
- [X] T003 Escrever os testes de disponibilidade, valores atuais, limites e confirmação em `internal/inventory/editing_test.go` e `availability_test.go` (spec FR-002–FR-004, FR-008)
- [X] T004 Implementar em `internal/inventory/editing.go`, `availability.go` e `operations.go` (research.md R2, R3; spec SC-003)

## Phase 3: User Story 1 & 2 - Edit Dialog and Home Sharing (Priority: P1–P2)

- [X] T005 [US1] [US2] Escrever os testes do botão, diálogo, comando equivalente, aviso de pastas e acompanhamento em `internal/ui/edit_test.go` (contracts/ui.md; spec FR-001–FR-011)
- [X] T006 [US1] [US2] Implementar em `internal/ui/edit_dialog.go`, `details_view.go`, `actions.go`, `operation_feedback.go`, `window.go`, `app.go` e `cmd/lima-desktop/main.go`

## Phase 4: User Story 3 - Update Instance Information Guidance (Priority: P3)

- [X] T007 [US3] Remover a orientação do terminal e atualizar os testes em `internal/ui/instance_notes.go`, `instance_notes_test.go` e `details_test.go` (spec FR-012)

## Phase 5: Polish

- [X] T008 Integração: editar recursos e compartilhamento no Lima 2.0.0 e 2.3.0 em `internal/lima/edit_integration_test.go` (spec SC-001, SC-002)
- [X] T009 Verificar o diálogo em 800 × 600 e 1024 × 768 em `internal/ui/edit_test.go`
- [X] T010 Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/006-instance-editing.md`
- [X] T011 Executar `make verify` (spec SC-004)
- [X] T012 Validar `quickstart.md` com o responsável e registrar em `specs/006-instance-editing/validation.md`

## Dependencies

T001–T004 → US1/US2 → US3 → Polish. Commits somente com aprovação do responsável.
