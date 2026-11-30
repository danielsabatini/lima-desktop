# Tasks: Visual Identity

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios (constituição VI); cada teste antes da implementação correspondente.

## Format

`- [ ] ID [P?] [Story?] Descrição com o caminho do arquivo`. `[P]`: pode ser feita em paralelo.

## Phase 1: Setup

Nenhuma tarefa: o projeto e os quality gates já existem.

## Phase 2: Foundational

- [ ] T001 Escrever o teste dos pares de contraste e das cores do tema nas duas variantes em `internal/ui/theme_test.go` (research.md R2; contracts/visual.md; spec FR-001–FR-003, SC-001)
- [ ] T002 Implementar o tema com as cores aprovadas em `internal/ui/theme.go` (research.md R1; spec FR-008–FR-010)
- [ ] T003 Aplicar o tema na criação da janela em `internal/ui/window.go`, com teste em `internal/ui/theme_test.go` (spec FR-008)

## Phase 3: User Story 1 - Readable Interface (Priority: P1)

**Independent Test**: contrastes aprovados e uso por teclado nos dois temas

- [ ] T004 [P] [US1] Escrever testes do contorno de foco da lista em `internal/ui/focus_test.go` (spec FR-003)
- [ ] T005 [P] [US1] Escrever testes da hierarquia da linha e das 5 instâncias visíveis em 1024 × 640 em `internal/ui/readability_test.go` (spec FR-004, FR-005, SC-003)
- [ ] T006 [US1] Implementar o contorno de foco da lista em `internal/ui/instance_list.go` (research.md R3)
- [ ] T007 [US1] Implementar a hierarquia da linha em `internal/ui/instance_list.go` (research.md R4; contracts/visual.md)
- [ ] T008 [US1] Estender os testes de sobreposição a todos os diálogos na janela de 800 × 500 em `internal/ui/readability_test.go` e corrigir o que falhar (spec FR-006, FR-007, SC-004)

## Phase 4: User Story 2 - Own Color Palette (Priority: P2)

**Independent Test**: comparar a janela, nas duas variantes, com a paleta aprovada

- [ ] T009 [US2] Gerar imagens da janela e dos diálogos nas duas variantes em `.workspace/render/` e obter a conferência do responsável (spec FR-011, SC-002, SC-006)

## Phase 5: User Story 3 - Application Icon (Priority: P3)

**Independent Test**: ícone nos estados vazio e de carregamento; integração instalada e removida

- [ ] T010 [P] [US3] Escrever testes do ícone incorporado, igual ao contrato, e da sua exibição nos estados em `internal/ui/brand_test.go` (spec FR-012–FR-014, FR-017)
- [ ] T011 [P] [US3] Escrever testes do script com `XDG_DATA_HOME` temporário (instalar, repetir, remover, arquivo alheio preservado, ambiente inválido) em `internal/platform/desktop_script_linux_test.go` (contracts/desktop-integration.md; spec FR-015–FR-015b)
- [ ] T012 [US3] Incorporar o ícone em `internal/ui/assets/icon.svg` e `internal/ui/brand.go` e exibi-lo em `internal/ui/states.go` (research.md R5)
- [ ] T013 [US3] Definir o identificador e o ícone da aplicação em `cmd/lima-desktop/main.go` (research.md R6)
- [ ] T014 [US3] Implementar `scripts/desktop-integration.sh` e os alvos `install-icon` e `uninstall-icon` no `Makefile` (contracts/desktop-integration.md)
- [ ] T015 [US3] Com a confirmação do responsável, instalar a integração no ambiente de referência e verificar o ícone e a ausência de item no menu (research.md R6; spec FR-015, quickstart.md US3)

## Phase 6: Polish

- [ ] T016 [P] Atualizar `README.md`, `CHANGELOG.md` e `docs/architecture.md`
- [ ] T017 [P] Registrar os conceitos de Go em `docs/learning/002-visual-identity.md` (constituição IX)
- [ ] T018 Executar `make verify` (spec FR-016, SC-005)
- [ ] T019 Executar os cenários de `quickstart.md` com o responsável e registrar o resultado em `validation.md` (SC-002–SC-006)

## Dependencies

- T001 → T002 → T003, antes das user stories.
- US1 antes de US2, que confere o resultado visual; US3 é independente das duas.
- T015 depende de T012–T014. Fase 6 por último.

## Implementation Strategy

Entregar e conferir a US1 (já com a paleta, na fase fundamental), depois US2 e US3. Commits somente
com aprovação do responsável.
