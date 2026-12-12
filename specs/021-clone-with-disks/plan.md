# Implementation Plan: Clone with Additional Disks

**Branch**: `021-clone-with-disks` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Copiar os discos adicionais com `limactl disk import` antes de `limactl clone`, trocando na cópia as
referências pelos discos novos, com revalidação, etapas na **Activity** e mensagens de recuperação.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Testing**: `go test -race`, integração no Lima 2.3.0 (cópia) e 2.0.0 (bloqueio), `make verify`
- **Target Platform**: Linux AMD64

## Constitution Check

| Principle | Obligation | Result | Evidence |
|---|---|---|---|
| I — Security by Design | Valores validados antes de entrar nas expressões `yq`; argumentos separados | Conforme | R2 |
| II — Simplicity | Reaproveita `Client.Clone` e o rastreador | Conforme | — |
| IV — Native Lima Integration | Arquivo interno do disco lido pelo `limactl` | Conforme | Justificativa documentada em [research.md](research.md) (R1); classificação original substituída (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |
| V — Robustness | Revalidação, confirmação e falhas parciais explicadas | Conforme | R4 |
| VI — Quality | Testes antes, integração, `make verify` | Conforme | tasks.md |

### Retroactive Constitution Check

Registro retroativo, feito depois da entrega, que completa a tabela acima com os princípios III,
VII, VIII e IX e com as colunas Before Research e After Design
(nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)). A verificação original não
separou as duas fases; por isso, as duas colunas repetem a classificação, baseada nos artefatos
desta spec.

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Valores validados antes de entrar nas expressões `yq`; argumentos separados | Conforme | Conforme | [research.md](research.md) (R1, R2) |
| II — Simplicity | Reaproveita `Client.Clone` e o rastreador; sem dependências novas | Conforme | Conforme | Technical Context; Project Structure |
| III — Idiomatic Go | Código em inglês, funções por camada, lint sem apontamentos | Conforme | Conforme | [validation.md](validation.md) (Automated Checks: `golangci-lint` sem apontamentos) |
| IV — Native Lima Integration (NON-NEGOTIABLE) | `limactl disk import` e `limactl clone --set`; arquivo interno do disco com justificativa documentada | Conforme | Conforme | [research.md](research.md) (R1, R2) |
| V — Robustness | Revalidação, confirmação e falhas parciais explicadas, sem apagar nada | Conforme | Conforme | [research.md](research.md) (R4); [validation.md](validation.md) (testes de recuperação) |
| VI — Quality | Testes antes, integração no Lima 2.0.0 e 2.3.0, `make verify` | Conforme | Conforme | [tasks.md](tasks.md) (T001–T004, T006); [validation.md](validation.md) |
| VII — UX & Portability | Feedback na **Activity** por etapa; motivo de indisponibilidade antes do Lima 2.3.0; diálogo e **Activity** em 800 × 600 e 1024 × 768, temas claro e escuro; nenhum código de plataforma novo | Conforme | Conforme | [spec.md](spec.md) (FR-006, FR-009); [validation.md](validation.md) (testes de interface); Project Structure |
| VII — UX & Portability (protótipo HTML interativo) | Proposta visual em HTML antes da especificação final ou da implementação | N/A | N/A | A obrigação entrou na constituição v1.8.0, em 2026-12-05 (commit `933ebc1`), depois desta entrega (spec aprovada e validada em 2026-12-03) |
| VIII — SDD | Spec aprovada → plano → estudo → tarefas → validação | Conforme | Conforme | [spec.md](spec.md) (Approved 2026-12-03); [research.md](research.md); [tasks.md](tasks.md); [validation.md](validation.md) |
| IX — Docs | Títulos em inglês e conteúdo em pt-BR; `README.md`, `CHANGELOG.md` e nota de aprendizado | Conforme | Conforme | [tasks.md](tasks.md) (T005); `docs/learning/021-clone-with-disks.md` |

## Project Structure

```text
internal/lima/clone.go, clone_disks.go     # cópias, expressões e comando equivalente
internal/inventory/cloning.go              # nomes, revalidação e confirmação
internal/inventory/availability.go         # Clone liberado no Lima 2.3.0
internal/ui/clone_dialog.go                # discos no diálogo e espaço
```

## Complexity Tracking

Nenhuma violação da constituição. O Princípio IV admite arquivo interno do Lima com justificativa
documentada, registrada em [research.md](research.md) (R1); a linha abaixo fica apenas como
registro informativo da justificativa
(nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| Caminho interno `_disks/<disco>/datadisk` (Princípio IV) | O Lima não copia discos, e a cópia é o pedido do responsável | Copiar sem o Lima reimplementaria o Lima; bloquear o clone deixaria a cópia diferente da original |
