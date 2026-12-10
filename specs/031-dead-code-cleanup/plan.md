# Implementation Plan: Dead Code Cleanup

**Branch**: `031-dead-code-cleanup` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

> **Registro retroativo**: este plano foi escrito em 2026-12-10 pela
> [035-docs-consistency](../035-docs-consistency/spec.md), porque a entrega foi implementada sem
> `plan.md`. O Constitution Check abaixo foi classificado a partir da evidência já registrada em
> [spec.md](spec.md), [tasks.md](tasks.md) e [validation.md](validation.md); ele não substitui a
> aprovação prévia que a constituição exige e não constitui precedente.

## Summary

Remover do código de produção as funções, tipos, constantes e variáveis sem uso a partir de `cmd/lima-desktop`, apontados pelo `deadcode` depois da [030-monitoring-cleanup](../030-monitoring-cleanup/spec.md). Os testes passam a usar as mesmas funções que a produção, e os auxiliares usados só por testes vão para arquivos `_test.go`. `DisplaySession.String` é mantido como controle de segurança.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 — sem dependências novas
- **Testing**: testes existentes ajustados para usar `CheckAction`, `Tracker.latest` e `ExposedBeyondLoopback`; `deadcode ./cmd/lima-desktop`; `make verify`
- **Constraints**: nenhuma mudança visível

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | `DisplaySession.String` mantido para que a senha do VNC não apareça se a sessão for registrada | Conforme | Conforme | [spec.md](spec.md) Clarifications |
| II — Simplicity & Additive Evolution | Remoção de código sem uso | Conforme | Conforme | [tasks.md](tasks.md) T001–T002 |
| III — Idiomatic Go | Auxiliares de teste em `_test.go` | Conforme | Conforme | [tasks.md](tasks.md) T002 |
| IV — Native Lima Integration | Sem alteração na integração | N/A | N/A | — |
| V — Operational Robustness & Resilience | Regras testadas pelas mesmas funções da produção | Conforme | Conforme | [spec.md](spec.md) FR-002 |
| VI — Quality & Testability | `make verify` com SonarQube `PASSED` | Conforme | Conforme | [validation.md](validation.md) |
| VII — UX & Portability | Interface inalterada; `darwin` e `windows` compilam | Conforme | Conforme | [validation.md](validation.md) |
| VIII — Spec-Driven Development | Spec aprovada em 2026-12-04; plano ausente antes da implementação, corrigido retroativamente | Não conforme (corrigido retroativamente) | Não conforme (corrigido retroativamente) | Este aviso |
| IX — Language & Documentation | Sem mudança visível; documentação do produto inalterada | Conforme | Conforme | — |

## Project Structure

```text
internal/inventory/          # sem Check, Tracker.DiskOperation, Store.Presence/Presence e ForwardedPort.Loopback
internal/ui/
├── edit_dialog.go           # sem editLabel
└── test_accessors_test.go   # auxiliares usados somente pelos testes
```

## Complexity Tracking

Nenhuma exceção arquitetural. A falta do plano antes da implementação está registrada no Constitution Check (Princípio VIII).
