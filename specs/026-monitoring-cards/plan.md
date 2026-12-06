# Implementation Plan: Monitoring Cards Layout

**Branch**: `026-monitoring-cards` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Corrigir o checkbox de monitoramento e a sobreposição de textos e redesenhar a aba **Monitoring** e o diálogo **Resources** em cartões com barras de uso, somente em `internal/ui`:

- `syncedCheck` deixa de embutir `*widget.Check`; o widget nativo (`syncedCheck.Check`) entra diretamente na árvore da interface.
- Novos componentes em `internal/ui/monitoring_card.go`: `usageBar` (barra fina que segue o tema), `usageRow`, `metricTile`, `keyValueRow` e `cardHeader`, montados com espaçamento não negativo.
- `metricTrigger` ganha `sizeName` para servir de título de linha, preenchimento interno igual ao de `widget.Label` e o indicador `›` monocromático.
- A aba **Monitoring** mostra somente os campos da FR-003; os formatadores dos campos removidos saem do código.
- **Resources** passa a ter os cartões **Host overview** e **Instances summary**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão — sem dependências novas
- **Storage**: N/A
- **Testing**: testes de UI em `internal/ui` (checkbox nativo na árvore, toque marca o checkbox, ausência de interseção entre títulos clicáveis e valores, encaixe em `800 × 600` e `1024 × 768` claro/escuro); `make verify`
- **Target Platform**: Linux, macOS e Windows (somente UI)
- **Project Type**: Aplicação desktop
- **Constraints**: altura fixa do quadro de abas (`019` FR-008); nenhuma mudança em `internal/inventory`, `internal/lima` ou `internal/platform`

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem novas fontes de dados, comandos ou privilégios | Conforme | Conforme | Project Structure |
| II — Simplicity & Additive Evolution | Componentes pequenos reutilizados por aba e diálogo; remoção de campos e formatadores sem uso | Conforme | Conforme | Project Structure |
| III — Idiomatic Go | Widgets Fyne com `ExtendBaseWidget` e renderers que releem o tema em `Refresh` | Conforme | Conforme | `internal/ui/monitoring_card.go` |
| IV — Native Lima Integration | Sem alteração na integração com o Lima | Conforme | Conforme | — |
| V — Operational Robustness & Resilience | Estados `Not available`, `Not running`, `Stale` e `Failed` da `022` preservados | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VI — Quality & Testability | Testes de regressão do checkbox e de sobreposição; `make verify` com SonarQube `PASSED` | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | Tema claro/escuro; `800 × 600` e `1024 × 768`; títulos acionáveis por teclado | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `026` aprovada em 2026-12-04; registra a remoção de requisitos de exibição da `022`–`024` (FR-004) | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos em pt-BR; `README.md` e `CHANGELOG.md` atualizados | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/ui/
├── monitoring_card.go        # usageBar, usageRow, metricTile, keyValueRow, cardHeader, showStatus
├── chart_trigger.go          # metricTrigger: sizeName, padding interno e indicador ›
├── details_monitoring.go     # aba Monitoring em linhas de uso, grade 2×2 e Uptime; syncedCheck sem embedding
├── resources_dialog.go       # cartões Host overview e Instances summary
├── settings_dialog.go        # checkboxes nativos e descrição atualizada
├── chart_dialog.go           # espaçamento não negativo
└── *_test.go                 # regressões de checkbox, sobreposição e encaixe
README.md, CHANGELOG.md
```

## Complexity Tracking

Nenhuma violação da constituição.
