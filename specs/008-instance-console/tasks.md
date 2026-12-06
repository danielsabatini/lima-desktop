# Tasks: Instance Console

**Input**: Design documents from `specs/008-instance-console/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo da posição do botão **Console** (800 × 600 e 1024 × 768) e registrar a escolha aprovada em `specs/008-instance-console/contracts/ui.md` e `specs/008-instance-console/checklists/requirements.md` (spec FR-001)

## Phase 2: Foundational (Blocking Prerequisites)

- [X] T002 [P] Escrever testes de validação de `serial.sock` (diretório real, symlink rejeitado, modo socket, ponte bidirecional Unix e escape `Ctrl+]`) em `internal/platform/console_test.go` (contracts/console.md; spec FR-004, FR-009)
- [X] T003 [P] Implementar validação de socket e conector serial com raw TTY (`golang.org/x/sys/unix` no Linux e stub em outros SOs) em `internal/platform/console.go`, `internal/platform/console_linux.go` e `internal/platform/console_other.go` (research.md R2, R3; contracts/console.md; spec FR-004, FR-009)
- [X] T004 [P] Escrever testes de `ConsoleRequest` (nome inválido, diretório relativo ou divergente, executável relativo, argumentos separados e comando `socat` com quoting) em `internal/lima/console_test.go` (data-model.md: `ConsoleRequest.Name`, `ConsoleRequest.Dir`, `ConsoleRequest.Executable`; spec FR-008, FR-009)
- [X] T005 [P] Implementar `ActionConsole` em `internal/lima/actions.go`, `ConsoleRequest` e comando `socat` em `internal/lima/console.go`, e preencher `Instance.SerialConsole` em `internal/lima/list.go` (data-model.md: `Instance.SerialConsole`, `ConsoleRequest.Name`, `ConsoleRequest.Dir`, `ConsoleRequest.Executable`; spec FR-002, FR-008, FR-009)

## Phase 3: User Story 1 - Open Serial Console of a QEMU Instance (Priority: P1)

**Independent Test**: Em uma VM QEMU em execução (ou durante `Start` com `serial.sock`), abrir o
console em terminal externo, ver saída serial da VM, desconectar com `Ctrl+]` e confirmar que a
VM continua ligada; fechar o Lima Desktop e confirmar que o console continua aberto.

- [X] T006 [US1] Escrever testes de disponibilidade (`Running`, `Start` ativo com socket, `Stopped`, driver não QEMU, socket ausente) e rastreamento de `ActionConsole` (revalidação, permissão durante `Start` e término em `TerminalLaunched`) em `internal/inventory/operations_test.go` (data-model.md: `Instance.SerialConsole`, `Operation`; spec FR-002, FR-003, FR-006)
- [X] T007 [US1] Implementar disponibilidade e rastreamento de `ActionConsole` em `internal/inventory/availability.go` e `internal/inventory/operations.go` (research.md R3; spec FR-002, FR-003, FR-005, FR-006)
- [X] T008 [US1] Adicionar modo `--serial-console` (antes da GUI e do `singleinstance`) e ligação de `Services.OpenConsole` em `cmd/lima-desktop/main.go`, `internal/ui/app.go`, `internal/ui/window.go`, `internal/ui/actions.go`, `internal/ui/restart_button.go`, `internal/ui/theme.go` e `internal/ui/details_view.go` (contracts/console.md, contracts/ui.md; spec FR-001, FR-003, FR-004, FR-005)
- [X] T009 [US1] Escrever testes de integração de `serial.sock` e sessão interativa com `Ctrl+]` em Lima 2.0.0 e 2.3.0 em `internal/lima/console_integration_test.go` (spec SC-001, SC-002)

## Phase 4: User Story 2 - Understand Availability and Use CLI Fallback (Priority: P2)

**Independent Test**: Com VM desligada, driver não QEMU ou falha de terminal externo, verificar
motivos em **Instance information**, orientação na **Activity** e cópia do comando `socat` em
**CLI** sem abrir terminal.

- [X] T010 [US2] Escrever testes de UI (botão **Console**, disponibilidade em `Stopped`/`Running`/`Start`/não-QEMU/sem socket, falha do terminal sugerindo **CLI**, comando `socat` copiável em **CLI** sem lançar e layout em 800 × 600 e 1024 × 768) em `internal/ui/console_test.go` (contracts/ui.md; spec SC-002, SC-004)
- [X] T011 [US2] Implementar textos de andamento/resultado em `internal/ui/operation_feedback.go`, comando `Console` no diálogo **CLI** em `internal/ui/actions.go` e atualizar testes afetados em `internal/ui/details_test.go`, `internal/ui/protect_test.go`, `internal/ui/edit_test.go`, `internal/ui/shell_test.go`, `internal/ui/theme_test.go` e `internal/ui/inventory_ui_test.go` (contracts/ui.md; spec FR-002, FR-006, FR-007, FR-008)

## Phase 5: Polish & Verification

- [X] T012 Atualizar `go.mod` (`go mod tidy` para promover `golang.org/x/sys`), `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/008-instance-console.md` (research.md R2)
- [X] T013 Executar `make verify` e testes de integração (`LIMA_DESKTOP_IT_LIFECYCLE=1`) nas versões 2.0.0 e 2.3.0, registrando o resultado em `specs/008-instance-console/validation.md` (spec SC-001, SC-002, SC-004)
- [X] T014 Capturar imagens da implementação em 800 × 600 e 1024 × 768 e validar `quickstart.md` na janela real com o responsável, registrando em `specs/008-instance-console/validation.md` (spec SC-003, SC-004)

## Dependencies & Execution Order

- T001 (aprovação do protótipo) precede as tarefas de interface (T008, T010, T011).
- Phase 2 (T002/T004 em paralelo → T003/T005) precede Phase 3 (US1) e Phase 4 (US2).
- Cada teste precede a implementação correspondente.
- Commits e merge na `dev` somente após `make verify` aprovado e confirmação do responsável.
