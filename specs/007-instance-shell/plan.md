# Implementation Plan: Instance Shell

**Branch**: `007-instance-shell` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Abrir o shell da instância selecionada em um terminal externo, após o Lima confirmar que ela
continua em execução. Disponibilizar o mesmo comando em **CLI** e acompanhar apenas a
solicitação de abertura na **Activity**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne e Lima já usados pelo projeto; terminal do host, sem biblioteca nova
- **Storage**: nenhum dado persistente da sessão
- **Testing**: testes com `-race`, captura do Fyne, integração com Lima 2.0.0 e 2.3.0, janela real
- **Target Platform**: Linux AMD64; código comum permanece compilável em macOS e Windows
- **Constraints**: janela de 1024 × 768 e mínimo de 800 × 600; abertura sem bloquear o Fyne
- **Scale/Scope**: sessões independentes; nenhuma descoberta contínua de sessões

## Constitution Check

| Principle | Before Research | After Design |
|---|---|---|
| I — Segurança | Conforme: escopo sem privilégios e sem interpretar texto livre | Conforme: R1/R2, argumentos separados e sem gravação da sessão |
| II — Simplicidade | Conforme: usar o terminal existente | Conforme: sem dependência nova, sem configuração própria de terminal |
| III — Go | Conforme: reaproveitar pacotes internos | Conforme: limites claros entre composição, argumentos, lançamento e UI |
| IV — Lima | Conforme: usar a CLI oficial | Conforme: Lima determina o estado, usuário e interpretador |
| V — Robustez | Conforme: trabalho fora do loop de UI | Conforme: revalidação, falhas observáveis e sessão independente da janela |
| VI — Verificação | Conforme: duas versões e `make verify` | Conforme no desenho; execução e evidências pendentes |
| VII — UX e portabilidade | Conforme: usar padrões atuais e isolar o host | Conforme no desenho; protótipo e validação visual pendentes |
| VIII — Spec Kit | Conforme: escopo do terminal externo aceito | Conforme: contratos e tarefas antecedem a implementação |
| IX — Documentação | Conforme: documentação em pt-BR, títulos em inglês | Conforme: atualizar documentação e nota de aprendizado na entrega |

### Retroactive Record

> Registro retroativo (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)): a
> tabela acima, mantida como registrada, não tem as colunas Obligation e Evidence e deixou VI e
> VII pendentes. A tabela abaixo completa a classificação com a evidência registrada em
> [validation.md](validation.md) e [tasks.md](tasks.md) após a entrega.

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I | Entradas validadas; sem shell; menor privilégio | Conforme | R1, R2; `TestShellRequest` (argumentos separados) em validation.md |
| II | Simplicidade; sem dependências | Conforme | Terminal do host, sem biblioteca nova (Technical Context) |
| III | Go idiomático | Conforme | Limites entre composição, argumentos, lançamento e UI (tabela acima); `make verify` aprovado |
| IV | Lima como fonte da verdade | Conforme | `TestTrackerShell` (revalidação do estado) e `TestIntegrationShellDoesNotStart` em validation.md |
| V | Estado observado distinto do solicitado; concorrência | Conforme | `TestTrackerShell`; `TestIntegrationShellInteractive` mantém a VM ligada após `exit` |
| VI | Testes e quality gates | Conforme | validation.md, Quality Gates: `make verify` aprovado, integração em Lima 2.0.0 e 2.3.0, SonarQube aprovado |
| VII | Multiplataforma; identidade própria | Conforme | validation.md: capturas em 800 × 600 e 1024 × 768 e validação manual pelo responsável; `make verify` inclui `go vet` com `GOOS=darwin` e `GOOS=windows`; convidados Windows sem validação registrada |
| VIII | Spec-Driven Development | Conforme | Spec, contratos e tarefas antecedem a implementação |
| IX | Idioma e documentação | Conforme | Títulos em inglês e conteúdo em pt-BR; a tarefa T012 de `tasks.md` atualizou `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/007-instance-shell.md` |

## Project Structure

| Path | Responsibility |
|---|---|
| `internal/lima/shell.go` | Argumentos validados e comando equivalente |
| `internal/platform/terminal.go` | Selecionar o lançador do host e abrir processo independente |
| `internal/inventory/availability.go`, `internal/inventory/operations.go` | Revalidar estado e acompanhar o pedido de abertura |
| `cmd/lima-desktop/main.go`, `internal/ui/app.go` | Ligar o executável descoberto do Lima ao lançador do terminal |
| `internal/ui/actions.go`, `internal/ui/details_view.go`, `internal/ui/window.go`, `internal/ui/operation_feedback.go` | Botão, cópia, disponibilidade e resultado da abertura |

## Complexity Tracking

Nenhuma exceção à constituição proposta.
