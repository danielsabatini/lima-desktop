# Tasks: Instance Creation

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste antes da implementação correspondente.

## Phase 2: Foundational

- [X] T001 Escrever os testes do comando de criação e do comando equivalente em `internal/lima/create_test.go` para `data-model.md` `CreateRequest.Name`, `CreateRequest.Template`, `CreateRequest.CPUs`, `CreateRequest.MemoryGiB`, `CreateRequest.DiskGiB` e `CreateRequest.ShareHome` (contracts/limactl.md; spec FR-003, FR-007, FR-010, FR-014)
- [X] T002 Implementar a criação em `internal/lima/create.go` e a ação `Create` em `internal/lima/actions.go` (research.md R2)
- [X] T003 Escrever os testes da lista de modelos em `internal/lima/templates_test.go` (contracts/limactl.md; spec FR-002)
- [X] T004 Implementar a lista de modelos em `internal/lima/templates.go` e `internal/lima/info.go` (research.md R1, R5, R6)
- [X] T005 Escrever os testes da criação como operação em `internal/inventory/creation_test.go` para `data-model.md` `Operation` (spec FR-004–FR-006)
- [X] T006 Implementar a criação como operação em `internal/inventory/operations.go` (research.md R3)

## Phase 3: User Story 1 - Create an Instance from a Template (Priority: P1)

- [X] T007 [US1] Escrever testes do botão, dos modelos, do nome, do cancelamento e do acompanhamento em `internal/ui/create_test.go` (contracts/ui.md; spec FR-001, FR-004, FR-008, FR-009, FR-018, SC-001, SC-004, SC-005)
- [X] T008 [US1] Implementar a janela em `internal/ui/create_dialog.go`, o botão em `internal/ui/window.go`, os textos em `internal/ui/operation_feedback.go` e `internal/ui/states.go` e a ligação em `internal/ui/app.go` e `cmd/lima-desktop/main.go`

## Phase 4: User Story 2 - Choose Resources (Priority: P2)

- [X] T009 [P] [US2] Escrever os testes dos recursos do computador em `internal/platform/resources_linux_test.go` para `data-model.md` `HostResources.MemoryGiB` e `HostResources.FreeDiskGiB`
- [X] T010 [US2] Implementar a leitura em `internal/platform/resources_linux.go` e `resources_other.go` (research.md R4)
- [X] T011 [US2] Escrever testes dos valores iniciais e limites em `internal/inventory/creation_test.go` para `data-model.md` `Defaults`, `CreateRequest.CPUs`, `CreateRequest.MemoryGiB`, `CreateRequest.DiskGiB` e `HostResources.CPUs` (spec FR-011–FR-013, SC-004)
- [X] T012 [US2] Implementar os limites em `internal/inventory/creation.go` e os campos em `internal/ui/create_dialog.go`, com testes em `internal/ui/create_test.go`

## Phase 5: User Story 3 - Share the Home Folder and Start (Priority: P3)

- [X] T013 [US3] Escrever testes do compartilhamento e do início após criar em `internal/ui/create_test.go` (spec FR-014, FR-015, SC-002)
- [X] T014 [US3] Implementar as duas opções em `internal/ui/create_dialog.go` e `internal/ui/window.go`

## Phase 6: User Story 4 - Explain Outdated Information (Priority: P4)

- [X] T015 [US4] Escrever o teste do aviso em `internal/ui/recovery_ui_test.go` (spec FR-016)
- [X] T016 [US4] Definir a mensagem em `internal/ui/window.go`

## Phase 7: User Story 5 - See What Is Happening (Priority: P2)

- [X] T022 [US5] Escrever os testes da leitura das etapas e da saída durante a execução em `internal/lima/progress_test.go` e `internal/lima/runner_test.go` para `data-model.md` `Step.Key` e `Step.Text` (research.md R8; spec FR-020–FR-022)
- [X] T023 [US5] Implementar em `internal/lima/progress.go`, `runner.go`, `actions.go` e `create.go`
- [X] T024 [US5] Escrever os testes das etapas da operação em `internal/inventory/progress_test.go` para `data-model.md` `Step.StartedAt` e `Step.FinishedAt`
- [X] T025 [US5] Implementar em `internal/inventory/progress.go` e `operations.go`
- [X] T026 [US5] Escrever testes das linhas, do resumo e da altura em `internal/ui/steps_test.go` (contracts/ui.md; spec FR-019, FR-023)
- [X] T027 [US5] Implementar em `internal/ui/activity_steps.go` e `activity_panel.go`
- [X] T028 [US5] Verificar as etapas com o `limactl` real em `internal/lima/create_integration_test.go` e `lifecycle_integration_test.go` (spec SC-008)
- [X] T029 [US5] Atualizar documentação e executar `make verify`

## Phase 8: Read the Templates Ahead

- [X] T030 [US1] Ler os modelos em segundo plano ao ficar pronto, com testes em `internal/ui/create_test.go`, em `internal/ui/create_dialog.go` e `internal/ui/window.go` (spec FR-002)

## Phase 9: User Story 6 - Protect Against Deletion (Priority: P3)

- [X] T031 [US6] Escrever os testes em `internal/lima/protect_test.go`, `internal/inventory/protect_test.go` e `internal/ui/protect_test.go` para `data-model.md` `Operation` (spec FR-024–FR-027)
- [X] T032 [US6] Implementar em `internal/lima/actions.go`, `internal/inventory/` e `internal/ui/`, com os cadeados em `internal/ui/assets/`
- [X] T033 [US6] Verificar com o `limactl` real em `internal/lima/create_integration_test.go` (spec SC-009)
- [X] T034 [US6] Atualizar documentação e executar `make verify`

## Phase 10: Polish

- [X] T017 Escrever e executar os testes de integração da criação e dos modelos em `internal/lima/create_integration_test.go` (spec SC-002, SC-003, SC-006)
- [X] T018 Verificar a janela em 800 × 600 e 1024 × 768 em `internal/ui/create_test.go`
- [X] T019 Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/004-instance-creation.md`
- [X] T020 Executar `make verify` (spec FR-017, SC-007)
- [X] T021 Validar `quickstart.md` com o responsável e registrar em `specs/004-instance-creation/validation.md`

## Dependencies

T001–T006 → US1 → US2 → US3 → US4 → US5 → T021. US4 não depende das anteriores. US5 foi
acrescentada durante a validação. Commits somente com
aprovação do responsável.

## Phase 11: Protection Icon

- [X] T035 [US6] Testar e ajustar o cadeado, que passa a mostrar o estado, e o motivo da exclusão em `internal/ui/protection.go` e `internal/inventory/availability.go` (spec FR-025)
- [X] T036 [US6] Executar `make verify` e validar com o responsável
- [X] T037 Testar e mover os motivos e os problemas para a área "Instance information", distinta da "Activity", em `internal/ui/details_view.go`, `actions.go`, `window.go` e `details_test.go` (spec FR-028, FR-029)
- [X] T038 Executar `make verify` e validar com o responsável
- [X] T039 Testar e mostrar os avisos da instância em `internal/ui/instance_notes.go` e `details_view.go` (spec FR-028)
- [X] T040 Testar e mostrar as pastas alcançadas e os demais avisos em `internal/lima/list.go`, `mounts_test.go` e `internal/ui/instance_notes.go`, para `data-model.md` `Mount.Location` e `Mount.Writable` (spec FR-028)
