# Implementation Plan: Forwarded Ports

**Branch**: `025-forwarded-ports` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Estender o parser de `limactl watch --json --history` (`internal/lima/watch.go`) para decodificar e
sanitizar `status.portForward`; manter o estado concorrente das portas encaminhadas por instância em
`internal/inventory/ports.go` (com idempotência, deduplicação IPv4/IPv6 e limpeza em `exiting`/reset);
exibir a seção **Forwarded ports** na aba **Network** (`internal/ui/details_network.go`) com
atualização ao vivo e fallback explícito no Lima 2.0.0; e alertar em **Instance information** quando
uma porta estiver exposta fora de loopback.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão (`net`, `net/netip`) — sem dependências novas
- **Storage**: nenhum; `limactl watch` permanece como única fonte da verdade (SSOT)
- **Testing**: `go test -race` (pacotes sem UI e testes concorrentes de UI), testes de contrato com
  saídas reais anonimizadas de `limactl watch --json --history` do Lima 2.3.0, testes de UI em
  `800 × 600` e `1024 × 768` (claro e escuro), `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne validados com `go vet` para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Constraints**: nenhum subprocesso adicional do `limactl`; nenhuma leitura de `ha.stdout.log`;
  sanitização e redação de todo texto vindo de `portForward`; altura fixa do quadro de abas preservada

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Dados de `portForward` tratados como não confiáveis: protocolo fechado, sanitização sem ANSI/controle, redação de caminhos (`~`); aviso explícito quando exposto fora de loopback | Conforme | Conforme | R4; contracts/limactl.md |
| II — Simplicity & Additive Evolution | Sem novas dependências; sem novos pacotes; reutiliza o `watch` existente e a aba **Network**; somente leitura (edição de `portForwards` fora de escopo) | Conforme | Conforme | R1, R5 |
| III — Idiomatic Go | Go idiomático, nomes em inglês, mutex pequeno e explícito em `PortForwards`, projeção pura e determinística | Conforme | Conforme | Project Structure |
| IV — Native Lima Integration | Somente `limactl watch --json --history` (CLI oficial); sem ler `ha.stdout.log`; detecta versão mínima 2.1.0 | Conforme | Conforme | R1 |
| V — Operational Robustness & Resilience | Distinção entre `Shown from Lima 2.1.0`, `Not running`, `None` e portas ativas/falhas; limpeza em `exiting` e `stopWatch`; atualização na goroutine da UI (`fyne.Do`) | Conforme | Conforme | R2, R3, R5 |
| VI — Quality & Testability | Testes antes do código; cobertura >= 80% no código novo; `-race` em `lima` e `inventory`; fixtures reais anonimizadas; `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Altura fixa das abas, rolagem interna para listas longas, `800 × 600` e `1024 × 768` claro/escuro, sem código OS-específico | Conforme | Conforme | contracts/ui.md |
| VIII — Spec-Driven Development | Spec em `Draft` aguardando aprovação antes de iniciar implementação; artefatos separados (`spec`, `research`, `data-model`, `plan`, `contracts`, `tasks`) | Conforme | Conforme | spec.md |
| IX — Language & Documentation | UI em inglês; docs e Spec Kit em pt-BR com títulos em inglês; atualização de `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/025-forwarded-ports.md` | Conforme | Conforme | tasks.md |

## Project Structure

```text
internal/lima/watch.go                        # PortForwardType, PortForwardEvent, Event.PortForward e parsePortForward
internal/lima/watch_test.go                   # testes de contrato (saídas reais 2.3.0), sanitização ANSI e redação
internal/lima/testdata/v2.3.0/watch-ports.jsonl # eventos reais anonimizados de limactl watch --json --history
internal/inventory/ports.go                   # ForwardedPort, PortForwards (Apply, List, Reset, ExposedBeyondLoopback, Loopback)
internal/inventory/ports_test.go              # testes concorrentes (-race), idempotência, dual-stack IPv4+IPv6, exiting e ordenação
internal/ui/details_network.go                # seção Forwarded ports e nota de loopback na aba Network
internal/ui/details_view.go                   # repasse das portas encaminhadas e suporte de versão do Lima
internal/ui/network_status.go                 # aviso de portas expostas fora de loopback em Instance information
internal/ui/window.go                         # campo ports (*inventory.PortForwards), atualização ao vivo no watch e reset em stopWatch
internal/ui/details_ports_test.go             # testes de UI: live update, 2.0.0 fallback, falhas, exposição LAN e 800×600 / 1024×768
README.md
CHANGELOG.md
docs/architecture.md
docs/learning/025-forwarded-ports.md
```

As dependências permitidas entre pacotes (`docs/architecture.md`) permanecem inalteradas.

## Complexity Tracking

Nenhuma violação.
