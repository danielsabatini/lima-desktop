# Tasks: Instance Rename

**Input**: Design documents from `specs/011-instance-rename/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo do diálogo **Edit instance** com o campo **Name** (instância desprotegida e protegida, em 1024 × 768 e 800 × 600) e registrar aprovação em `specs/011-instance-rename/checklists/requirements.md` (spec FR-001, SC-003)

## Phase 2: Foundational (Lima & Inventory)

- [X] T002 [P] Escrever testes de `EditRequest.NewName` (rename puro, rename + recursos/compartilhamento, mesmo nome rejeitado, nome inválido rejeitado, comando equivalente `limactl rename`) em `internal/lima/edit_test.go` (data-model.md: `EditRequest.Name`, `EditRequest.NewName`; contracts/limactl.md; spec FR-004, FR-006, FR-008)
- [X] T003 [P] Implementar `ActionRename` em `internal/lima/actions.go` e suporte a `EditRequest.NewName` em `internal/lima/edit.go` (data-model.md: `EditRequest.Name`, `EditRequest.NewName`; research.md R1; spec FR-004, FR-006)
- [X] T004 Escrever testes de disponibilidade (`Protected` bloqueia `ActionRename`), conflito no destino, revalidação e confirmação (`!oldFound && newFound` com valores editados) em `internal/inventory/editing_test.go` (data-model.md: `Request.TargetName`, `Operation.TargetName`; spec FR-002, FR-005, FR-006, SC-002)
- [X] T005 Implementar regras de `ActionRename` em `internal/inventory/availability.go`, `internal/inventory/editing.go` e suporte a `TargetName` em `internal/inventory/operations.go` (data-model.md: `Request.TargetName`, `Operation.TargetName`; research.md R1, R2; spec FR-002, FR-005, FR-006)

## Phase 3: User Story 1 & 2 - Edit Dialog Rename Flow (Priority: P1–P2)

**Independent Test**: Renomear uma instância desligada (e testar bloqueio em instância protegida,
nome duplicado/inválido e revalidação), conferindo **Activity** e seleção automática no novo nome.

- [X] T006 [US1] [US2] Escrever testes de UI em `internal/ui/edit_test.go` cobrindo campo `Name`, desabilitação em instância protegida, validação de nome vazio/inválido/duplicado, comando `limactl rename`, seleção automática após `Renamed` sem banner `"no longer exists"` e encaixe em 800 × 600 e 1024 × 768 (contracts/ui.md; spec FR-001–FR-007, SC-002, SC-003)
- [X] T007 [US1] [US2] Implementar campo `Name` no diálogo em `internal/ui/edit_dialog.go`, feedback `Renaming…` / `Renamed` em `internal/ui/operation_feedback.go` e atualização de seleção/esquecimento em `internal/ui/window.go` e `internal/ui/inventory_ui_test.go` (contracts/ui.md; spec FR-001–FR-007)

## Phase 4: Integration, Docs & Verification

- [X] T008 Adicionar teste de integração de `rename` puro e `rename` combinado com recursos/montagens no Lima 2.0.0 e 2.3.0 em `internal/lima/edit_integration_test.go` (spec SC-001)
- [X] T009 Atualizar `README.md`, `CHANGELOG.md`, `specs/006-instance-editing/contracts/ui.md` e criar `docs/learning/011-instance-rename.md`
- [X] T010 Executar `make verify` (incluindo integração no Lima 2.0.0 e 2.3.0 e SonarQube) e registrar em `specs/011-instance-rename/validation.md` (spec SC-001, SC-003)
- [X] T011 Capturar imagens da implementação em 800 × 600 e 1024 × 768 e validar `quickstart.md` na janela real com o responsável, registrando em `specs/011-instance-rename/validation.md`

## Dependencies & Execution Order

T001 (protótipo aprovado) → T002/T003 → T004/T005 → T006/T007 → T008–T011. Commits e merge na `dev` somente após `make verify` aprovado e confirmação do responsável.
