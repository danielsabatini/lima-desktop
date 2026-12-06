# Tasks: Instance Graphical Display

**Input**: Design documents from `specs/015-instance-display/`

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo (opção no **Edit**, barra com **Display**, motivos e avisos; 1024 × 768 e 800 × 600, claro e escuro) e registrar a aprovação em `specs/015-instance-display/checklists/requirements.md` (contracts/ui.md; spec SC-005)

## Phase 2: Foundational

- [X] T002 [P] Escrever testes em `internal/lima/display_test.go` e `internal/lima/edit_test.go`: listagem de `Display`/`DisplayActive`, `--set` no edit e no rename, leitura validada da sessão (link, tamanho, endereço, senha), comando sem senha e `GuestGraphics` (data-model.md: `Instance.Display`, `Instance.DisplayActive`, `EditRequest.Display`, DisplaySession; spec FR-001, FR-002, FR-005, FR-009)
- [X] T003 Implementar em `internal/lima/list.go`, `internal/lima/edit.go` e `internal/lima/display.go` (research.md R2, R3, R5)
- [X] T004 [P] Escrever testes e implementar `internal/platform/viewer.go` (procura do visualizador, arquivo .vv 0600 em diretório 0700, sem senha nos argumentos, limpeza) (research.md R4; spec FR-004, FR-005)
- [X] T005 Escrever testes e implementar a disponibilidade de `ActionDisplay`, o `Display` em `BuildEditRequest`/`ConfirmEdit`/`RecheckEdit` e o driver do convidado em `internal/inventory` (data-model.md: Guest `graphics`, ActionDisplay availability; spec FR-001–FR-003, FR-007)

## Phase 3: User Story 1 - Open the Graphical Display (P1) 🎯 MVP

- [X] T006 [US1] Escrever testes de UI: opção no **Edit** (comando, confirmação, outro modo preservado), botão **Display**, **Activity**, comando em **CLI commands** sem senha, senha ausente do log, encaixe nas janelas (contracts/ui.md; spec FR-001–FR-006, FR-009, SC-002, SC-004, SC-005)
- [X] T007 [US1] Implementar em `internal/ui/edit_dialog.go`, `internal/ui/actions.go`, `internal/ui/window.go`, `internal/ui/app.go`, `internal/ui/operation_feedback.go` e `cmd/lima-desktop/main.go`

## Phase 4: User Story 2 - Reasons (P2)

- [X] T008 [US2] Escrever testes de UI dos quatro motivos e implementar em `internal/inventory/availability.go` e `internal/ui` (spec FR-003, SC-003)

## Phase 5: User Story 3 - Guest Driver (P3)

- [X] T009 [US3] Escrever testes e implementar o aviso de driver e a nota de resolução em `internal/ui/instance_notes.go` e a consulta em `internal/ui/window.go` (spec FR-007, FR-008)

## Phase 6: Integration, Docs & Verification

- [X] T010 Integração no Lima 2.0.0 e 2.3.0 em `internal/lima/display_integration_test.go`: edit vnc/none listado, rename com `--set` (spec SC-001)
- [X] T011 Validar na `debian-13-gui` (sessão, visualizador autenticado, fechar sem afetar a VM, senha fora do log) e registrar em `specs/015-instance-display/validation.md` (spec SC-002, SC-004)
- [X] T012 Atualizar `internal/ui/help_dialog.go`, `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/015-instance-display.md`
- [X] T013 Executar `make verify` e registrar em `specs/015-instance-display/validation.md`
- [X] T014 Capturar imagens e validar `quickstart.md` na janela real com o responsável

## Dependencies

T001 → T002/T003, T004 → T005 → US1 → US2 → US3 → T010–T014.
