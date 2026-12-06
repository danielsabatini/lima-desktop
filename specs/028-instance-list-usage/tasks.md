---

description: "Task list for Instance List Usage Summary (028)"
---

# Tasks: Instance List Usage Summary

**Input**: Design documents from `specs/028-instance-list-usage/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI; cada tarefa de teste MUST ser escrita e falhar antes da implementação correspondente. Complexidade cognitiva `<= 15` por função.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`)

---

## Phase 1: Foundational — Usage Calculation (`internal/inventory`)

- [X] T001 Escrever testes em `internal/inventory/monitoring_instance_usage_test.go`: percentuais, limite de 100%, configuração desconhecida, instância parada, host desabilitado e descarte ao desabilitar (FR-001–FR-004, FR-006)
- [X] T002 Implementar `internal/inventory/monitoring_instance_usage.go` e estender `internal/inventory/monitoring.go` (depende de T001)

## Phase 2: User Story 1 - Spot a Busy Instance in the List (Priority: P1) 🎯 MVP

- [X] T003 [US1] Escrever testes em `internal/ui/instance_list_usage_ui_test.go`: níveis de cor, faixa visível só com o host habilitado, `—` na 1ª coleta e em VM parada, percentuais na 2ª coleta, encaixe em `800 × 600` e `1024 × 768` claro/escuro (FR-005–FR-007, FR-009)
- [X] T004 [US1] Implementar níveis no `usageBar` e `miniUsage` em `internal/ui/monitoring_card.go`, a faixa em `internal/ui/instance_list.go`, o uso em `rowState` (`internal/ui/window.go`) e a medição dos diretórios e a atualização da lista em `internal/ui/monitoring_loop.go` (depende de T002, T003)

## Phase 3: User Story 2 - See How Many Instances Are Running (Priority: P2)

- [X] T005 [US2] Escrever teste da contagem em `internal/ui/instance_list_usage_ui_test.go` (FR-008)
- [X] T006 [US2] Implementar a contagem acima da lista em `internal/ui/instance_list.go` e `internal/ui/window.go` (depende de T005)

## Phase 4: Polish & Cross-Cutting Concerns

- [X] T007 [P] Atualizar `README.md`, `CHANGELOG.md` e criar `docs/learning/028-instance-list-usage.md`
- [X] T008 Executar `make verify` (SonarQube `PASSED`), validar o quickstart e registrar em `specs/028-instance-list-usage/validation.md` (SC-001–SC-004)
