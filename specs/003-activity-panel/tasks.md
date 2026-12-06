# Tasks: Activity Panel

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste antes da implementação correspondente.

## Phase 2: Foundational

- [X] T001 Escrever os testes do histórico em `internal/inventory/history_test.go` para `data-model.md` `Operation.ID` e `History` (spec FR-002, FR-009, FR-011, FR-012, SC-004)
- [X] T002 Implementar o histórico em `internal/inventory/history.go` e `internal/inventory/operations.go` (research.md R1)

## Phase 3: User Story 1 - Follow What Is Happening (Priority: P1)

- [X] T003 [US1] Escrever testes dos itens em andamento, do resumo e dos avisos em `internal/ui/activity_test.go` (contracts/ui.md; spec FR-001–FR-008, SC-001, SC-002)
- [X] T004 [US1] Implementar a área e os itens em `internal/ui/activity_panel.go` (research.md R2)
- [X] T005 [US1] Retirar a faixa dos detalhes e a contagem da barra, e ajustar os testes anteriores, em `internal/ui/window.go`, `internal/ui/details_view.go`, `internal/ui/environment_bar.go` e `internal/ui/operation_feedback.go` (spec FR-007, FR-008, FR-019)

## Phase 4: User Story 2 - Review Recent Results (Priority: P2)

- [X] T006 [US2] Escrever testes dos resultados, do diagnóstico e da ordem em `internal/ui/activity_test.go` (spec FR-009, FR-010, FR-013, SC-003)
- [X] T007 [US2] Implementar os resultados e o diagnóstico em `internal/ui/activity_panel.go`

## Phase 5: User Story 3 - Show or Hide the Area (Priority: P3)

- [X] T008 [US3] Escrever testes de abrir, recolher, preferências, abertura por falha, arraste, teclado e limites em `internal/ui/activity_size_test.go` (spec FR-014–FR-018a, SC-005, SC-007)
- [X] T009 [US3] Implementar a divisória e a altura em `internal/ui/resize_handle.go` (research.md R3, R5)
- [X] T010 [US3] Aplicar os tamanhos de janela em `internal/ui/window.go` e verificar o espaço dos detalhes em 800 × 600 e 1024 × 768 em `internal/ui/activity_size_test.go` (spec FR-017)

## Phase 6: Polish

- [X] T011 Atualizar `README.md`, `CHANGELOG.md`, `docs/learning/003-activity-panel.md` e as notas nos contratos 001 e 002
- [X] T012 Executar `make verify` (spec SC-006)
- [X] T013 Validar `quickstart.md` com o responsável e registrar em `validation.md`

## Dependencies

T001 → T002 → US1 → US2 → US3 → Polish. Commits somente com aprovação do responsável.
