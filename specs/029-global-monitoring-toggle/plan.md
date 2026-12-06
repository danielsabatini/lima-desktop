# Implementation Plan: Global Monitoring Toggle

**Branch**: `029-global-monitoring-toggle` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Somente em `internal/ui`: remover os checkboxes das telas de monitoramento, mostrar no cartão a nota com **Open Settings** (que abre **Settings** na seção **Monitoring**), destacar os botões de monitoramento pela importância do Fyne conforme o estado e reorganizar **Settings → Monitoring**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 — sem dependências novas
- **Testing**: testes de UI em `internal/ui`; `make verify`
- **Constraints**: habilitação e coleta inalteradas no domínio

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem novas fontes, comandos ou privilégios | Conforme | Conforme | — |
| II — Simplicity & Additive Evolution | Remove controles duplicados; reusa `newKeyList`, `widget.Importance` | Conforme | Conforme | Project Structure |
| III — Idiomatic Go | Funções pequenas (`highlightHostMonitoring`, `highlightInstanceMonitoring`, `newDisabledNote`) | Conforme | Conforme | Project Structure |
| IV — Native Lima Integration | Sem alteração | Conforme | Conforme | — |
| V — Operational Robustness & Resilience | Estado restaurado das preferências ao iniciar | Conforme | Conforme | [spec.md](spec.md) |
| VI — Quality & Testability | Testes de nota, **Open Settings** e destaque; SonarQube `PASSED` | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | `800 × 600` e `1024 × 768` claro/escuro; teclado | Conforme | Conforme | [spec.md](spec.md) |
| VIII — Spec-Driven Development | Spec `029` aprovada em 2026-12-04 | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos em pt-BR; `README.md` e `CHANGELOG.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/ui/
├── monitoring_card.go             # newDisabledNote, openSettingsLabel
├── details_monitoring.go          # sem checkbox; nota no cartão
├── resources_dialog.go            # sem checkbox; nota no cartão
├── instance_monitoring_dialog.go  # Open Settings fecha a tela
├── settings_dialog.go             # showSettingsSection, openMonitoringSettings, layout
├── monitoring_loop.go             # highlightHostMonitoring, highlightInstanceMonitoring
├── actions.go, snapshot_status.go # botões de ícone sem fundo
├── window.go                      # destaque inicial pelas preferências
└── *_test.go
README.md, CHANGELOG.md
```

## Complexity Tracking

Nenhuma violação da constituição.
