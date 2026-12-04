---

description: "Task list for Dead Code Cleanup (031)"
---

# Tasks: Dead Code Cleanup

**Input**: Design documents from `specs/031-dead-code-cleanup/`

**Prerequisites**: [spec.md](spec.md)

## Format: `[ID] [P?] [Story] Description`

## Phase 1: User Story 1 - Only Used Code in the Product (Priority: P1)

- [X] T001 [US1] Remover `inventory.Check`, `Tracker.DiskOperation`, `Store.Presence`/`Presence` e `ForwardedPort.Loopback` de `internal/inventory`, com os testes usando `CheckAction`, `Tracker.latest` e `ExposedBeyondLoopback` (FR-001, FR-002)
- [X] T002 [US1] Mover os auxiliares de teste da UI para `internal/ui/test_accessors_test.go` e remover `editLabel` de `internal/ui/edit_dialog.go` (FR-001, FR-003)
- [X] T003 [US1] Confirmar com `deadcode` e com a varredura de tipos, constantes e variáveis sem referência (SC-001)
- [X] T004 Executar `make verify` (SonarQube `PASSED`) e registrar em `specs/031-dead-code-cleanup/validation.md` (SC-002)
