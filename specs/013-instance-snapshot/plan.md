# Implementation Plan: Instance Snapshots

**Branch**: `013-instance-snapshot` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary

Adicionar a ação **Snapshots** na barra de detalhes, que abre um diálogo com os snapshots de uma
instância desligada (`limactl snapshot list --quiet`) e permite criar, aplicar e excluir, com
confirmação para as duas últimas, revalidação antes de executar, acompanhamento na **Activity** e
confirmação por nova listagem.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768, integração no Lima 2.0.0 e
  2.3.0, validação com convidado real, `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne portáteis para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Constraints**: somente instâncias `Stopped`; recurso experimental no Lima

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Argumentos separados; nome nunca lido como opção; destrutivo confirmado e bloqueado se protegida | Conforme | Conforme | R1, R2, R7 |
| II — Simplicity & Additive Evolution | Somente instância desligada; reaproveitar `Tracker` e padrões de diálogo | Conforme | Conforme | R4, R6 |
| III — Idiomatic Go | Go idiomático, baixa complexidade cognitiva | Conforme | Conforme | Arquivos próprios por camada |
| IV — Native Lima Integration | Somente a CLI oficial; nenhum arquivo interno | Conforme | Conforme | R1, R3 |
| V — Operational Robustness & Resilience | Revalidar antes, confirmar depois, nunca sucesso sem evidência (exceto `apply`, documentado) | Conforme | Conforme | R6 |
| VI — Quality & Testability | Testes antes, `-race`, integração 2.0.0/2.3.0, `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Protótipo aprovado; 800 × 600 e 1024 × 768 | Conforme | Conforme | Protótipo |
| VIII — Spec-Driven Development | Fluxo completo | Conforme | Conforme | — |
| IX — Language & Documentation | Textos em inglês, documentos em pt-BR, nota de aprendizado | Conforme | Conforme | `docs/learning/013-instance-snapshot.md` |

## Project Structure

```text
internal/lima/actions.go                    # ActionSnapshots e as três ações
internal/lima/snapshot.go                   # nomes, comando, listagem e execução
internal/lima/snapshot_test.go
internal/lima/snapshot_integration_test.go
internal/inventory/availability.go          # regras das ações de snapshot
internal/inventory/snapshots.go             # nomes na criação, revalidação, confirmação
internal/inventory/snapshots_test.go
internal/inventory/operations.go            # Request.Snapshot e Snapshots, demora, mensagens
internal/ui/app.go                          # Services.NewSnapshots
internal/ui/actions.go                      # botão Snapshots
internal/ui/snapshot_dialog.go              # diálogo e confirmações
internal/ui/snapshot_test.go
internal/ui/operation_feedback.go           # textos da Activity
internal/ui/window.go                       # fechamento do diálogo e log
internal/ui/help_dialog.go
cmd/lima-desktop/main.go
```

## Complexity Tracking

Nenhuma violação.
