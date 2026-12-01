# Implementation Plan: Top Bar Refinement and Help Dialog

**Branch**: `010-top-bar-and-help` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Redesenhar a barra superior com ícone e nome **Lima Desktop** à esquerda e dois grupos de botões
de ícone compactos à direita (`System`/`Light`/`Dark` | `Refresh`/`Troubleshoot`/`Help`), mover o
resumo técnico do ambiente (`Lima <versão> | <os>/<arch> | ~/.lima`) para o canto direito da barra
da **Activity**, criar o diálogo **Help (`?`)** e colocar os valores do quadro de detalhes em
negrito (`12 pt`).

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (nenhuma dependência nova)
- **Storage**: mantém apenas a preferência `theme` da spec 002
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768 nos temas claro e escuro,
  `make verify` (incluindo Lima 2.0.0 e 2.3.0 e SonarQube)
- **Target Platform**: Linux AMD64 (sem alterar pacotes portáteis sem Fyne)
- **Project Type**: Aplicação desktop

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem novos links/comandos externos inseguros; link fixo oficial | Conforme | Conforme | Link fixo `https://lima-vm.io/docs/` via `documentationLink` |
| II — Simplicity & Additive Evolution | Sem dependências novas; reaproveitar padrões existentes | Conforme | Conforme | Reaproveita `showDialog`, `fixedRow`, `appIcon`, `themePreference` |
| III — Idiomatic Go | Go idiomático, inglês no código, baixa complexidade | Conforme | Conforme | Novo `help_dialog.go` pequeno e isolado |
| IV — Native Lima Integration | Sem alteração no contrato com o Lima | Conforme | Conforme | Apenas UI sobre `environment.Environment` |
| V — Operational Robustness | Sem bloquear UI; foco restaurado ao fechar diálogo | Conforme | Conforme | `showDialog(..., opener, nil)` |
| VI — Quality & Testability | Testes antes do código, `-race`, `make verify` | Conforme | Conforme | `topbar_test.go`, atualização de testes existentes e `make verify` |
| VII — UX & Portability | Ícones SVG originais; 800 × 600 e 1024 × 768 | Conforme | Conforme | R1–R3: protótipos aprovados nos dois tamanhos e temas |
| VIII — Spec-Driven Development | Spec aprovada → plano → tarefas → análise → implementação | Conforme | Conforme | Fluxo completo seguido |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR, docs e nota de aprendizado | Conforme | Conforme | `README.md`, `CHANGELOG.md`, contratos e `docs/learning/010-top-bar-and-help.md` |

## Project Structure

```text
internal/ui/theme_choice.go       # themeSwitcher com 3 ícones SVG originais (System/Light/Dark)
internal/ui/environment_bar.go    # [L] Lima Desktop à esquerda; tema | Refresh/Troubleshoot/Help à direita
internal/ui/activity_panel.go     # Resumo discreto do ambiente no canto direito do cabeçalho da Activity
internal/ui/help_dialog.go        # Diálogo Help com legenda de ícones, atalhos, aviso seguro e link oficial
internal/ui/details_view.go       # Valores do quadro de detalhes em negrito (12 pt)
internal/ui/window.go             # Liga onHelp e envia o resumo do ambiente ao rodapé da Activity
internal/ui/topbar_test.go        # Testes da barra superior, 3 ícones de tema, rodapé e diálogo Help
internal/ui/theme_choice_test.go  # Atualizado para os 3 botões de tema
internal/ui/inventory_ui_test.go  # Atualizado para acionar Refresh/Troubleshoot pelos controles da barra
internal/ui/lifecycle_ui_test.go  # Atualizado para acionar Troubleshoot pelo botão da barra
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
