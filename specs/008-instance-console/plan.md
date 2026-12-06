# Implementation Plan: Instance Console

**Branch**: `008-instance-console` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Adicionar a ação **Console** para instâncias QEMU, abrindo o console serial (`serial.sock`) em um
terminal externo independente do Lima Desktop por meio de um conector embutido no próprio binário
`lima-desktop` (sem exigir `socat`), com revalidação antes do lançamento, acompanhamento na
**Activity** e comando `socat` equivalente copiável em **CLI**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3, `golang.org/x/mod v0.43.0`, promoção de
  `golang.org/x/sys v0.50.0` (já no `go.mod`) para `termios` em Linux sem `unsafe.Pointer`
- **Storage**: nenhum dado persistente
- **Testing**: `go test -race`, testes unitários com socket Unix em `t.TempDir()`, captura do Fyne
  em 800 × 600 e 1024 × 768, testes de integração no Lima 2.0.0 e 2.3.0, validação na janela real
- **Target Platform**: Linux AMD64; pacotes sem Fyne continuam compiláveis em `darwin` e `windows`
  (`make vet-portable`)
- **Project Type**: Aplicação desktop
- **Performance Goals**: checagem de socket por `lstat` local (< 1 ms); abertura do terminal fora
  da goroutine da interface
- **Constraints**: janela inicial 1024 × 768 e mínima 800 × 600; nenhuma captura de entrada/saída
  do console em logs
- **Scale/Scope**: uma conexão serial por vez por instância QEMU (limitação do QEMU)

## Constitution Check

*Gate avaliado antes da Phase 0 e reavaliado após a Phase 1.*

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem root, argumentos separados, sem shell, validação de entradas, sem log sensível, avaliação de dependência | Conforme | Conforme | R2/R3: `ValidateName`, `ValidateSerialSocket` (sem symlink, `ModeSocket`, mesmo UID), sem shell, sem log de I/O, `golang.org/x/sys` avaliado |
| II — Simplicity & Additive Evolution | Sem complexidade especulativa; reaproveitar padrão existente | Conforme | Conforme | Reaproveita `platform.OpenTerminal` (007), `inventory.Tracker` e `CLI` |
| III — Idiomatic Go | Go + Fyne, código legível, inglês no código, sem estado global mutável | Conforme | Conforme | `console_linux.go` + `console_other.go`, mesmo padrão de `resources_*.go` |
| IV — Native Lima Integration (NON-NEGOTIABLE) | Arquivos internos MUST NOT ser usados sem justificativa documentada; fechar app não afeta VM | Conforme (requer justificativa) | Conforme | R1 documenta a justificativa de `serial.sock`; `DetachProcess` preserva a sessão; sem alteração na VM |
| V — Operational Robustness & Resilience | Sem bloquear UI, goroutines com encerramento, decisões puras, revalidação | Conforme | Conforme | `Instance.SerialConsole` observado no `List`; `CheckAction` permanece pura; revalidação antes do lançamento; `defer` restaura TTY |
| VI — Quality & Testability | `make verify`, cobertura ≥ 80%, `-race`, Lima 2.0.0 e 2.3.0 | Conforme | Conforme | Testes unitários, UI, integração nas duas versões e `make verify` planejados |
| VII — UX & Portability | Clareza, protótipo aprovado, particularidades de SO isoladas em `platform` | Conforme | Conforme | `console_linux.go` / `console_other.go` isolam Linux; protótipo antes da implementação |
| VIII — Spec-Driven Development | Spec aprovada → plano → tarefas → análise → implementação | Conforme | Conforme | Fluxo completo seguido |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR, atualizar docs e nota de aprendizado | Conforme | Conforme | `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/008-instance-console.md` |

## Project Structure

### Documentation (this feature)

```text
specs/008-instance-console/
├── spec.md
├── checklists/requirements.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/
│   ├── console.md
│   └── ui.md
├── quickstart.md
├── tasks.md
└── validation.md
```

### Source Code (repository root)

```text
internal/lima/actions.go                  # ActionConsole
internal/lima/console.go                  # ConsoleRequest, comando socat copiável e args do conector
internal/lima/console_test.go             # Testes unitários de ConsoleRequest e comando socat
internal/lima/console_integration_test.go # Integração com serial.sock real no Lima 2.0.0 e 2.3.0
internal/lima/list.go                     # Preenche Instance.SerialConsole para instâncias QEMU
internal/platform/console.go              # Validação de serial.sock e ponte bidirecional com Ctrl+]
internal/platform/console_linux.go        # Modo raw TTY (termios via golang.org/x/sys/unix) e verificação de UID
internal/platform/console_other.go        # Stubs para outros SOs (vet-portable)
internal/platform/console_test.go         # Testes de validação, symlink, ponte Unix socket e Ctrl+]
internal/inventory/availability.go        # Regras puras de ActionConsole (QEMU, socket, Running ou Start ativo)
internal/inventory/operations.go          # Permite Console durante Start e encerra ao lançar o terminal
internal/inventory/operations_test.go     # Testes de disponibilidade e rastreamento de ActionConsole
internal/ui/app.go                        # Services.OpenConsole
internal/ui/actions.go                    # Botões somente ícone com cores semânticas, Console e comando socat em CLI
internal/ui/restart_button.go             # Fundo amarelo reativo ao tema e estado desabilitado para Restart
internal/ui/theme.go                      # Cores Restart e ForegroundOnRestart (com contraste testado)
internal/ui/details_view.go               # Barra inferior com Shell, Console e CLI de largura igual abaixo de Directory
internal/ui/window.go                     # Abertura do console via Tracker e revalidação
internal/ui/operation_feedback.go         # Textos de andamento e resultado de ActionConsole
internal/ui/console_test.go               # Testes de UI, disponibilidade, falha, CLI e tamanhos de janela
cmd/lima-desktop/main.go                  # Modo --serial-console (antes da GUI) e ligação OpenConsole
docs/architecture.md                      # Atualiza plataforma e tabela de dependências (golang.org/x/sys)
```

## Complexity Tracking

Nenhuma violação da constituição. O uso de `serial.sock` está coberto pela justificativa
documentada em `research.md` (R1) e a promoção de `golang.org/x/sys` (já presente no `go.mod`)
está justificada em `research.md` (R2).
