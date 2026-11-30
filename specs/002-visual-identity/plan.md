# Implementation Plan: Visual Identity

**Branch**: `002-visual-identity` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Tema próprio com a paleta aprovada, correções de legibilidade, ícone original e integração opcional
do ícone com o ambiente gráfico. Nenhuma função muda.

## Technical Context

**Language/Version**: Go 1.27
**Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
**Storage**: uma preferência de tema, pelo mecanismo do toolkit (R9)
**Testing**: `go test`, testes de interface sem janela, validação manual por imagens
**Target Platform**: Linux AMD64
**Project Type**: Aplicação desktop
**Performance Goals**: N/A
**Constraints**: contrastes das WCAG 2.1 AA; janela mínima de 800 × 500
**Scale/Scope**: uma janela e seus diálogos

## Constitution Check

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I | Menor privilégio; operações explícitas | Conforme | R6: sem privilégios, só a pedido, sem sobrescrever arquivos alheios |
| II | Simplicidade; sem dependências | Conforme | R1, R3: tema padrão do toolkit, um contorno apenas onde necessário |
| III | Go idiomático | Conforme | `go:embed`; o script de integração é shell, como `scripts/fetch-lima.sh` |
| IV | Integração com o Lima | N/A | Nenhuma mudança na integração |
| V | Robustez | Conforme | Falhas do script encerram com mensagem |
| VI | Testes e quality gates | Conforme | R2; testes do script e das telas; `make verify` |
| VII | Identidade própria; portabilidade | Conforme | Paleta e ícone originais; integração isolada e opcional, só Linux |
| VIII | Spec-Driven Development | Conforme | Spec aprovada; tarefas rastreáveis |
| IX | Idioma e documentação | Conforme | Títulos em inglês, conteúdo em português |

## Project Structure

```text
internal/ui/
├── theme.go               # Tema próprio (cores)
├── brand.go               # Ícone incorporado
├── assets/icon.svg
├── instance_list.go       # Hierarquia da linha e contorno de foco
├── details_view.go        # Painel de detalhes
├── actions.go             # Ações em linha e diálogo dos comandos
├── theme_choice.go        # Seletor e preferência de tema
└── states.go              # Ícone nos estados vazio e de carregamento
cmd/lima-desktop/main.go   # Identificador da aplicação
scripts/desktop-integration.sh
Makefile                   # install-icon, uninstall-icon
```

As dependências permitidas entre pacotes não mudam (`docs/architecture.md`).

**Data model**: não há entidades; o único dado é a preferência de tema (contracts/ui.md).

## Complexity Tracking

Nenhuma violação.
