# Implementation Plan: Monitoring Activity, History Charts and Collection Settings

**Branch**: `023-monitoring-activity-history` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Evoluir de forma aditiva a fundação da `022-resource-monitoring` (já integrada em `dev`) para entregar:
- em `internal/lima`, estender o comando único read-only `Client.GuestMetrics` (limite 128 KiB) para coletar também contadores por vCPU (`/proc/stat`), dispositivos de bloco inteiros (`/sys/block` + `/proc/diskstats`, sem partições nem virtuais/empilhados) e interfaces de rede elegíveis (`/proc/net/dev`, sem loopback nem interfaces virtuais/bridges/containers);
- em `internal/inventory`, adicionar cálculo puro de taxas de armazenamento (bytes/s), taxas/totais de rede (bits/s e bytes acumulados), utilização por vCPU, e um buffer de histórico em memória estritamente limitado (`HistorySeries`, teto `1800` pontos por série, retenção configurável `5–60 min`, intervalo configurável `2–60 s`, lacunas explícitas sem interpolação, retenção de histórico após desligamento até expirar e limpeza imediata na exclusão);
- em `internal/ui`, adicionar formatadores `FormatByteRate` (IEC bytes/s) e `FormatBitRate` (SI bits/s), estender `MonitoringPreferences` com `IntervalSeconds` e `RetentionMinutes` validados, enriquecer a aba textual **Monitoring** com **Storage I/O**, **Network I/O** e **Network total** (mantendo a altura fixa da `019`), tornar os campos clicáveis e acessíveis por teclado (**Guest CPU ↗**, **Guest memory ↗**, **Storage I/O ↗**, **Network I/O ↗**, **Host CPU ↗**, **Host memory ↗**), criar o widget nativo `timeSeriesChart` e o diálogo modal `chartDialog` (sem dependências externas, com atualização ao vivo, distinção visual não dependente só de cor e detalhamento por vCPU), e adicionar os campos validados de intervalo e retenção em **Settings → Monitoring**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (primitivas nativas `canvas.Rectangle`, `canvas.Line`, `canvas.Text` para gráficos) e biblioteca padrão do Go — sem dependências novas
- **Storage**: histórico exclusivamente em memória com teto rígido (`MaxHistoryPoints = 1800`, `MaxTrackedInstanceHistories = 16`, sem banco de dados nem persistência após fechar); preferências persistidas estendidas em `fyne.Preferences` (`monitoring.interval_seconds`, `monitoring.retention_minutes`) com validação e fallback seguro
- **Testing**: `go test -race` em `internal/lima`, `internal/inventory` e testes concorrentes de `internal/ui`; fixtures anonimizadas cobrindo disco+partições, interfaces loopback/docker/veth/bridge, contador colado em `:` e coleta parcial; testes unitários do widget/diálogo de gráfico, validação de intervalo/retenção, lacunas sem interpolação, histórico pós-desligamento e encaixe em `800 × 600` e `1024 × 768` claro/escuro; integração Lima `2.0.0` e `2.3.0`; `make verify`
- **Target Platform**: Linux AMD64 validado; pacotes sem Fyne mantidos portáveis (`GOOS=darwin` e `GOOS=windows` via `go vet`)
- **Project Type**: Aplicação desktop
- **Constraints**: somente leitura; uma única invocação `limactl shell --start=false` por ciclo; zero dependências externas novas; altura fixa do quadro de abas (`019` FR-008) preservada; zero redesenho de gráfico quando fechado; zero duplicação de coletores ao trocar intervalo

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Execução sem root; sem interpolação shell; limite de saída 128 KiB; validação de nomes de dispositivos/interfaces e contadores não confiáveis; validação estrita de intervalo/retenção na UI e nas preferências; sem novas dependências | Conforme | Conforme | [research.md](research.md) (R1, R2, R7); [contracts/collection.md](contracts/collection.md) |
| II — Simplicity & Additive Evolution | Evolução aditiva sobre a `022`; zero dependências externas (gráfico nativo em `canvas` do Fyne); zero novos pacotes; sem banco de dados nem daemon; atribuição de processos do host mantida separada na `024` | Conforme | Conforme | [research.md](research.md) (R5); Project Structure |
| III — Idiomatic Go | Go 1.27 e Fyne; nomes em inglês; funções puras pequenas (complexidade cognitiva <= 15); tratamento explícito de erros; sem estado global mutável | Conforme | Conforme | [data-model.md](data-model.md); Project Structure |
| IV — Native Lima Integration | Coleta do guest via CLI oficial `limactl shell --start=false --workdir=/`; zero leitura de arquivos internos sem contrato do Lima; zero agentes nas VMs; fechar o app não afeta VMs | Conforme | Conforme | [research.md](research.md) (R1); [contracts/collection.md](contracts/collection.md) |
| V — Operational Robustness & Resilience | Lacunas explícitas sem interpolação; descarte seguro de taxas em adição/remoção de interface, reset de contadores, reboot ou suspensão; teto de memória limitado (`1800` pts/série); reinício limpo de coletores ao alterar intervalo sem duplicar goroutines; pilha segura de modais (`Resources` → gráfico) | Conforme | Conforme | [research.md](research.md) (R3, R4, R6); [data-model.md](data-model.md) |
| VI — Quality & Testability | Testes antes da implementação; lógica de deduplicação, taxas, histórico e validação 100% pura e testável com `-race`; fixtures anonimizadas; integração Lima `2.0.0` e `2.3.0`; cobertura >= 80% no código novo; `make verify` com SonarQube `PASSED` | Conforme | Conforme | [contracts/collection.md](contracts/collection.md); [quickstart.md](quickstart.md) |
| VII — UX & Portability | Aba **Monitoring** mantém altura fixa da `019`; acionamento por clique e teclado com indicador não dependente só de cor (`↗` + legenda/traço sólido vs tracejado); foco preservado em `Esc`/`Close`; `800 × 600` e `1024 × 768` claro/escuro; pacotes sem Fyne válidos em `darwin` e `windows` | Conforme | Conforme | [research.md](research.md) (R5, R6); [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `023-monitoring-activity-history` aprovada em 2026-12-03; artefatos completos (`spec`, `research`, `data-model`, `contracts`, `quickstart`, `plan`, `tasks`) antes do código | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos Spec Kit em pt-BR com títulos e identificadores em inglês; atualização planejada de `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/023-monitoring-activity-history.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/lima/
├── guest_metrics.go                 # extensão de guestMetricsScript (===BLOCK===, ===DISKSTATS===, ===NETDEV===), PerCPU, DiskIO, NetIO e filtros documentados
├── guest_metrics_test.go            # testes de contrato ampliados (partições excluídas, loopback/docker/veth/br excluídos, contador colado em :, per-vCPU, compatibilidade parcial)
└── testdata/guest/
    ├── metrics-debian.txt           # fixture atualizada com ===BLOCK===, ===DISKSTATS=== e ===NETDEV===
    └── metrics-alpine-noswap.txt    # fixture atualizada com ===BLOCK===, ===DISKSTATS=== e ===NETDEV===

internal/inventory/
├── monitoring.go                    # extensão de MonitorState com timing configurável, baselines de disco/rede/per-vCPU e integração com HistoryStore
├── monitoring_activity.go           # funções puras: PerVCPUUsage, StorageActivity, NetworkActivity, ValidateCollectionInterval, ValidateHistoryRetention e maxGapForInterval
├── monitoring_history.go            # HistoryPoint, HistorySeries, HistoryView, ChartMetric, HistoryStore (FIFO, Trim, AppendGap, Summary, teto 1800 pts / 16 instâncias)
├── monitoring_activity_test.go      # testes (-race) de taxas disco/rede, adição/remoção de interface, reset, per-vCPU e validação de limites
└── monitoring_history_test.go       # testes (-race) de janela de retenção, teto 1800 pontos, lacunas sem interpolação, Trim imediato, histórico pós-desligamento e limpeza em Delete

internal/ui/
├── format.go                        # FormatByteRate (IEC B/s–GiB/s) e FormatBitRate (SI bps–Gbps)
├── format_test.go                   # testes unitários de FormatByteRate e FormatBitRate
├── monitoring_prefs.go              # IntervalSeconds (2–60, padrão 5) e RetentionMinutes (5–60, padrão 15) + parsers/validação
├── monitoring_prefs_test.go         # testes de padrões, limites, persistência e fallback para valores corrompidos
├── chart_trigger.go                 # widget acionável por clique e teclado (metricTrigger com indicador ↗)
├── chart_widget.go                  # widget nativo Fyne timeSeriesChart (eixos X/Y, lacunas sem interpolação, linha sólida + tracejada, temas claro/escuro)
├── chart_dialog.go                  # diálogo modal chartDialog (título, gráfico, resumo Current/Min/Max, per-vCPU, aviso pós-desligamento, atualização ao vivo, foco)
├── details_monitoring.go            # campos Storage I/O, Network I/O, Network total e triggers clicáveis mantendo altura fixa
├── resources_dialog.go              # triggers clicáveis em Host CPU e Host memory abrindo chartDialog sobre Resources
├── settings_dialog.go               # campos Collection interval e History retention com validação inline e botão Apply
├── monitoring_loop.go               # uso do intervalo configurável, repasse de PerCPU/DiskIO/NetIO, setMonitoringTiming sem duplicação de coletores e atualização ao vivo de chartDialog
├── window.go                        # campo charting (*chartDialog), carga de timing nas preferências, fechamento seguro ao excluir instância/mudar ambiente
├── monitoring_activity_ui_test.go   # testes de UI: Storage/Network I/O, clique/teclado abrindo gráficos (VM + Host sobre Resources), per-vCPU, lacunas, pós-desligamento, Settings Apply/validação/persistência e 800×600 / 1024×768 claro/escuro
└── monitoring_race_test.go          # estender teste concorrente (-race) cobrindo alteração de intervalo/retenção em tempo de execução

README.md
CHANGELOG.md
docs/architecture.md
docs/learning/023-monitoring-activity-history.md
```

As dependências permitidas entre pacotes (`docs/architecture.md`) permanecem integralmente preservadas.

## Complexity Tracking

Nenhuma violação.
