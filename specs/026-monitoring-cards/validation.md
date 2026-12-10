# Validation: Monitoring Cards

**Date**: 2026-12-04 | **Branch**: `026-monitoring-cards`

> **Registro retroativo**: este arquivo foi criado em 2026-12-10 pela
> [035-docs-consistency](../035-docs-consistency/spec.md), porque a entrega foi integrada na `dev`
> sem `validation.md`. Os resultados de `make verify` e da validação visual desta entrega não foram
> registrados e não são reproduzidos aqui; esta página cita somente a evidência verificável.

## Available Evidence

| Item | Evidence |
|---|---|
| Tarefas | `T001`–`T011` marcadas como concluídas em [tasks.md](tasks.md), inclusive `T011` (`make verify` e validação visual em `800 × 600` e `1024 × 768`, temas claro e escuro) |
| Implementação | Commit `9d0d641` (`feat(ui): show monitoring as usage cards and fix checkbox toggling`), com testes em `internal/ui/monitoring_ui_test.go`, `internal/ui/monitoring_activity_ui_test.go` e `internal/ui/monitoring_host_ui_test.go` |
| Integração | Commit `871b1f0` (`chore(repo): merge branch 026-monitoring-cards into dev`), em 2026-12-04 |
| Quality gate seguinte | A [027-host-io-activity](../027-host-io-activity/validation.md), integrada sobre este código, registra `golangci-lint` com `0 issues`, testes aprovados e SonarQube `QUALITY GATE STATUS: PASSED` |

## Not Recorded

- Resultado e data do `make verify` desta entrega, inclusive cobertura e quality gate do SonarQube.
- Evidência da validação visual (capturas ou aprovação registrada do responsável).
