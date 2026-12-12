# Implementation Plan: Instance Creation

**Branch**: `004-instance-creation` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Botão "New instance" acima da lista, com uma janela que escolhe modelo, nome, recursos,
compartilhamento e início. A criação é mais uma operação acompanhada na área de atividade. O aviso
"Outdated" passa a sempre ter mensagem.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
**Storage**: nenhum; a lista de modelos fica em memória
**Testing**: `go test -race`, testes de interface sem janela, integração no Lima 2.0.0 e 2.3.0
**Target Platform**: Linux AMD64
**Project Type**: Aplicação desktop
**Performance Goals**: lista de modelos em poucos segundos, sem bloquear a interface
**Constraints**: janela inicial de 1024 × 768 e mínima de 800 × 600
**Scale/Scope**: cerca de 70 modelos

## Constitution Check

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I | Entradas validadas; sem shell; menor privilégio | Conforme | R2: sem acesso a pastas por padrão; só modelos oficiais |
| II | Simplicidade; sem dependências | Conforme | R4, R6; sem biblioteca YAML |
| III | Go idiomático | Conforme | Sem estado global novo |
| IV | Lima como fonte da verdade | Conforme | R1, R3, R6: interfaces do `limactl`; sucesso confirmado |
| V | Estado observado distinto do solicitado; concorrência | Conforme | Operação do mesmo rastreador, uma por nome |
| VI | Testes e quality gates | Conforme | Testes antes da implementação; `make verify` |
| VII | Multiplataforma; identidade própria | Conforme | R4: limites desconhecidos não são impostos |
| VIII | Spec-Driven Development | Conforme | Spec e imagens aprovadas |
| IX | Idioma e documentação | Conforme | Títulos em inglês e conteúdo em pt-BR nos artefatos; a tarefa T019 de `tasks.md` atualizou `README.md`, `CHANGELOG.md` e `docs/learning/004-instance-creation.md` (evidência preenchida em 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |

Revisado após o desenho: sem violações.

## Project Structure

```text
internal/lima/create.go           # Comando de criação e comando equivalente
internal/lima/templates.go        # Modelos que o computador pode executar
internal/platform/resources_*.go  # Memória e espaço livre do computador
internal/inventory/creation.go    # Limites, valores iniciais e validação
internal/inventory/operations.go  # Criação como operação
internal/ui/create_dialog.go      # Janela "New instance"
internal/ui/window.go             # Botão, início após criar e aviso "Outdated"
internal/ui/activity_steps.go     # Etapas das operações na atividade
internal/ui/protection.go         # Proteção contra exclusão
internal/ui/details_view.go       # Área "Instance information"
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
