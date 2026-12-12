# Implementation Plan: Instance Editing

**Branch**: `006-instance-editing` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Botão **Edit** à esquerda de **CLI**, ambos com a mesma largura no quadro de detalhes, e diálogo com os
recursos e o compartilhamento atuais da instância desligada, envio apenas do que mudou em
`limactl edit` e acompanhamento na **Activity** como operação `Edit`.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
**Storage**: nenhum
**Testing**: `go test -race`, testes de interface sem janela, integração no Lima 2.0.0 e 2.3.0
**Target Platform**: Linux AMD64
**Project Type**: Aplicação desktop
**Performance Goals**: edição confirmada na listagem em até 10 s
**Constraints**: janela inicial de 1024 × 768 e mínima de 800 × 600
**Scale/Scope**: edição de uma instância desligada por vez

## Constitution Check

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I | Entradas validadas; sem shell; menor privilégio | Conforme | R1: `--` antes do nome, `Shareable`, somente pasta pessoal leitura |
| II | Simplicidade; sem dependências | Conforme | Reaproveita limites da 004; sem biblioteca YAML |
| III | Go idiomático | Conforme | Sem estado global novo |
| IV | Lima como fonte da verdade | Conforme | R1, R3: valores vêm da listagem e sucesso confirmado por ela |
| V | Estado observado distinto do solicitado; concorrência | Conforme | Operação no mesmo rastreador; revalidação antes de rodar |
| VI | Testes e quality gates | Conforme | Testes antes da implementação; `make verify` |
| VII | Multiplataforma; identidade própria | Conforme | Limites desconhecidos do host não são impostos |
| VIII | Spec-Driven Development | Conforme | Spec aprovada |
| IX | Idioma e documentação | Conforme | Títulos em inglês e conteúdo em pt-BR nos artefatos; a tarefa T010 de `tasks.md` atualizou `README.md`, `CHANGELOG.md` e `docs/learning/006-instance-editing.md` (evidência preenchida em 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |

Revisado após o desenho: sem violações.

## Project Structure

```text
internal/lima/edit.go            # Comando limactl edit e comando equivalente
internal/lima/actions.go         # Ação ActionEdit
internal/inventory/editing.go    # Valores atuais, limites, aviso de pastas e confirmação
internal/inventory/availability.go # Disponibilidade de ActionEdit (somente Stopped)
internal/inventory/operations.go # Revalidação e confirmação específicas por operação
internal/ui/edit_dialog.go       # Diálogo "Edit instance"
internal/ui/details_view.go      # Botão Edit ao lado de CLI
internal/ui/actions.go           # Motivo de indisponibilidade de Edit na Instance information
internal/ui/instance_notes.go    # Remoção da orientação antiga do terminal
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
