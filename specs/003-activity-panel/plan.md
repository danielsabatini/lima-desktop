# Implementation Plan: Activity Panel

**Branch**: `003-activity-panel` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Área recolhível no rodapé com as operações em andamento e as recentes, no lugar da faixa do painel
de detalhes.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
**Storage**: duas preferências de interface; histórico somente em memória
**Testing**: `go test -race`, testes de interface sem janela
**Target Platform**: Linux AMD64
**Project Type**: Aplicação desktop
**Performance Goals**: N/A
**Constraints**: janela inicial de 1024 × 768 e mínima de 800 × 600
**Scale/Scope**: até 50 itens

## Constitution Check

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I | Entradas validadas; sem dados sensíveis | Conforme | Textos já redigidos; preferências validadas (R5) |
| II | Simplicidade; sem dependências | Conforme | R1, R2; sem persistência de histórico |
| III | Go idiomático | Conforme | Sem estado global novo |
| IV | Lima como fonte da verdade | Conforme | R4: o estado é exibido como informado |
| V | Estado observado distinto do solicitado; concorrência | Conforme | Itens mostram os dois; histórico protegido por mutex |
| VI | Testes e quality gates | Conforme | Testes por tarefa; `make verify` |
| VII | Identidade própria; acessibilidade | Conforme | Justificada pela spec; divisória por teclado |
| VIII | Spec-Driven Development | Conforme | Spec aprovada |
| IX | Idioma e documentação | Conforme | Títulos em inglês e conteúdo em pt-BR nos artefatos; a tarefa T011 de `tasks.md` atualizou `README.md`, `CHANGELOG.md` e `docs/learning/003-activity-panel.md` (evidência preenchida em 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |

## Project Structure

```text
internal/inventory/history.go     # Histórico das operações
internal/ui/activity_panel.go     # Área, resumo e itens
internal/ui/resize_handle.go      # Divisória e altura
internal/ui/operation_details.go  # Janela de detalhes de uma operação
internal/ui/operation_feedback.go # Textos das operações; a faixa antiga sai
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
