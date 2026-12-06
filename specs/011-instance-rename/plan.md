# Implementation Plan: Instance Rename

**Branch**: `011-instance-rename` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary

Adicionar o campo **Name** no topo do diálogo **Edit instance** (Opção A). Quando apenas recursos
ou compartilhamento mudam, a aplicação executa `limactl edit` como antes; quando o nome muda
(sozinho ou junto com recursos/compartilhamento), executa `limactl rename` em uma única operação
`ActionRename` (`Renaming…` / `Renamed`), exigindo instância desligada e desprotegida, revalidando
antes de rodar, confirmando ausência do nome antigo + presença do novo na listagem e movendo a
seleção para o novo nome.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768, integração no Lima 2.0.0
  e 2.3.0, `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne portáteis para `darwin` e `windows`)
- **Project Type**: Aplicação desktop

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Argumentos separados, `--` antes dos nomes, sem shell, sem perder proteção silenciosamente | Conforme | Conforme | R1: `ValidateName` em ambos os nomes; `Protected` bloqueia `ActionRename` |
| II — Simplicity & Additive Evolution | Reaproveitar `EditRequest`, `editDialog` e `Tracker`; sem dependências novas | Conforme | Conforme | Estende `EditRequest` com `NewName` e `editDialog` com campo `Name` |
| III — Idiomatic Go | Go idiomático, inglês no código, baixa complexidade cognitiva | Conforme | Conforme | Helpers pequenos em `internal/lima`, `internal/inventory` e `internal/ui` |
| IV — Native Lima Integration (NON-NEGOTIABLE) | CLI oficial `limactl rename`, confirmação pela listagem | Conforme | Conforme | R1/R2: validado em Lima 2.0.0 e 2.3.0 |
| V — Operational Robustness & Resilience | Revalidação de origem e destino antes de rodar; confirmação de ausência + presença | Conforme | Conforme | R2: verifica `!oldFound && newFound` e valores editados |
| VI — Quality & Testability | Testes antes da implementação, `-race`, integração 2.0.0/2.3.0, `make verify` | Conforme | Conforme | Testes unitários, UI e integração planejados |
| VII — UX & Portability | Protótipo aprovado; cabe em 800 × 600 e 1024 × 768 | Conforme | Conforme | Protótipo antes da implementação |
| VIII — Spec-Driven Development | Spec aprovada → plano → tarefas → análise → implementação | Conforme | Conforme | Fluxo completo seguido |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR, docs e nota de aprendizado | Conforme | Conforme | `README.md`, `CHANGELOG.md`, contratos e `docs/learning/011-instance-rename.md` |

## Project Structure

```text
internal/lima/actions.go                  # ActionRename
internal/lima/edit.go                     # EditRequest.NewName, Rename via Edit/EditCommand
internal/lima/edit_test.go                # Testes de rename puro, rename+edit, validações e quoting
internal/lima/edit_integration_test.go    # Integração de rename e rename+edit no Lima 2.0.0 e 2.3.0
internal/inventory/availability.go        # Regras de ActionRename (Stopped, não Protected)
internal/inventory/editing.go             # BuildEditRequest com NewName e ConfirmEdit/RecheckEdit
internal/inventory/operations.go          # Request.TargetName, Operation.TargetName, revalidação/confirmação de Rename
internal/inventory/editing_test.go        # Testes de disponibilidade, conflito e confirmação de Rename
internal/ui/edit_dialog.go                # Campo Name no diálogo Edit instance (desabilitado se Protected)
internal/ui/operation_feedback.go         # "Renaming…" / "Renamed"
internal/ui/window.go                     # Seleção automática do novo nome sem banner "no longer exists"
internal/ui/edit_test.go                  # Testes de UI do rename, protegido, conflito, seleção e 800×600
```

## Complexity Tracking

Nenhuma violação.
