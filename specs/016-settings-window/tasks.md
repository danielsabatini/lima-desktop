# Tasks: Settings Dialog

**Input**: Design documents from `specs/016-settings-window/`

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o mockup da área **Settings** (1024 × 768 e 800 × 600, claro e escuro) e registrar a aprovação em `specs/016-settings-window/checklists/requirements.md` (contracts/ui.md; research.md R1–R3)

## Phase 2: Foundational

- [X] T002 Extrair de `showTroubleshoot` a função que monta o conteúdo da seção **Troubleshoot** e recebe a ação de fechar a área, sem mudar textos nem comportamentos, em `internal/ui/troubleshoot.go`; os testes atuais do **Troubleshoot** continuam aprovados (research.md R4; spec FR-004)

## Phase 3: User Story 1 - Open Settings and Reach Troubleshoot (P1) 🎯 MVP

**Independent Test**: engrenagem → **Settings** com **Troubleshoot** selecionado e o mesmo conteúdo; `Esc`/**Close** devolvem o foco.

- [X] T003 [US1] Escrever testes em `internal/ui/settings_test.go`: título `Settings`, lista com a seção `Troubleshoot` selecionada, conteúdo da seção (log, última falha, avisos, **Check environment again** fechando a área e verificando o ambiente), `Esc` e **Close** devolvendo o foco ao botão, lista alcançável por `Tab`, encaixe em 800 × 600 e 1024 × 768 nos temas claro e escuro, disponibilidade na tela de setup (data-model.md: `Settings Section.name`, `Settings Section.content`; contracts/ui.md; spec FR-002–FR-006, FR-008, SC-001–SC-003)
- [X] T004 [US1] Atualizar `internal/ui/topbar_test.go` para o botão `settings` com `theme.SettingsIcon()` na posição entre **Refresh** e **Help**, e `internal/ui/lifecycle_ui_test.go` e `internal/ui/readability_test.go` para acionar o **Troubleshoot** pelo botão `settings` (spec FR-001, SC-004)
- [X] T005 [US1] Implementar `showSettings` em `internal/ui/settings_dialog.go` (lista de seções de largura 140, separador, conteúdo com rolagem, diálogo 680 × 440 por `showSizedDialog`) com a seção da T002 (research.md R1–R3; data-model.md: `Settings Section.name`, `Settings Section.content`)
- [X] T006 [US1] Trocar o botão em `internal/ui/environment_bar.go` (`settings` com `theme.SettingsIcon()`, removendo `troubleshootGlyph`) e `openTroubleshoot` por `openSettings` em `internal/ui/window.go` (research.md R5; spec FR-001)

## Phase 4: User Story 2 - Updated Icon Legend (P2)

**Independent Test**: **Help** descreve **Settings (gear)** e não cita a chave inglesa.

- [X] T007 [US2] Escrever teste em `internal/ui/topbar_test.go` para a legenda e atualizar a linha da barra superior em `internal/ui/help_dialog.go` (contracts/ui.md, Help Dialog; spec FR-007, SC-004)

## Phase 5: Docs & Verification

- [X] T008 Atualizar `README.md` (parágrafo do **Troubleshoot** e lista de features) e `CHANGELOG.md`, e criar `docs/learning/016-settings-window.md` (spec FR-009, Assumptions; Princípio IX)
- [ ] T009 Executar `make verify` e registrar o resultado em `specs/016-settings-window/validation.md` (`make check` aprovado; `make sonar` não executado sem `SONAR_TOKEN` nesta sessão, dispensado pelo responsável) (spec SC-005)
- [X] T010 Capturar imagens e validar `quickstart.md` na janela real com o responsável, registrando em `specs/016-settings-window/validation.md` (capturas validadas e aprovadas pelo responsável em 2026-12-02)

## Dependencies

T001 → T002 → T003/T004 → T005 → T006 → T007 → T008 → T009 → T010.

T003 e T004 podem ser escritos em paralelo (arquivos diferentes). US2 depende do botão **Settings** da US1.

## Implementation Strategy

MVP: Phases 1–3 (US1). Depois US2 e a fase de documentação e verificação.
