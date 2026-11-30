# Tasks: Instance Shell

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

## Phase 1: Setup

- [X] T001 Apresentar o protótipo e registrar a aprovação da posição e dos estados em `specs/007-instance-shell/contracts/ui.md`.

## Phase 2: Foundations

- [X] T002 [P] Cobrir nome inválido, argumentos separados e `--start=false` em `internal/lima/shell_test.go`.
- [X] T003 [P] Cobrir seleção de terminal, preservação de argumentos incluindo espaços, ausência de lançador e falha de processo em `internal/platform/terminal_test.go`.
- [X] T004 [P] Implementar argumentos e comando copiável em `internal/lima/shell.go`, conforme `data-model.md`: `ShellRequest.Name` e `ShellRequest.LimaPath`; FR-003, FR-005 e FR-007.
- [X] T005 [P] Implementar a abertura independente em `internal/platform/terminal.go`, conforme `contracts/terminal.md`; FR-003, FR-004, FR-006 e FR-007.

## Phase 3: User Story 1 - Open an Instance Shell

**Independent Test**: Em uma VM `Running`, abrir outro terminal, executar um comando, interromper
outro, sair e conferir que a VM continua ligada.

- [X] T006 [US1] Testar revalidação e fim do pedido sem aguardar a sessão em `internal/inventory/operations_test.go`.
- [X] T007 [US1] Reutilizar disponibilidade e rastreamento do pedido em `internal/inventory/availability.go` e `internal/inventory/operations.go`; FR-002, FR-004 e FR-006.
- [X] T008 [US1] Ligar o lançador ao ambiente descoberto e à ação **Shell** em `cmd/lima-desktop/main.go`, `internal/ui/app.go`, `internal/ui/window.go`, `internal/ui/actions.go` e `internal/ui/details_view.go`; FR-001 e FR-003.
- [X] T009 [US1] Validar interatividade e isolamento com Lima 2.0.0 e 2.3.0 em `internal/lima/shell_integration_test.go` e registrar evidência em `specs/007-instance-shell/validation.md`; SC-001 e SC-002.

## Phase 4: User Story 2 - Explain Availability and Offer the Command

**Independent Test**: Com VM desligada ou lançador indisponível, verificar motivo e recuperar
o comando em **CLI**.

- [X] T010 [US2] Cobrir disponibilidade, cópia sem execução, erro do terminal e dimensões em `internal/ui/shell_test.go`; SC-002 e SC-003.
- [X] T011 [US2] Exibir motivos, comando equivalente e resultado do lançamento em `internal/ui/actions.go` e `internal/ui/operation_feedback.go`; FR-002, FR-005 e FR-006.

## Phase 5: Verification and Delivery

- [X] T012 Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/007-instance-shell.md`.
- [X] T013 Executar `make verify` e registrar o resultado em `specs/007-instance-shell/validation.md`.
- [X] T014 Apresentar capturas da implementação nas duas dimensões e registrar a validação na janela real em `specs/007-instance-shell/validation.md`.

## Dependencies and Implementation Strategy

Após T001, os testes do comando e do lançador (T002/T003) podem ser preparados em paralelo;
T004 e T005 dependem dos testes respectivos. US1 implementa o fluxo mínimo e US2 completa os
resultados e a recuperação. Testes precedem a implementação que cobrem. A integração na `dev`
depende das verificações e da aprovação do responsável.
