# Implementation Plan: Instance Details Tabs

**Branch**: `019-instance-tabs` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Dividir o quadro de configuração do painel de detalhes nas abas **Overview** e **Storage**, com
barra de abas própria e navegável por teclado, e mover os discos adicionais de **Instance
information** para **Storage**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum; a aba selecionada não é persistida
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768 nos temas claro e escuro,
  `make verify`
- **Target Platform**: Linux AMD64
- **Project Type**: Aplicação desktop
- **Constraints**: somente exibição; altura do quadro fixa pela aba **Overview**

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem entradas nem processos novos; caminhos já redigidos | Conforme | Conforme | R4 |
| II — Simplicity | Duas abas com conteúdo real; a rede fica para a 018 | Conforme | Conforme | R1, R4 |
| III — Idiomatic Go | Barra de abas pequena e isolada | Conforme | Conforme | `details_tabs.go` |
| IV — Native Lima Integration | Somente a listagem oficial | Conforme | Conforme | R3 |
| V — Robustness | Desconhecido distinto de ausente | Conforme | Conforme | contracts/ui.md |
| VI — Quality | Testes antes do código, `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Teclado, traço além da cor, 800 × 600 | Conforme | Conforme | R1, R2 |
| VIII — SDD | Spec aprovada; correções registradas nela | Conforme | Conforme | spec.md |
| IX — Docs | README, CHANGELOG, nota de aprendizado | Conforme | Conforme | tasks.md |

## Project Structure

```text
internal/lima/list.go            # AdditionalDisk.NotMounted
internal/lima/list_test.go
internal/ui/details_tabs.go      # barra de abas, conteúdo e altura fixa
internal/ui/details_storage.go   # seções da aba Storage
internal/ui/details_tabs_test.go
internal/ui/details_view.go      # Overview com Display; Snapshots passa para Storage
internal/ui/instance_notes.go    # remove a frase de discos adicionais
README.md
CHANGELOG.md
docs/learning/019-instance-tabs.md
specs/017-disk-management/validation.md   # correção da limitação registrada (R3)
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
