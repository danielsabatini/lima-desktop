---

description: "Task list for Main Window Layout (032)"
---

# Tasks: Main Window Layout

**Input**: Design documents from `specs/032-main-window-layout/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI; cada tarefa de teste MUST ser escrita e falhar antes da implementação correspondente. Testes existentes afetados são atualizados pela mudança de comportamento, sem afrouxar o que verificam. Complexidade cognitiva `<= 15` por função.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`)

---

## Phase 1: User Story 1 - Read the Instance Summary at a Glance (Priority: P1) 🎯 MVP

- [X] T001 [US1] Escrever testes de `connectedNetworkText` em `internal/ui/details_network_test.go`: redes desconhecidas, modo em leitura, rede padrão, `user-v2` como conexão do Lima, redes adicionais com e sem `user-v2` (FR-004, FR-005; [research.md](research.md) R2)
- [X] T002 [US1] Escrever testes de UI em `internal/ui/details_test.go`: cartão **Connected network** ao lado dos outros três; ordem cabeçalho → ícones → cartões → **Shell**/**Console**/**Display**/**CLI** → abas → **Instance information**; botões fora do quadro das abas e inalterados ao trocar de aba; encaixe em `800 × 600` e `1024 × 768` claro/escuro (FR-003, FR-006, NFR-002)
- [X] T003 [US1] Implementar `connectedNetworkText` em `internal/ui/details_network.go` (depende de T001)
- [X] T004 [US1] Implementar o 4º cartão e mover os botões em `internal/ui/details_view.go`, atualizando os testes afetados (`details_tabs_test.go`, `focus_test.go` e outros que dependam da posição) (depende de T002, T003; [research.md](research.md) R3, R4)

- [X] T004a [US1] Escrever testes de largura e de passagem para duas linhas em `internal/ui/details_test.go` e implementar `wrappingColumns` em `internal/ui/frame.go` e `tilesFit` em `internal/ui/details_view.go` (FR-010, FR-011)

- [X] T004b [US1] Igualar os vãos verticais entre os blocos dos detalhes em `internal/ui/details_view.go`, com o teste em `internal/ui/details_test.go` (FR-012)

- [X] T004c [US1] Alinhar os botões às colunas dos cartões em `internal/ui/details_view.go`, com o teste em `internal/ui/details_test.go` (FR-013)

- [X] T004d [US1] Aplicar 8 px entre os blocos da janela principal em `internal/ui/window.go` e `internal/ui/details_view.go`, com o teste em `internal/ui/window_spacing_test.go` (FR-014)
- [X] T004e [US1] Usar os tamanhos 10 e 16 nos cartões em `internal/ui/theme.go` e `internal/ui/details_view.go`, com o teste em `internal/ui/window_spacing_test.go` (FR-015)

## Phase 2: User Story 2 - Read Storage in One Format (Priority: P2)

- [X] T005 [US2] Escrever testes em `internal/ui/details_tabs_test.go`: `Boot | /` com e sem tamanho conhecido; **Root disk**, **Snapshots** e **Shared folders** na 1ª linha e **Additional disks** na 2ª; textos de discos, snapshots, pastas e contagem da aba inalterados (FR-007–FR-009)
- [X] T006 [US2] Implementar em `internal/ui/details_storage.go` (depende de T005; [research.md](research.md) R5)

## Phase 3: User Story 3 - Scan the List and the Activity Without Repetition (Priority: P3)

- [X] T007 [P] [US3] Escrever teste em `internal/ui/instance_list_usage_ui_test.go`: `4 instances | 1 running | 3 stopped`, com `running` em verde (FR-002)
- [X] T008 [P] [US3] Escrever teste em `internal/ui/activity_test.go`: **Activity** aberta e vazia com `No activity yet` só na barra e títulos visíveis (FR-001)
- [X] T009 [US3] Implementar a contagem em `internal/ui/instance_list.go` (depende de T007)
- [X] T010 [US3] Remover a mensagem vazia da lista em `internal/ui/activity_panel.go` (depende de T008; [research.md](research.md) R1)

## Phase 4: Polish & Cross-Cutting Concerns

- [X] T011 [P] Atualizar `README.md` e `CHANGELOG.md` (`Changed`) e criar `docs/learning/032-main-window-layout.md`
- [X] T012 Executar `make verify` (SonarQube `PASSED`), validar o [quickstart.md](quickstart.md) e registrar em `specs/032-main-window-layout/validation.md` (SC-001–SC-004)

## Dependencies

- As três histórias são independentes entre si; dentro de cada uma, testes antes da implementação.
- T011 e T012 dependem das três histórias.

## Implementation Strategy

1. US1 (MVP): cartão e posição dos botões, a mudança de maior impacto visual.
2. US2 e US3 em seguida, cada uma validada pelos seus testes.
3. Polimento, documentação e `make verify`.
