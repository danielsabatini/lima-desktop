---

description: "Task list for Dialog System (033)"
---

# Tasks: Dialog System (Flat Editorial)

**Input**: Design documents from `specs/033-dialog-system/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI; cada tarefa de teste MUST ser escrita e falhar antes da implementação correspondente. Complexidade cognitiva `<= 15` por função.

**Nota de verificação**: a pedido do responsável, executar `go test ./internal/ui` durante as tarefas e deixar `make verify` somente para o encerramento final de todas as mudanças.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`)

---

## Phase 1: Foundational — Theme Tokens & Modal Shell (`internal/ui`)

- [X] T001 Verificar contraste WCAG AA em `internal/ui/theme_test.go` para `colorSurfaceTint`, `colorWarningSurface` e `colorDangerSurface` nos temas claro e escuro (NFR-001)
- [X] T002 Adicionar `colorSurfaceTint`, `colorWarningSurface` e `colorDangerSurface` em `internal/ui/theme.go`
- [X] T003 Escrever testes do componente modal em `internal/ui/modal_test.go`: painel único e barra lateral *full-bleed*, botão `×`, alinhamento à direita no rodapé, `codeStrip` sem barra de rolagem horizontal, `settingRow`, troca de tema ao vivo, `Esc`/`Enter` e retorno de foco (FR-001–FR-004, FR-008, NFR-002, NFR-003)
- [X] T004 Implementar `internal/ui/modal.go` (`modalDialog` sobre `widget.NewModalPopUp`, `newModal` com barra lateral opcional, `codeStrip`, `settingRow` e `modalBadge`) e limitar o tamanho dos novos modais em `showSizedDialog` (`internal/ui/dialogs.go`; [research.md](research.md) R1–R6)

## Phase 2: User Story 1 - Read and Act on Confirmations Clearly (Priority: P1) 🎯 MVP

- [X] T005 [US1] Escrever/atualizar testes das confirmações em `internal/ui/lifecycle_ui_test.go` e `internal/ui/delete_dialog_test.go`: selo semântico, rodapé alinhado à direita sem ícones redundantes, cor de alerta em Stop/Restart/Unprotect/Quit e perigo em Delete, fechar por `×`/`Esc`/`Cancel` com retorno de foco, encaixe em `800 × 600` e `1024 × 768` (FR-004, FR-005, FR-008)
- [X] T006 [US1] Migrar `confirmAction` (`internal/ui/dialogs.go`), `confirmDelete` (`internal/ui/delete_dialog.go`) e `requestClose` (`internal/ui/quit.go`) para o novo componente modal

## Phase 3: User Story 2 - Navigate Settings Without Overflow or Clutter (Priority: P2)

- [X] T007 [US2] Escrever/atualizar testes de **Settings** em `internal/ui/settings_test.go`: barra lateral *full-bleed*, caminho do log quebrado em linhas sem `HScroll`, ações alinhadas à direita, navegação por teclado (`Tab`, setas, `Esc`, `×`) e encaixe em `800 × 600` e `1024 × 768` claro/escuro (FR-002, FR-006, NFR-002, NFR-003)
- [X] T008 [US2] Migrar `internal/ui/settings_dialog.go` e `internal/ui/troubleshoot.go` para `newModal` com barra lateral, `codeStrip` e `settingRow` ([research.md](research.md) R3, R4)

## Phase 4: User Story 3 - Read Help, CLI Commands and Operation Details Consistently (Priority: P3)

- [X] T009 [P] [US3] Escrever/atualizar testes de **Help**, **CLI commands** e **Operation details** em `internal/ui/topbar_test.go`, `internal/ui/details_test.go` e `internal/ui/activity_test.go`: moldura Flat Editorial, botão `×`, rodapé à direita, comandos em `codeStrip`, `Esc` e retorno de foco (FR-007, FR-008)
- [X] T010 [US3] Migrar `internal/ui/help_dialog.go`, `showCommands` (`internal/ui/actions.go`) e `internal/ui/operation_details.go` para `newReadingModal`; usar `codeStrip` para os comandos e remover `pathRow` em `internal/ui/setup_view.go`

## Phase 5: Polish & Cross-Cutting Concerns

- [X] T013 Atualizar os valores iniciais de **New instance** em `internal/inventory/creation.go`, preservando os valores usados por **Edit**; verificar os campos e o comando equivalente em `internal/ui/create_test.go` (FR-010)
- [X] T014 Migrar **Edit**, **New instance**, **Clone**, **Snapshots**, **Disks**, **Networks**, **Resources** e **Instance monitoring** (e suas confirmações e janelas de CLI) para o padrão Flat Editorial e barra lateral em `internal/ui`, removendo o uso remanescente de `dialog.NewCustom*` (FR-009, SC-001)
- [X] T015 Aplicar selos suaves tingidos (**Proposta 2**) na coluna **Status** da **Activity** (`activity_panel.go`, `activity_steps.go`, `operation_feedback.go`, `theme.go`) e unificar o estado vazio de seleção em **Instances**, **Disks** e **Networks** (`modalEmptyState`, `instanceIcon`) (FR-011, FR-012)
- [X] T011 [P] Atualizar `CHANGELOG.md` (`Changed`) e criar `docs/learning/033-dialog-system.md`
- [X] T012 Rodar `go test ./internal/ui -count=1`, validar visualmente e (quando o responsável autorizar o encerramento final) executar `make verify` (SonarQube `PASSED`) e registrar em `specs/033-dialog-system/validation.md` (SC-001–SC-004)

## Dependencies

- Phase 1 (T001–T004) é pré-requisito para US1, US2 e US3.
- US1, US2 e US3 são independentes entre si após T004; dentro de cada uma, testes antes da implementação.
- Phase 5 depende das fases anteriores.

## Implementation Strategy

1. Phase 1: base do tema e componente modal reutilizável (que também servirá às specs `034` e `035`).
2. US1 (MVP): confirmações (Stop, Restart, Unprotect, Delete, Quit).
3. US2: Settings com barra lateral *full-bleed* (modelo para Edit/New instance).
4. US3: Help, CLI commands e Operation details.
5. Documentação e validação final (`make verify` só ao final de todas as mudanças).
