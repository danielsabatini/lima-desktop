# Implementation Plan: Disk Attachment Safety

**Branch**: `020-disk-attachment-safety` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Regras puras em `inventory` para anexar discos (um disco por instância e limite de nome antes do
Lima 2.3.0) e para o **Clone**, usadas pela interface e pela revalidação do rastreador.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum
- **Testing**: `go test -race`, testes de UI, integração existente, `make verify`
- **Target Platform**: Linux AMD64
- **Project Type**: Aplicação desktop

## Constitution Check

| Principle | Obligation | Result | Evidence |
|---|---|---|---|
| I — Security by Design | Falhar de forma segura com dados desconhecidos | Conforme | R1, R2 |
| II — Simplicity | Reaproveitar disponibilidade e revalidação | Conforme | R2, R3 |
| IV — Native Lima Integration | Nenhum comando novo; versão detectada | Conforme | R1 |
| V — Robustness | Revalidação antes de executar | Conforme | R3 |
| VI — Quality | Testes antes do código, `make verify` | Conforme | tasks.md |
| IX — Docs | README, CHANGELOG, nota de aprendizado | Conforme | tasks.md |

### Retroactive Constitution Check

Registro retroativo, feito depois da entrega, que completa a tabela acima com os princípios III,
VII e VIII e com as colunas Before Research e After Design
(nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)). A verificação original não
separou as duas fases; por isso, as duas colunas repetem a classificação, baseada nos artefatos
desta spec.

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Falhar de forma segura com dados desconhecidos (versão ou configuração de discos não informada) | Conforme | Conforme | [research.md](research.md) (R1, R2); [spec.md](spec.md) (FR-001, FR-004, FR-007) |
| II — Simplicity | Reaproveitar disponibilidade e revalidação; sem dependências novas | Conforme | Conforme | [research.md](research.md) (R2, R3) |
| III — Idiomatic Go | Regras puras em `inventory`, código em inglês, lint sem avisos | Conforme | Conforme | [validation.md](validation.md) (`golangci-lint`, 0 avisos) |
| IV — Native Lima Integration (NON-NEGOTIABLE) | Nenhum comando novo; versão do Lima detectada | Conforme | Conforme | [research.md](research.md) (R1) |
| V — Robustness | Revalidação em nova listagem antes de executar | Conforme | Conforme | [research.md](research.md) (R3); [tasks.md](tasks.md) (T002) |
| VI — Quality | Testes antes do código, integração no Lima 2.0.0 e 2.3.0, `make verify` | Conforme | Conforme | [tasks.md](tasks.md) (T001–T004, T006); [validation.md](validation.md) |
| VII — UX & Portability | Motivo abaixo do campo e **Create** desabilitado; motivo nomeando a instância; avisos em **Instance information**; **Clone** indisponível com motivo; nenhum código de plataforma novo | Conforme | Conforme | [spec.md](spec.md) (FR-001–FR-005, FR-007); [tasks.md](tasks.md) (T004); [validation.md](validation.md) (`internal/ui` aprovado). O encaixe em 800 × 600 e 1024 × 768 não tem evidência registrada nesta entrega |
| VII — UX & Portability (protótipo HTML interativo) | Proposta visual em HTML antes da especificação final ou da implementação | N/A | N/A | A obrigação entrou na constituição v1.8.0, em 2026-12-05 (commit `933ebc1`), depois desta entrega (spec aprovada e validada em 2026-12-03) |
| VIII — SDD | Spec aprovada → plano → estudo → tarefas → validação | Conforme | Conforme | [spec.md](spec.md) (Approved 2026-12-03); [research.md](research.md); [tasks.md](tasks.md); [validation.md](validation.md) |
| IX — Docs | Títulos em inglês e conteúdo em pt-BR; `README.md`, `CHANGELOG.md` e nota de aprendizado | Conforme | Conforme | [tasks.md](tasks.md) (T005); `docs/learning/020-disk-attachment-safety.md` |

## Project Structure

```text
internal/inventory/disks.go         # limite de nome e regra de anexo
internal/inventory/availability.go  # Clone com discos adicionais
internal/inventory/disk_operations.go, operations.go  # revalidação do anexo
internal/ui/edit_dialog.go          # discos indisponíveis e compartilhados
internal/ui/disk_forms.go           # limite de nome em New disk
internal/ui/instance_notes.go, details_view.go, window.go  # avisos
```

## Complexity Tracking

Nenhuma violação.
