# Validation: Documentation and Specification Consistency Review

**Date**: 2026-12-11 | **Branch**: `038-docs-consistency-review`

## Automated

| Check | Result |
|---|---|
| Arquivos alterados ou novos que não são `.md` nem `.mmd` | Nenhum (66 arquivos alterados e `specs/038-docs-consistency-review/` novo) |
| `plan.md` com as classificações "Exceção", "Desvio aprovado" ou "Conforme com justificativa" | Nenhum |
| `plan.md` ou `validation.md` com caminho em `.workspace/` como evidência | Nenhum (a única ocorrência é a descrição desta verificação no [plan.md](plan.md)) |
| Caminhos `internal/...` e `cmd/...` citados em `docs/learning/` | Todos existem (as únicas ausências são `cmd/go` e `cmd/link`, que fazem parte de URLs de `pkg.go.dev`) |
| Links relativos dos `.md` versionados e novos | `0` quebrados |
| Títulos acrescentados com caracteres acentuados | Nenhum |
| Diagrama embutido em `docs/release.md` e `docs/diagrams/release-pipeline.mmd` | Idênticos |

`make verify` não foi executado: a entrega altera somente Markdown e Mermaid, que não são entrada de
`gofmt`, `go vet`, `golangci-lint`, `go test` nem `govulncheck`; `specs/**` está em
`sonar.exclusions`, e o SonarQube não tem regras para os demais arquivos alterados.

## Success Criteria

| Criterion | Evidence |
|---|---|
| SC-001 | Verificação de classificações acima |
| SC-002 | Verificação de `.workspace/` acima |
| SC-003 | Verificação de caminhos em `docs/learning/` acima |
| SC-004 | Verificação de links acima |
| SC-005 | Verificação dos tipos de arquivo acima; FR-013 atendido |

## Limits

- As notas de encerramento não substituem as validações que não foram registradas; elas tornam as
  pendências explícitas. Continuam pendentes, entre outras: o SC-001 da `037` (`T007`), o SC-006 da
  `036`, a conferência manual da `025` e o roteiro completo da `032`.
- Atualização de 2026-12-11: a `T007` da `037` foi concluída depois, por declaração do responsável;
  o SC-001 passou a Atendido em [037 validation.md](../037-macos-dmg-release/validation.md).
- A `016` mantém a exceção ao Princípio II aprovada em 2026-12-01; somente o rótulo, fora das
  categorias da constituição, foi substituído por "Não conforme".
- A criação de CI por push ou pull request fica fora do escopo e não foi iniciada.
- As regras usadas nesta revisão foram incorporadas à constituição pelo amendment `1.9.0`
  (2026-12-11), em alteração separada que modifica somente `.specify/memory/constitution.md`;
  os artefatos desta spec já estão conformes a ele.
