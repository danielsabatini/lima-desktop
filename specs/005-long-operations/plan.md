# Implementation Plan: Long Operations

**Branch**: `005-long-operations` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Um `limactl watch` contínuo informa a fase de cada instância; a aplicação reconhece inícios e
desligamentos que não pediu, mostra as etapas do desligamento e permite desligar durante um início.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
**Storage**: nenhum
**Testing**: `go test -race`, testes de interface sem janela, integração no Lima 2.0.0 e 2.3.0
**Target Platform**: Linux AMD64
**Project Type**: Aplicação desktop
**Performance Goals**: reconhecer em até 5 s (SC-001)
**Constraints**: um único processo `limactl watch` por janela, encerrado ao fechar
**Scale/Scope**: as instâncias de um `LIMA_HOME`

## Constitution Check

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I | Entradas validadas; sem dados sensíveis | Conforme | R2: campos mínimos, redação, linhas limitadas |
| II | Simplicidade; sem dependências | Conforme | Um processo, sem biblioteca nova |
| III | Go idiomático | Conforme | Sem estado global novo |
| IV | Lima como fonte da verdade | Conforme | R2, R5: nada é deduzido sem o Lima |
| V | Estado observado distinto do solicitado; concorrência | Conforme | Fases protegidas por mutex; operações por número |
| VI | Testes e quality gates | Conforme | Testes antes da implementação; `make verify` |
| VII | Multiplataforma; identidade própria | Conforme | Sem código de plataforma |
| VIII | Spec-Driven Development | Conforme | Spec aprovada |
| IX | Idioma e documentação | Conforme | Títulos em inglês e conteúdo em pt-BR nos artefatos; a tarefa T014 de `tasks.md` atualizou `README.md`, `CHANGELOG.md` e `docs/learning/005-long-operations.md` (evidência preenchida em 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |

Revisado após o desenho: sem violações.

## Project Structure

```text
internal/lima/runner.go          # Saída lida linha a linha em comandos longos
internal/lima/watch.go           # limactl watch: eventos e reinício
internal/lima/progress.go        # Etapas do desligamento
internal/inventory/phases.go     # Fase de cada instância
internal/inventory/recognize.go  # Operações reconhecidas
internal/inventory/operations.go # Operações por número; Stop durante Start; Interrupted e Forced
internal/ui/window.go            # Observação ligada ao ambiente
internal/ui/activity_panel.go    # Marca das operações reconhecidas
internal/ui/dialogs.go           # Confirmação do Stop durante um início
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
