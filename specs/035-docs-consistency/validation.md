# Validation: Documentation and Specification Consistency

**Date**: 2026-12-10 | **Branch**: `035-docs-consistency`

## Automated

| Check | Result |
|---|---|
| Artefatos por spec com `tasks.md`: `plan.md` com Constitution Check e `validation.md` | Aprovado; nenhuma falta |
| `spec.md` com `Status: Draft` | Nenhuma |
| Títulos de `specs/` com caracteres acentuados (exceto comentários em blocos de código) | Nenhum |
| Links relativos dos `.md` versionados e novos | `0` quebrados |
| Arquivos alterados fora de `specs/`, `README.md` e `docs/learning/` | Nenhum |
| Símbolos citados em `docs/learning/029-global-monitoring-toggle.md` | Presentes nos arquivos indicados |

`make verify` não foi executado: a entrega altera somente Markdown, que não é entrada de `gofmt`,
`go vet`, `golangci-lint`, `go test` nem `govulncheck`; `specs/**` está em `sonar.exclusions`, e o
SonarQube não tem regras para o `README.md`.

## Success Criteria

| Criterion | Evidence |
|---|---|
| SC-001 | `plan.md` retroativo na `031`; `validation.md` retroativo na `026`; `validation.md` desta spec |
| SC-002 | `specs/001-instance-manager/spec.md` com `Status: Approved` (registro retroativo) |
| SC-003 | Títulos traduzidos em `specs/001`, `specs/012` e `specs/013`; nenhuma âncora apontava para eles |
| SC-004 | Verificação de links acima |

## Limits

- Os registros retroativos da `026` e da `031` não substituem a validação e o planejamento prévios
  que a constituição exige; eles tornam a lacuna explícita.
- A `T009` da `016-settings-window` permanece aberta por decisão registrada nas Clarifications.
- A nota da `029` foi escrita em 2026-12-10 a partir do código vigente, que já inclui as mudanças
  das entregas posteriores; ela não descreve o código da época da entrega.
