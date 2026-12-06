# Tasks: Top Bar Refinement and Help Dialog

**Input**: Design documents from `specs/010-top-bar-and-help/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar os protótipos da barra superior, rodapé com Activity recolhida/expandida, valores em negrito e diálogo Help, e registrar aprovação em `specs/010-top-bar-and-help/checklists/requirements.md`

## Phase 2: User Story 1, 2 & 3 - Top Bar, Footer Summary, Bold Values and Help Dialog

- [X] T002 [US1] [US2] [US3] Escrever testes da barra superior (3 ícones de tema, chave inglesa em Troubleshoot, Refresh), resumo do ambiente na barra da Activity (recolhida e expandida, separador ` | `), valores em negrito nos detalhes e diálogo Help (seções, Esc/Close, retorno de foco, 800 × 600 e 1024 × 768) em `internal/ui/topbar_test.go` e atualizar `internal/ui/theme_choice_test.go` (contracts/ui.md; spec FR-001–FR-007, SC-001–SC-003)
- [X] T003 [US1] Implementar `themeSwitcher` com 3 ícones SVG originais em `internal/ui/theme_choice.go` e redesenhar a barra superior com separador vertical reativo ao tema em `internal/ui/environment_bar.go` (research.md R1; spec FR-001–FR-003)
- [X] T004 [US2] Exibir o resumo do ambiente (`Lima <versão> | <os>/<arch> | <LIMA_HOME>`) no canto direito do cabeçalho da Activity em `internal/ui/activity_panel.go` e conectar em `internal/ui/window.go` (research.md R2; spec FR-004)
- [X] T005 [US3] Implementar o diálogo `Help` em `internal/ui/help_dialog.go`, aplicar negrito (12 pt) nos valores de `internal/ui/details_view.go`, ligar em `internal/ui/window.go` e atualizar testes afetados em `internal/ui/inventory_ui_test.go` e `internal/ui/lifecycle_ui_test.go` (research.md R3; spec FR-005–FR-007)

## Phase 3: Polish & Verification

- [X] T006 Atualizar `README.md`, `CHANGELOG.md`, `specs/002-visual-identity/contracts/ui.md`, `specs/009-instance-access/contracts/ui.md` e criar `docs/learning/010-top-bar-and-help.md`
- [X] T007 Executar `make verify` (incluindo integração Lima 2.0.0 e 2.3.0 e SonarQube) e registrar em `specs/010-top-bar-and-help/validation.md` (spec SC-004)
- [X] T008 Capturar imagens da implementação final em 800 × 600 e 1024 × 768 e validar `quickstart.md` na janela real com o responsável, registrando em `specs/010-top-bar-and-help/validation.md`

## Dependencies & Execution Order

T001 → T002 → T003/T004/T005 → T006 → T007 → T008. Commits e merge na `dev` somente após `make verify` aprovado e confirmação do responsável.
