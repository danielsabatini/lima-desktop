# Tasks: Instance Snapshots

**Input**: Design documents from `specs/013-instance-snapshot/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo do botão **Snapshots**, do diálogo (lista, vazio, protegida, falha), das confirmações e da **Activity** em 1024 × 768 e 800 × 600, claro e escuro, e registrar a aprovação em `specs/013-instance-snapshot/checklists/requirements.md` (contracts/ui.md; spec SC-005)

## Phase 2: Foundational (Lima & Inventory)

- [X] T002 [P] Escrever testes de nomes, argumentos, comando copiável, entradas recusadas e leitura da listagem em `internal/lima/snapshot_test.go` (data-model.md: `SnapshotRequest.Name`, `SnapshotRequest.Action`, `SnapshotRequest.Tag`; contracts/limactl.md; spec FR-003, FR-004, FR-008, FR-011)
- [X] T003 Implementar as ações em `internal/lima/actions.go` e `internal/lima/snapshot.go` (data-model.md: `SnapshotRequest.Name`, `SnapshotRequest.Action`, `SnapshotRequest.Tag`; research.md R1, R2)
- [X] T004 Escrever testes em `internal/inventory/snapshots_test.go`: disponibilidade (somente `Stopped`, protegida), nomes, revalidação, confirmação, `apply` sem verificação, ocupação da instância, demora e mensagens (data-model.md: `Request.Snapshot`, `Operation.Snapshot`, `Request.Snapshots`; spec FR-001, FR-003, FR-006, FR-007, FR-009, FR-010, FR-011, SC-002, SC-003)
- [X] T005 Implementar em `internal/inventory/availability.go`, `internal/inventory/snapshots.go` e `internal/inventory/operations.go` (data-model.md: `Request.Snapshot`, `Operation.Snapshot`, `Request.Snapshots`; research.md R6, R7)

## Phase 3: User Story 1 - See and Create Snapshots (Priority: P1) 🎯 MVP

**Independent Test**: Abrir o diálogo de uma instância desligada, criar um snapshot e vê-lo na lista.

- [X] T006 [US1] Escrever testes de UI em `internal/ui/snapshot_test.go`: botão e motivo, carregamento, vazio, falha com nova tentativa, nomes, Enter e Esc, comando, **Activity**, log e encaixe nas janelas com muitos snapshots (contracts/ui.md; spec FR-001–FR-004, FR-008, FR-012, SC-004, SC-005)
- [X] T007 [US1] Implementar `Services.NewSnapshots` em `internal/ui/app.go`, o botão em `internal/ui/actions.go`, o diálogo em `internal/ui/snapshot_dialog.go`, os textos em `internal/ui/operation_feedback.go`, o ajuste em `internal/ui/window.go` e a ligação em `cmd/lima-desktop/main.go` (contracts/ui.md)

## Phase 4: User Story 2 - Apply a Snapshot (Priority: P2)

**Independent Test**: Aplicar um snapshot com confirmação; cancelar e instância protegida não executam.

- [X] T008 [US2] Escrever testes de UI de **Apply** em `internal/ui/snapshot_test.go`: confirmação com foco em **Cancel**, protegida, nomes repetidos ou numéricos, conflito antes de executar (contracts/ui.md; spec FR-005, FR-006, FR-007, FR-011)
- [X] T009 [US2] Implementar **Apply** e a confirmação em `internal/ui/snapshot_dialog.go` (contracts/ui.md)

## Phase 5: User Story 3 - Delete a Snapshot (Priority: P3)

**Independent Test**: Excluir um snapshot e confirmar que os demais permanecem.

- [X] T010 [US3] Escrever testes de UI de **Delete** em `internal/ui/snapshot_test.go`, incluindo exclusão não confirmada (contracts/ui.md; spec FR-005, FR-009, SC-003)
- [X] T011 [US3] Implementar **Delete** em `internal/ui/snapshot_dialog.go` (contracts/ui.md)

## Phase 6: Integration, Docs & Verification

- [X] T012 Integração das quatro operações, tag inexistente e instância preservada no Lima 2.0.0 e 2.3.0 em `internal/lima/snapshot_integration_test.go` (spec SC-001)
- [X] T013 Validar a reversão do conteúdo com convidado real nas duas versões em `LIMA_HOME` temporário e registrar em `specs/013-instance-snapshot/validation.md` (spec SC-001)
- [X] T014 Atualizar `internal/ui/help_dialog.go`, `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/013-instance-snapshot.md`
- [X] T015 Executar `make verify` e registrar em `specs/013-instance-snapshot/validation.md` (spec SC-005)
- [X] T016 Capturar imagens e validar `quickstart.md` na janela real com o responsável (spec SC-004)

## Dependencies & Execution Order

T001 → T002/T003 → T004/T005 → US1 (T006/T007) → US2 (T008/T009) e US3 (T010/T011) → T012–T016.
US2 e US3 usam o mesmo arquivo e são feitas em sequência. Commits e merge na `dev` somente após
`make verify` aprovado e confirmação do responsável.

## Implementation Strategy

MVP = fases 1 a 3 (listar e criar). Depois **Apply** e **Delete**.

## Phase 7: Revision - User Story 4 (Snapshot Indicator)

**Independent Test**: Criar e excluir snapshots e ver o campo e o botão acompanharem, sem abrir o
diálogo.

- [X] T017 Apresentar a revisão visual (campo **Snapshots** nos detalhes e botão destacado, em 1024 × 768 e 800 × 600, claro e escuro) e registrar a aprovação em `specs/013-instance-snapshot/checklists/requirements.md` (contracts/ui.md; spec FR-013, FR-016)
- [X] T018 [US4] Escrever testes em `internal/ui/snapshot_status_test.go`: valores do campo por estado, leitura só da instância selecionada e `Stopped`, nenhuma leitura a cada atualização automática, novas leituras (seleção, volta a `Stopped`, fim de operação, atualização manual), resultado obsoleto descartado, diálogo alimentando o número, cor do botão e encaixe nas janelas (data-model.md: Snapshot Count; spec FR-013–FR-016, SC-006)
- [X] T019 [US4] Implementar `internal/ui/snapshot_status.go` e ligar em `internal/ui/details_view.go`, `internal/ui/actions.go`, `internal/ui/window.go` e `internal/ui/snapshot_dialog.go` (contracts/ui.md; research.md R8)
- [X] T020 Atualizar `README.md`, `CHANGELOG.md` e `docs/learning/013-instance-snapshot.md`
- [X] T021 Executar `make verify` e registrar em `specs/013-instance-snapshot/validation.md`
- [X] T022 Capturar imagens e validar a seção **Snapshot Indicator** do `quickstart.md` na janela real com o responsável

Ordem: T017 → T018/T019 → T020–T022. T016 e T022 podem ser validados juntos.
