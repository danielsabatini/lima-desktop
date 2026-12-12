---

description: "Task list for Documentation and Specification Consistency Review (038)"
---

# Tasks: Documentation and Specification Consistency Review

**Input**: Design documents from `specs/038-docs-consistency-review/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md)

## Format: `[ID] [P?] [Story] Description`

## Phase 1: User Story 1 - Traceable and Compliant Records (Priority: P1)

- [X] T001 [P] [US1] Registrar em `specs/037-macos-dmg-release/tasks.md` a correção de foco (`bc00b0b`) e tornar o `plan.md` coerente (FR-001)
- [X] T002 [P] [US1] Manter o SC-001 da `037` pendente na `T007` e mapear os critérios em `specs/037-macos-dmg-release/validation.md` (FR-002)
- [X] T003 [P] [US1] Reclassificar o uso justificado de arquivos internos do Lima em `012`, `015`, `021` e `024`, e substituir o rótulo "Desvio aprovado" da `016` pela categoria "Não conforme" com a exceção aprovada (FR-003)
- [X] T004 [P] [US1] Completar os Constitution Checks de `003` a `007`, `020` e `021` (FR-004)
- [X] T005 [P] [US1] Substituir as evidências em `.workspace/` de `012`, `014` e `016` (FR-005)
- [X] T006 [P] [US1] Registrar a remoção do CI em `specs/001-instance-manager/` e em `specs/036-macos-support/` (FR-006)

## Phase 2: User Story 2 - Closed and Superseded Records (Priority: P2)

- [X] T007 [P] [US2] Acrescentar notas de encerramento em `022`, `023`, `024`, `025`, `032`, `034` e `036` (FR-007)
- [X] T008 [P] [US2] Declarar as substituições `022` → `016` e `032` → `028` e a substituição parcial de `022` a `024` (FR-008)
- [X] T009 [P] [US2] Anotar os caminhos reais na `T068` da `001` e nas tarefas `T011` e `T023` da `036` (FR-009)
- [X] T010 [P] [US2] Ligar SCs e NFRs sem rastreamento a evidências em `006` a `012`, `015`, `019` a `024` e `033`, e justificar o item de escopo do checklist da `031` (FR-012)

## Phase 3: User Story 3 - Accurate Product Documentation (Priority: P3)

- [X] T011 [P] [US3] Atualizar `docs/learning/` 004, 008, 016, 023 e 024 a partir do código vigente (FR-010)
- [X] T012 [P] [US3] Corrigir `docs/user-guide.md`, `docs/release.md`, `CHANGELOG.md`, `SECURITY.md` e `docs/diagrams/release-pipeline.mmd` (FR-011)

## Phase 4: Polish & Cross-Cutting Concerns

- [X] T013 Verificar SC-001 a SC-005 e FR-013 e registrar em `specs/038-docs-consistency-review/validation.md`
