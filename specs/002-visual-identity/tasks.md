# Tasks: Visual Identity

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios (constituição VI); cada teste antes da implementação correspondente.

## Format

`- [ ] ID [P?] [Story?] Descrição com o caminho do arquivo`. `[P]`: pode ser feita em paralelo.

## Phase 1: Setup

Nenhuma tarefa: o projeto e os quality gates já existem.

## Phase 2: Foundational

- [X] T001 Escrever o teste dos pares de contraste e das cores do tema nas duas variantes em `internal/ui/theme_test.go` (research.md R2; contracts/visual.md; spec FR-001–FR-003, SC-001)
- [X] T002 Implementar o tema com as cores aprovadas em `internal/ui/theme.go` (research.md R1; spec FR-008–FR-010)
- [X] T003 Aplicar o tema na criação da janela em `internal/ui/window.go`, com teste em `internal/ui/theme_test.go` (spec FR-008)

## Phase 3: User Story 1 - Readable Interface (Priority: P1)

**Independent Test**: contrastes aprovados e uso por teclado nos dois temas

- [X] T004 [P] [US1] Escrever testes da marca de foco da lista em `internal/ui/focus_test.go` (spec FR-003)
- [X] T005 [P] [US1] Escrever testes da hierarquia da linha e das 5 instâncias visíveis em 1024 × 640 em `internal/ui/readability_test.go` (spec FR-004, FR-005, SC-003)
- [X] T006 [US1] Implementar a marca de foco da lista em `internal/ui/instance_list.go` (research.md R3)
- [X] T007 [US1] Implementar a hierarquia da linha em `internal/ui/instance_list.go` (research.md R4; contracts/visual.md)
- [X] T008 [US1] Estender os testes de sobreposição a todos os diálogos na janela de 800 × 500 em `internal/ui/readability_test.go` e corrigir o que falhar (spec FR-006, FR-007, SC-004)

### Adjustments after validation

- [X] T020 [US1] Diferenciar botões disponíveis e indisponíveis: testes e cores em `internal/ui/theme_test.go` e `internal/ui/theme.go` (spec FR-021; research.md R7)

## Phase 3b: User Story 4 - Details at a Glance (Priority: P2)

**Independent Test**: painel sem rolagem em cada estado na janela de 800 × 500

- [X] T021 [P] [US4] Escrever testes da ordem, dos motivos agrupados, do diálogo de comandos e da ausência de rolagem em `internal/ui/details_test.go` (contracts/ui.md; spec FR-018–FR-020, SC-007)
- [X] T022 [US4] Implementar o novo painel em `internal/ui/details_view.go` e `internal/ui/operation_feedback.go` (research.md R8)
- [X] T023 [US4] Implementar as ações em linha e o diálogo de comandos em `internal/ui/actions.go` (spec FR-020; contracts/ui.md)

## Phase 3c: User Story 5 - Theme Choice (Priority: P3)

**Independent Test**: trocar, reabrir e conferir

- [X] T024 [P] [US5] Escrever testes do seletor, da preferência e de valor desconhecido em `internal/ui/theme_choice_test.go` (spec FR-022, FR-023, SC-008)
- [X] T025 [US5] Implementar o seletor e a preferência em `internal/ui/theme_choice.go`, `internal/ui/theme.go` e `internal/ui/environment_bar.go` (research.md R9)
- [X] T026 [US5] Definir o identificador `lima-desktop` em `cmd/lima-desktop/main.go` (research.md R6, R9)

## Phase 4: User Story 2 - Own Color Palette (Priority: P2)

**Independent Test**: comparar a janela, nas duas variantes, com a paleta aprovada

- [X] T009 [US2] Gerar imagens da janela e dos diálogos nas duas variantes em `.workspace/render/` e obter a conferência do responsável (spec FR-011, SC-002, SC-006)

## Phase 5: User Story 3 - Application Icon (Priority: P3)

**Independent Test**: ícone nos estados vazio e de carregamento; integração instalada e removida

- [X] T010 [P] [US3] Escrever testes do ícone incorporado, igual ao contrato, e da sua exibição nos estados em `internal/ui/brand_test.go` (spec FR-012–FR-014, FR-017)
- [X] T011 [P] [US3] Escrever testes do script com `XDG_DATA_HOME` temporário (instalar, repetir, remover, arquivo alheio preservado, ambiente inválido) em `internal/platform/desktop_script_linux_test.go` (contracts/desktop-integration.md; spec FR-015–FR-015b)
- [X] T012 [US3] Incorporar o ícone em `internal/ui/assets/icon.svg` e `internal/ui/brand.go` e exibi-lo em `internal/ui/states.go` (research.md R5)
- [X] T013 [US3] Definir o ícone da aplicação, junto do tema, em `internal/ui/window.go` (research.md R6)
- [X] T014 [US3] Implementar `scripts/desktop-integration.sh` e os alvos `install-icon` e `uninstall-icon` no `Makefile` (contracts/desktop-integration.md)
- [X] T015 [US3] Com a confirmação do responsável, instalar a integração no ambiente de referência e verificar o ícone e a ausência de item no menu (research.md R6; spec FR-015, quickstart.md US3)

## Phase 6: Polish

- [X] T016 [P] Atualizar `README.md`, `CHANGELOG.md` e `docs/architecture.md`
- [X] T017 [P] Registrar os conceitos de Go em `docs/learning/002-visual-identity.md` (constituição IX)
- [X] T018 Executar `make verify` (spec FR-016, SC-005)
- [X] T019 Executar os cenários de `quickstart.md` com o responsável e registrar o resultado em `validation.md` (SC-002–SC-006)

## Dependencies

- T001 → T002 → T003, antes das user stories.
- US1 antes de US2, que confere o resultado visual; US3 é independente das duas.
- T015 depende de T012–T014. Fase 6 por último.

## Implementation Strategy

Entregar e conferir a US1 (já com a paleta, na fase fundamental), depois US2 e US3. Commits somente
com aprovação do responsável.
