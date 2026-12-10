# Implementation Plan: Documentation and Specification Consistency

**Branch**: `035-docs-consistency` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

## Summary

Corrigir em `specs/` e no `README.md` as divergências encontradas na avaliação da documentação, sem alterar código nem comportamento. Registros retroativos são identificados como tal e citam somente evidência verificável.

## Technical Context

- **Language/Version**: não se aplica (somente Markdown)
- **Primary Dependencies**: nenhuma
- **Testing**: verificação de links relativos, de títulos e da presença dos artefatos
- **Constraints**: nenhuma mudança em `cmd/`, `internal/`, `scripts/` ou no `CHANGELOG.md`; alterações somente em `specs/`, `README.md` e `docs/learning/`

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem código, segredos ou dados sensíveis | N/A | N/A | Somente Markdown |
| II — Simplicity & Additive Evolution | Correções pontuais; nenhum artefato novo além do exigido | Conforme | Conforme | Project Structure |
| III — Idiomatic Go | Sem código | N/A | N/A | — |
| IV — Native Lima Integration | Sem código | N/A | N/A | — |
| V — Operational Robustness & Resilience | Sem código | N/A | N/A | — |
| VI — Quality & Testability | Sem código; quality gates inalterados | N/A | N/A | — |
| VII — UX & Portability | Requisito do Lima no `README.md` coerente com o `docs/user-guide.md` | Conforme | Conforme | [spec.md](spec.md) FR-005 |
| VIII — Spec-Driven Development | Corrige a falta de Constitution Check da `031`; spec `035` aprovada pelo pedido do responsável em 2026-12-10 | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | Títulos em inglês; conteúdo em pt-BR; documentação reflete o implementado | Conforme | Conforme | FR-005, FR-007 |

## Project Structure

```text
README.md                                         # requisito do Lima para criar instâncias
docs/learning/029-global-monitoring-toggle.md     # novo
specs/001-instance-manager/spec.md                # status
specs/001-instance-manager/research.md            # título
specs/012-instance-clone/spec.md                  # título
specs/013-instance-snapshot/spec.md               # título
specs/013-instance-snapshot/validation.md         # título
specs/016-settings-window/validation.md           # situação da T009
specs/026-monitoring-cards/validation.md          # novo, retroativo
specs/029-global-monitoring-toggle/checklists/    # novo, retroativo
specs/030-monitoring-cleanup/checklists/          # novo, retroativo
specs/031-dead-code-cleanup/plan.md               # novo, retroativo
specs/031-dead-code-cleanup/checklists/           # novo, retroativo
specs/035-docs-consistency/                       # esta spec
```

## Complexity Tracking

Nenhuma violação da constituição.
