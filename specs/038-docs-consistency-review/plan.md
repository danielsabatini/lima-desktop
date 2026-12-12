# Implementation Plan: Documentation and Specification Consistency Review

**Branch**: `038-docs-consistency-review` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

## Summary

Corrigir em `specs/` e na documentação do produto as divergências encontradas na avaliação de
2026-12-11, sem alterar código nem comportamento. Registros históricos recebem notas datadas de
encerramento ou de supersessão que apontam para esta spec; nenhuma nota declara resultado sem
evidência.

## Technical Context

- **Language/Version**: não se aplica (somente Markdown e Mermaid)
- **Primary Dependencies**: nenhuma
- **Testing**: verificação de links relativos, das classificações dos Constitution Checks, das
  evidências em `.workspace/`, dos caminhos citados em `docs/learning/` e do tipo dos arquivos
  alterados
- **Constraints**: nenhuma mudança em `cmd/`, `internal/`, `scripts/`, `Makefile` ou
  `.github/`; o `CHANGELOG.md` só tem registros existentes corrigidos, sem entrada nova

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem código, segredos ou dados sensíveis | N/A | N/A | Somente Markdown e Mermaid |
| II — Simplicity & Additive Evolution | Notas acrescentadas; registros históricos preservados; nenhum ID renumerado | Conforme | Conforme | Clarifications |
| III — Idiomatic Go | Sem código | N/A | N/A | FR-013 |
| IV — Native Lima Integration | Sem código; classificação dos usos justificados de arquivos internos corrigida | Conforme | Conforme | FR-003 |
| V — Operational Robustness & Resilience | Sem código | N/A | N/A | — |
| VI — Quality & Testability | Quality gates inalterados; remoção do CI registrada | Conforme | Conforme | FR-006 |
| VII — UX & Portability | Documentação do macOS coerente com o código e com o `.dmg` publicado | Conforme | Conforme | FR-011 |
| VIII — Spec-Driven Development | Rastreabilidade da `037` restaurada; spec `038` aprovada pelo pedido do responsável em 2026-12-11 | Conforme | Conforme | FR-001, FR-002, FR-012 |
| IX — Language & Documentation | Títulos em inglês; conteúdo em pt-BR; documentação reflete o implementado | Conforme | Conforme | FR-010, FR-011 |

## Project Structure

```text
CHANGELOG.md                         # data da 0.1.0, links de comparação, nome do atalho
SECURITY.md                          # texto coerente com a tabela de versões
docs/user-guide.md                   # log no macOS; observação no Lima 2.3.1
docs/release.md                      # AMD64 no macOS, verificação do .dmg, nome do atalho
docs/diagrams/release-pipeline.mmd   # gate antes da main; rótulo em inglês
docs/learning/                       # 004, 008, 016, 023, 024
specs/001-* a specs/012-*            # CI removido, T068, Constitution Checks, SCs
specs/013-* a specs/024-*            # Princípio IV, Checks retroativos, encerramentos, supersessões
specs/025-* a specs/037-*            # rastreabilidade da 037, encerramentos, supersessões
specs/038-docs-consistency-review/   # esta spec
```

## Complexity Tracking

Nenhuma violação da constituição.
