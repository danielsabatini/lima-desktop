# Implementation Plan: Monitoring Cleanup

**Branch**: `030-monitoring-cleanup` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Remover, em todas as camadas, o que o monitoramento coleta ou calcula sem exibir, mantendo a interface da `029`. Levantamento feito com `deadcode` (`golang.org/x/tools/cmd/deadcode`, executado via `go run`, sem entrar nas dependências do projeto), `golangci-lint` e revisão dos fluxos que ainda rodavam sem chegar à interface.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 — sem dependências novas
- **Testing**: testes existentes ajustados às novas assinaturas; `make verify`
- **Constraints**: nenhuma mudança visível

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Menos leituras no convidado (`/proc/loadavg`, `/proc/sys/kernel/osrelease`) e no computador | Conforme | Conforme | Project Structure |
| II — Simplicity & Additive Evolution | Remoção de ~1.600 linhas sem uso | Conforme | Conforme | Project Structure |
| III — Idiomatic Go | Assinaturas menores (`InstanceTarget`, `RecordInstance`, `SetInterval`) | Conforme | Conforme | Project Structure |
| IV — Native Lima Integration | Comando do convidado continua único e somente leitura | Conforme | Conforme | `internal/lima/guest_metrics.go` |
| V — Operational Robustness & Resilience | Bases de CPU, I/O e processos e proteção contra reutilização de PID mantidas | Conforme | Conforme | `internal/inventory` |
| VI — Quality & Testability | `make verify` com SonarQube `PASSED` | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | Interface inalterada; `darwin` e `windows` compilam | Conforme | Conforme | [spec.md](spec.md) |
| VIII — Spec-Driven Development | Spec `030` aprovada pelo pedido do responsável em 2026-12-04 | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | Sem mudança visível; documentação do produto inalterada | Conforme | Conforme | — |

## Project Structure

```text
internal/lima/guest_metrics.go            # sem load, kernel, swap e CPU por vCPU
internal/platform/process_metrics*.go     # amostra com processos e memória medida
internal/inventory/
├── monitoring.go                         # sem histórico, retenção, resumo de alocação e consumo da instância selecionada
├── monitoring_activity.go                # sem retenção, CPU por vCPU e totais de rede
├── monitoring_host_processes.go          # sem precisão nem consumo agregado
└── monitoring_history.go                 # removido
internal/ui/
├── monitoring_loop.go                    # coleta da instância só no convidado
├── monitoring_prefs.go                   # sem retenção
├── settings_dialog.go, window.go         # SetInterval/Interval
cmd/lima-desktop/main.go                  # conversão simplificada
```

## Complexity Tracking

Nenhuma violação da constituição.
