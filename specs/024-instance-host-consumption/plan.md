# Implementation Plan: Instance Host Resource Consumption

**Branch**: `024-instance-host-consumption` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Completar a terceira fatia do **Resource Monitoring** atribuindo de forma estritamente confiável, somente leitura e sem heurísticas ambíguas por nome os recursos do host (CPU e memória) consumidos por cada instância em execução do Lima:
- em `internal/platform`, adicionar leitor Linux (`/proc/<pid>/stat`, `/proc/<pid>/smaps_rollup` com fallback para `statm`, `/proc/sys/kernel/random/boot_id`) que valida arquivos PID documentados pelo Lima no diretório da instância (`ha.pid`, `<vmType>.pid`, `*.drv.pid` e `boot-session.tmp`, recusando symlinks e titularidade alheia) e constrói em uma única varredura dos processos do usuário corrente a árvore descendente vinculada pelo SO, com fallback explícito (`Supported: false`) para `!linux`;
- em `internal/inventory`, implementar o cálculo puro de `% of host` e `equivalent CPUs`, proteção contra mudança de conjunto de PIDs / reutilização de PID (`starttime`), classificação explícita de precisão (`AccuracyExact`, `AccuracyPartial`, `AccuracyEstimated`, `AccuracyUnavailable`), histórico de `ChartInstanceHostCPU` e `ChartInstanceHostMemory` em `HistoryStore`, e agregação consolidada `AggregatedInstanceConsumption` para instâncias em execução;
- em `internal/ui` e `cmd/lima-desktop`, injetar `ReadInstanceHostProcesses`, exibir **Host CPU ↗** e **Host memory ↗** na aba **Monitoring** (inclusive para convidados em execução não-Linux, preservando a altura fixa da `019`), exibir **Instances host CPU**, **Instances host memory** e **Measured instances** no diálogo **Resources** (quando **Host monitoring** estiver habilitado), e habilitar os gráficos sob demanda de consumo no host com escala IEC bytes para memória.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão do Go — sem dependências externas novas
- **Storage**: somente em memória (reutilizando `HistoryStore` limitado da `023` sem banco de dados nem persistência em disco)
- **Testing**: `go test -race` em `internal/platform`, `internal/inventory` e `internal/ui`; fixtures/árvores temporárias em testes de `platform` validando arquivos PID, symlinks, `boot-session.tmp`, `smaps_rollup` PSS vs `statm` RSS e árvore de processos filhos; testes de `inventory` cobrindo precisão (`Exact`/`Partial`/`Estimated`/`Unavailable`), mudança de PID/`starttime`, e agregação mista; testes de UI cobrindo aba **Monitoring** (Linux e não-Linux), diálogo **Resources**, gráficos **Host CPU ↗** / **Host memory ↗** e encaixe `800 × 600` / `1024 × 768` claro/escuro; `make verify`
- **Target Platform**: Linux AMD64 com driver QEMU validado; pacotes sem Fyne mantidos compatíveis (`GOOS=darwin`, `GOOS=windows` via `go vet`)
- **Project Type**: Aplicação desktop
- **Constraints**: somente leitura, usuário corrente (sem root); zero heurísticas por nome de processo; sem invocar `limactl shell` para atribuição no host; justificativa formal do Princípio IV documentada em `research.md` para leitura validada dos arquivos PID do Lima; altura fixa do quadro de abas (`019` FR-008) preservada

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Execução com usuário corrente, sem root; recusa de symlinks em `Dir`, `boot-session.tmp` e `*.pid`; verificação de UID; validação de `VMType` e PIDs; zero dependências novas | Conforme | Conforme | [research.md](research.md) (R1); [contracts/collection.md](contracts/collection.md) |
| II — Simplicity & Additive Evolution | Terceira e última fatia aditiva sobre `022`/`023`; zero dependências novas; zero novos pacotes; reutiliza `HistoryStore`, `metricTrigger`, `timeSeriesChart` e `chartDialog` | Conforme | Conforme | [research.md](research.md) (R4, R5); Project Structure |
| III — Idiomatic Go | Go 1.27 e Fyne; nomes em inglês; funções pequenas e legíveis (`cognitive complexity <= 15`); erros e limitações explícitos | Conforme | Conforme | [data-model.md](data-model.md); Project Structure |
| IV — Native Lima Integration | `limactl list --json` não expõe PIDs; uso isolado e validado de `ha.pid`, `<vmType>.pid` e `boot-session.tmp` documentados em *Internal data structure* do Lima, formalmente justificado em `research.md` (R1) com fallback `Unavailable` | Conforme | Conforme | [research.md](research.md) (R1); [contracts/collection.md](contracts/collection.md) |
| V — Operational Robustness & Resilience | Proteção contra reutilização de PID (`starttime`) e boots antigos (`boot-session.tmp`); classificação honesta (`Exact`/`Partial`/`Estimated`/`Unavailable`); descarte de baseline em restart/mudança de PID; encerramento limpo | Conforme | Conforme | [research.md](research.md) (R1–R3); [data-model.md](data-model.md) |
| VI — Quality & Testability | Testes antes do código; cálculo e classificação 100% testáveis sem Lima nem Fyne; `-race` em `platform`, `inventory` e `ui`; cobertura >= 80% no código novo; `make verify` com SonarQube `PASSED` | Conforme | Conforme | [quickstart.md](quickstart.md); Project Structure |
| VII — UX & Portability | Particularidades Linux `/proc` isoladas em `internal/platform/*_linux.go` com fallback `!linux` compilável em `darwin`/`windows`; altura fixa da aba `Monitoring`; `800 × 600` e `1024 × 768` claro/escuro; acesso por teclado | Conforme | Conforme | [research.md](research.md) (R2, R5); [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `024-instance-host-consumption` aprovada em 2026-12-04; artefatos completos antes de `tasks` e código | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos Spec Kit em pt-BR com títulos/identificadores em inglês; atualização planejada de `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/024-instance-host-consumption.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/platform/
├── process_metrics.go                 # ProcessTarget, ProcessTick, ProcessMemoryKind, InstanceProcessSample, HostProcessSnapshot e parsers puros de /proc/<pid>/stat, smaps_rollup e statm
├── process_metrics_linux.go           # ReadHostProcessesSample (Linux: validação de Dir, boot-session.tmp, ha.pid/<vmType>.pid/*.drv.pid, árvore de processos do usuário, PSS/RSS)
├── process_metrics_other.go           # ReadHostProcessesSample fallback (!linux: Supported=false)
└── process_metrics_test.go            # testes com -race: parsers de stat/smaps_rollup/statm, symlinks recusados, UID/boot_id mismatch, árvore de filhos e leitura no Linux

internal/inventory/
├── monitoring.go                      # extensão de MonitorState, InstanceMonitorSnapshot, AllocationSummary e HistorySnapshot para ChartInstanceHostCPU / ChartInstanceHostMemory
├── monitoring_history.go              # inclusão de ChartInstanceHostCPU e ChartInstanceHostMemory em ChartMetric
├── monitoring_host_processes.go       # MeasurementAccuracy, InstanceHostConsumption, AggregatedInstanceConsumption e funções puras de cálculo/agregação
└── monitoring_host_processes_test.go  # testes com -race: % host + equivalent CPUs, PSS vs RSS, mudança de PID/starttime, Partial/Estimated/Unavailable e agregação mista

internal/ui/
├── app.go                             # ReadHostProcesses em ui.Services
├── monitoring_loop.go                 # integração de ReadHostProcesses para instância selecionada (inclusive não-Linux) e para agregado em Host monitoring
├── details_monitoring.go              # campos Host CPU ↗ e Host memory ↗, suporte a exibição no host para convidados não-Linux e nota de limitação
├── resources_dialog.go                # exibição de Instances host CPU, Instances host memory, Measured instances e nota de parcialidade/limitação
├── chart_widget.go                    # suporte a chartUnitBytes (escala IEC B..TiB)
├── chart_dialog.go                    # suporte a ChartInstanceHostCPU e ChartInstanceHostMemory com aviso de precisão
├── monitoring_host_ui_test.go         # testes de UI: Host CPU/memory na aba Monitoring (Linux e não-Linux), agregado e Partial em Resources, gráficos Host CPU/memory e 800×600 / 1024×768 claro/escuro
└── monitoring_race_test.go            # estender teste concorrente (-race) cobrindo coleta de processos no host

cmd/lima-desktop/
└── main.go                            # injeção de ReadHostProcesses via platform.ReadHostProcessesSample

README.md
CHANGELOG.md
docs/architecture.md
docs/learning/024-instance-host-consumption.md
```

As dependências permitidas entre pacotes (`docs/architecture.md`) permanecem integralmente preservadas.

## Complexity Tracking

Nenhuma violação. (A leitura validada de arquivos PID do diretório da instância do Lima é justificada conforme o Princípio IV em [research.md](research.md), R1, sem constituir violação.)
