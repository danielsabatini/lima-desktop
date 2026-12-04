---

description: "Task list for Monitoring Activity, History Charts and Collection Settings (023)"
---

# Tasks: Monitoring Activity, History Charts and Collection Settings

**Input**: Design documents from `specs/023-monitoring-activity-history/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/collection.md](contracts/collection.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI da constituição; cada tarefa de teste MUST ser escrita e falhar antes da tarefa de implementação correspondente. Manter complexidade cognitiva `<= 15` por função (inclusive em testes) para o quality gate do SonarQube (`go:S3776`).

**Organization**: Tarefas organizadas por história de usuário (P1 → P2 → P3) para entrega incremental e validação independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo (arquivos distintos, sem dependência de tarefa incompleta)
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`)
- Todos os caminhos de arquivo são exatos e relativos à raiz do repositório

---

## Phase 1: Setup (Rate Formatters & Extended Fixtures)

**Purpose**: Preparar formatadores de taxas (IEC bytes/s para disco e decimal SI bits/s para rede) e atualizar as fixtures anonimizadas do guest Linux.

- [X] T001 [P] Adicionar testes unitários para `FormatByteRate` (`B/s`, `KiB/s`, `MiB/s`, `GiB/s`, negativo/NaN/Inf → `Not available`) e `FormatBitRate` (`bps`, `kbps`, `Mbps`, `Gbps`, base 1000, negativo/NaN/Inf → `Not available`) em `internal/ui/format_test.go` (`contracts/ui.md` seção 1; spec FR-001, FR-003)
- [X] T002 [P] Estender as fixtures anonimizadas `internal/lima/testdata/guest/metrics-debian.txt` e `internal/lima/testdata/guest/metrics-alpine-noswap.txt` com seções reais `===BLOCK===`, `===DISKSTATS===` (incluindo disco inteiro, partições e `loop0`) e `===NETDEV===` (incluindo `lo`, `eth0`, `docker0`, `veth*`, `br-*` e contador colado em `:`) (`contracts/collection.md` seção 4)
- [X] T003 Implementar `FormatByteRate` e `FormatBitRate` em `internal/ui/format.go` (depende de T001; `contracts/ui.md` seção 1; spec FR-001, FR-003)

---

## Phase 2: Foundational (Activity Math, Bounded History & Extended Preferences)

**Purpose**: Construir o núcleo puro de cálculo de atividade/per-vCPU, o armazenamento de histórico limitado em memória e a validação de intervalo/retenção que sustentam todas as histórias de usuário.

**⚠️ CRITICAL**: Nenhuma tarefa das fases de histórias de usuário pode começar antes da conclusão desta fase.

- [X] T004 [P] Escrever testes unitários e concorrentes (`-race`) em `internal/inventory/monitoring_activity_test.go` cobrindo `ComputeStorageActivity` (1ª amostra `Not available`, soma de múltiplos discos, mudança no conjunto de discos, reset de contador, reboot, salto temporal proporcional ao intervalo), `ComputeNetworkActivity` (1ª amostra taxas `Not available` com `TotalsKnown == true`, conversão para bits/s, adição/remoção/reset de interface sem taxas negativas), `ComputePerVCPU` (normalização 0–100% por vCPU) e `ValidateCollectionInterval` (`2`–`60 s`) / `ValidateHistoryRetention` (`5`–`60 min`) (`data-model.md` seção 2; `contracts/collection.md` seção 3; spec FR-001–FR-005, FR-013, FR-014, NFR-006)
- [X] T005 [P] Escrever testes unitários e concorrentes (`-race`) em `internal/inventory/monitoring_history_test.go` cobrindo `HistorySeries` (`Append`, `AppendGap`, `Trim`, `Summary`, preservação de timestamps reais, lacunas sem interpolação, descarte FIFO por retenção e teto `MaxHistoryPoints = 1800`) e `HistoryStore` (limite `MaxTrackedInstanceHistories = 16`, histórico preservado após `Stopped` até expirar com `HistoricalOnly == true`, limpeza imediata em `Delete`, e `Trim` imediato ao reduzir retenção) (`data-model.md` seção 2; `research.md` R4; spec FR-007–FR-009, NFR-002, NFR-006)
- [X] T006 [P] Estender `internal/ui/monitoring_prefs_test.go` cobrindo padrões (`5 s`, `15 min`), persistência de `IntervalSeconds` e `RetentionMinutes`, validação de limites (`ParseMonitoringInterval`, `ParseMonitoringRetention`) e fallback seguro para os padrões diante de valores corrompidos ou fora de faixa (`data-model.md` seção 3; spec FR-013–FR-015)
- [X] T007 Implementar `StorageActivity` (`StorageActivity.ReadBytesPerSec`, `StorageActivity.WriteBytesPerSec`, `StorageActivity.Known`), `NetworkActivity` (`NetworkActivity.RXBitsPerSec`, `NetworkActivity.TXBitsPerSec`, `NetworkActivity.RatesKnown`, `NetworkActivity.TotalRXBytes`, `NetworkActivity.TotalTXBytes`, `NetworkActivity.TotalsKnown`), `PerVCPUUsage` (`PerVCPUUsage.Index`, `PerVCPUUsage.Percent`), `DiskCounters` (`DiskCounters.ReadBytes`, `DiskCounters.WriteBytes`), `NetCounters` (`NetCounters.RXBytes`, `NetCounters.TXBytes`), `MonitoringLimits` (`DefaultCollectionInterval`, `MinCollectionInterval`, `MaxCollectionInterval`, `DefaultHistoryRetention`, `MinHistoryRetention`, `MaxHistoryRetention`, `MaxHistoryPoints`, `MaxTrackedInstanceHistories`) e funções puras de cálculo/validação em `internal/inventory/monitoring_activity.go` (depende de T004; `data-model.md` seção 2; `research.md` R3)
- [X] T008 Implementar `ChartMetric`, `HistoryPoint` (`HistoryPoint.At`, `HistoryPoint.Value`, `HistoryPoint.Secondary`, `HistoryPoint.Valid`), `HistorySeries` (`HistorySeries.Points`, `Append`, `AppendGap`, `Trim`, `Summary`), `HistoryView` (`HistoryView.TargetName`, `HistoryView.Metric`, `HistoryView.Retention`, `HistoryView.Interval`, `HistoryView.Status`, `HistoryView.HistoricalOnly`, `HistoryView.Points`, `HistoryView.PerCPU`, `HistoryView.LastUpdated`) e `HistoryStore` em `internal/inventory/monitoring_history.go` (depende de T005, T007; `data-model.md` seção 2; `research.md` R4)
- [X] T009 Estender `GuestSample` (`GuestSample.PerCPU`, `GuestSample.PerCPUKnown`, `GuestSample.DiskIO`, `GuestSample.DiskIOKnown`, `GuestSample.NetIO`, `GuestSample.NetIOKnown`), `InstanceMonitorSnapshot` (`InstanceMonitorSnapshot.PerCPU`, `InstanceMonitorSnapshot.StorageIO`, `InstanceMonitorSnapshot.NetworkIO`, `InstanceMonitorSnapshot.HasHistory`) e `MonitorState` (`SetTiming`, `Timing`, `HistorySnapshot`, gravação de pontos/lacunas em `RecordHost`/`RecordInstance`, preservação pós-`Stopped` e limpeza em `Delete`) em `internal/inventory/monitoring.go` (depende de T007, T008; `data-model.md` seção 2)
- [X] T010 Estender `MonitoringPreferences` (`MonitoringPreferences.IntervalSeconds`, `MonitoringPreferences.RetentionMinutes`) e adicionar `ParseMonitoringInterval`, `ParseMonitoringRetention` e `saveMonitoringTimingPrefs` em `internal/ui/monitoring_prefs.go` (depende de T006, T007; `data-model.md` seção 3; `research.md` R7)

**Checkpoint**: Domínio de taxas, per-vCPU, histórico limitado e preferências validadas concluídos e testados com `-race`.

---

## Phase 3: User Story 1 - View Guest Storage and Network Activity Rates (Priority: P1) 🎯 MVP

**Goal**: Estender o comando único read-only do guest em `internal/lima` para coletar per-vCPU, disco sem partições e rede sem loopback/bridges/containers, e exibir **Storage I/O**, **Network I/O** e **Network total (`since boot`)** na aba **Monitoring** mantendo a altura fixa da `019`.

**Independent Test**: Com uma instância Linux em execução selecionada e monitoramento habilitado, verificar que na 1ª amostra **Storage I/O** e **Network I/O** mostram `Not available` enquanto **Network total** mostra volumes acumulados com `(since boot)`, e na 2ª amostra mostram taxas em `B/s`–`GiB/s` e `bps`–`Gbps` sem dupla contagem de partições nem de `lo`/`docker0`/`veth*`/`br-*`.

### Tests for User Story 1 ⚠️

- [X] T011 [P] [US1] Estender `internal/lima/guest_metrics_test.go` com testes de contrato cobrindo: per-vCPU ordenado por índice, filtragem de dispositivos inteiros via `===BLOCK===` e fallback sem `===BLOCK===` excluindo partições (`vda1`, `nvme0n1p1`) e dispositivos virtuais/empilhados (`loop*`, `ram*`, `zram*`, `dm-*`, `md*`), filtragem de `/proc/net/dev` excluindo `lo`, `docker*`, `veth*`, `br-*`, `virbr*`, `cni*`, `podman*`, contador colado em `:`, limite de saída `128 KiB`, compatibilidade parcial com fixtures sem as novas seções e sanitização de nomes inválidos (`data-model.md` seção 1; `contracts/collection.md` seções 1–2; spec FR-001–FR-006, NFR-001)

### Implementation for User Story 1

- [X] T012 [US1] Estender `guestMetricsScript` (`===BLOCK===`, `===DISKSTATS===`, `===NETDEV===`, `maxGuestMetricsBytes = 128 << 10`), adicionar `GuestDiskCounters` (`GuestDiskCounters.ReadBytes`, `GuestDiskCounters.WriteBytes`), `GuestNetCounters` (`GuestNetCounters.RXBytes`, `GuestNetCounters.TXBytes`), estender `GuestMetricsSample` (`GuestMetricsSample.PerCPU`, `GuestMetricsSample.PerCPUKnown`, `GuestMetricsSample.DiskIO`, `GuestMetricsSample.DiskIOKnown`, `GuestMetricsSample.NetIO`, `GuestMetricsSample.NetIOKnown`) e implementar os parsers com filtros documentados em `internal/lima/guest_metrics.go` (depende de T011; `data-model.md` seção 1; `contracts/collection.md` seções 1–2; `research.md` R1, R2)
- [X] T013 [US1] Repassar `PerCPU`, `DiskIO` e `NetIO` em `guestSampleFromLima` em `internal/ui/monitoring_loop.go` e exibir os campos **Storage I/O**, **Network I/O** e **Network total** (`since boot`) na grade textual compacta de `internal/ui/details_monitoring.go`, mantendo a altura fixa do quadro de abas (`019` FR-008) (depende de T003, T009, T012; `contracts/ui.md` seção 3; spec FR-001–FR-004, FR-010, FR-016)

**Checkpoint**: User Story 1 (MVP) funcional e testável de forma independente na aba **Monitoring**.

---

## Phase 4: User Story 2 - Inspect Metrics History Charts on Demand (Priority: P2)

**Goal**: Tornar acionáveis por clique e teclado **Guest CPU**, **Guest memory**, **Storage I/O**, **Network I/O** (aba **Monitoring**) e **Host CPU**, **Host memory** (diálogo **Resources**) para abrir um diálogo modal com gráfico temporal nativo em Fyne (sem dependências externas), lacunas sem interpolação, legenda não dependente só de cor, detalhamento por vCPU e suporte a histórico retido de instância desligada.

**Independent Test**: Acionar cada métrica clicável por mouse e teclado na aba **Monitoring** e no diálogo **Resources**, verificar abertura do gráfico com atualização ao vivo, legenda e distinção sólido/tracejado em séries duplas, lacuna real sem interpolação, detalhamento por vCPU em **Guest CPU**, histórico consultável após desligar a instância (identificado como encerrado), retorno de foco ao fechar por `Esc`/`Close` e encaixe em `800 × 600` e `1024 × 768` claro/escuro.

### Tests for User Story 2 ⚠️

- [X] T014 [P] [US2] Escrever testes unitários do widget `timeSeriesChart` e do controle `metricTrigger` em `internal/ui/chart_widget_test.go` cobrindo: segmentação de curvas com lacunas sem interpolação, séries simples (0–100%) e duplas (sólido + tracejado), escala automática de bytes/s e bits/s, estado com `< 2` pontos válidos sem linha zerada falsa, temas claro/escuro e acionamento por teclado (`Enter`/`Space`) em `metricTrigger` (`contracts/ui.md` seções 2 e 4; `research.md` R5, R6; spec FR-010–FR-012, NFR-004)

### Implementation for User Story 2

- [X] T015 [P] [US2] Implementar `metricTrigger` (controle compacto com rótulo `<Title> ↗`, foco visível e acionamento por clique/`Enter`/`Space` sem depender só de cor) em `internal/ui/chart_trigger.go` (depende de T014; `contracts/ui.md` seção 2; spec FR-010)
- [X] T016 [P] [US2] Implementar o widget nativo `timeSeriesChart` usando primitivas `canvas` do Fyne (eixos X/Y com timestamps reais e unidades, curvas interrompidas em lacunas sem interpolação, série primária sólida + série secundária tracejada, adaptação a temas claro/escuro e estado vazio explicativo com `< 2` pontos) em `internal/ui/chart_widget.go` (depende de T014; `contracts/ui.md` seção 4; `research.md` R5; spec FR-008, FR-011, FR-012, NFR-003, NFR-004)
- [X] T017 [US2] Implementar o diálogo modal `chartDialog` (`showChart`, atualização ao vivo, resumo `Current`/`Min`/`Max`, legenda explícita, aviso de histórico retido para instância desligada, seção **Per-vCPU** em `ChartGuestCPU`, suporte a abertura sobre **Resources** com `w.charting != nil` impedindo gráficos duplicados, fechamento por `Esc`/`Close` devolvendo foco ao trigger e fechamento automático ao excluir instância ou trocar ambiente) em `internal/ui/chart_dialog.go` (depende de T009, T015, T016; `contracts/ui.md` seção 4; `research.md` R6; spec FR-009, FR-011, FR-012, FR-016)
- [X] T018 [US2] Integrar os `metricTrigger` clicáveis em `internal/ui/details_monitoring.go` (**Guest CPU ↗**, **Guest memory ↗**, **Storage I/O ↗**, **Network I/O ↗**) e em `internal/ui/resources_dialog.go` (**Host CPU ↗**, **Host memory ↗**), conectando `w.charting`, atualização ao vivo e fechamento seguro em `internal/ui/details_view.go`, `internal/ui/monitoring_loop.go` e `internal/ui/window.go` (depende de T013, T017; `contracts/ui.md` seções 2–4; spec FR-009–FR-012)

**Checkpoint**: User Stories 1 e 2 funcionais e testáveis de forma independente.

---

## Phase 5: User Story 3 - Configure Collection Interval and History Retention (Priority: P3)

**Goal**: Estender **Settings → Monitoring** com os campos **Collection interval (seconds)** (`2`–`60`, padrão `5`) e **History retention (minutes)** (`5`–`60`, padrão `15`), validação inline, botão **Apply**, aplicação imediata sem duplicar coletores, descarte imediato de amostras expiradas e persistência entre reinicializações.

**Independent Test**: Abrir **Settings → Monitoring** (com **Troubleshoot** ainda selecionado inicialmente), validar padrões `5 s` / `15 min`, testar entradas inválidas verificando recusa inline, aplicar `2 s` / `5 min` durante monitoramento ativo confirmando novo ritmo sem coletores duplicados e corte do histórico para 5 min, e reiniciar a janela verificando persistência e fallback seguro para preferências corrompidas.

### Tests for User Story 3 ⚠️

- [X] T019 [P] [US3] Escrever testes de UI abrangentes em `internal/ui/monitoring_activity_ui_test.go` cobrindo: exibição de **Storage I/O**, **Network I/O** e **Network total** (1ª amostra `Not available` vs 2ª amostra válida), abertura por clique e teclado dos 6 gráficos (4 da VM na aba **Monitoring** + 2 do Host sobre **Resources**), detalhamento **Per-vCPU**, lacunas sem interpolação, histórico retido consultável após desligar instância e limpeza/fechamento ao excluir instância, **Settings → Monitoring** (padrões `5 s`/`15 min`, validação de entradas inválidas, `Apply` imediato aparando histórico e reiniciando coletores sem duplicação, persistência entre reinicializações) e encaixe completo em `800 × 600` e `1024 × 768` nos temas claro e escuro (`contracts/ui.md`; spec FR-001–FR-016, SC-001–SC-006)
- [X] T020 [P] [US3] Estender `internal/ui/monitoring_race_test.go` para exercitar concorrentemente (`-race`) alteração de intervalo/retenção (`setMonitoringTiming`), leitura de `HistorySnapshot` enquanto gráficos estão abertos e `window.Close()` garantindo ausência de corridas e encerramento limpo (`spec` FR-015, NFR-002, NFR-003)

### Implementation for User Story 3

- [X] T021 [US3] Adicionar os campos **Collection interval (seconds)** e **History retention (minutes)**, validação inline e botão **Apply** na seção **Monitoring** de `internal/ui/settings_dialog.go` (preservando **Troubleshoot** no índice 0) (`contracts/ui.md` seção 5; `research.md` R7; spec FR-013–FR-016)
- [X] T022 [US3] Carregar `IntervalSeconds` e `RetentionMinutes` na inicialização do `Window`, usar `w.monitor.Timing()` nos coletores de `internal/ui/monitoring_loop.go` e implementar `Window.setMonitoringTiming` (validando, salvando preferências, aparando o histórico em `MonitorState`, atualizando gráfico aberto e reiniciando apenas coletores ativos sem duplicação) em `internal/ui/window.go` e `internal/ui/monitoring_loop.go`, garantindo que todos os testes de T019 e T020 passem (depende de T010, T018, T019, T020, T021; `research.md` R7; spec FR-013–FR-016)

**Checkpoint**: Todas as histórias de usuário (US1, US2 e US3) implementadas e verificadas por testes automatizados.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Atualizar documentação do produto, nota de aprendizado e aprovar todos os quality gates do projeto.

- [X] T023 [P] Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/023-monitoring-activity-history.md` (Princípio IX; `plan.md` Project Structure)
- [X] T024 Executar `make check` e `make verify` (incluindo `gofmt`, `go vet` Linux/`darwin`/`windows`, `golangci-lint`, testes com `-race`, integração em Lima `2.0.0` e `2.3.0`, `govulncheck` e quality gate do SonarQube com cobertura >= 80% no código novo e `0` apontamentos abertos) e registrar o resultado em `specs/023-monitoring-activity-history/validation.md` (spec SC-007)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: sem dependências — T001 e T002 em paralelo → T003.
- **Phase 2 (Foundational)**: T004, T005 e T006 em paralelo → T007 → T008 → T009 (com T010 em paralelo após T006/T007). Bloqueia todas as User Stories.
- **Phase 3 (US1 — P1 MVP)**: depende de Phase 1 (T002, T003) e Phase 2 (T009): T011 → T012 → T013.
- **Phase 4 (US2 — P2)**: depende de Phase 1 (T003) e Phase 2 (T009); T014 → T015 e T016 em paralelo → T017 → T018 (após T013).
- **Phase 5 (US3 — P3)**: depende de Phase 2 (T010) e Phase 4 (T018): T019 e T020 em paralelo → T021 e T022.
- **Phase 6 (Polish & Quality Gates)**: depende de Phases 3, 4 e 5 concluídas (T023 → T024).

### Parallel Opportunities

- **Phase 1**: T001 (`format_test.go`) e T002 (`testdata/guest/*`).
- **Phase 2**: T004 (`monitoring_activity_test.go`), T005 (`monitoring_history_test.go`) e T006 (`monitoring_prefs_test.go`) em paralelo.
- **Phase 4 (US2)**: T015 (`chart_trigger.go`) e T016 (`chart_widget.go`) em paralelo após T014.
- **Phase 5 (US3)**: T019 (`monitoring_activity_ui_test.go`) e T020 (`monitoring_race_test.go`) em paralelo.

---

## Parallel Example: User Story 2

```text
# 1. Testes primeiro:
T014 [P] [US2] internal/ui/chart_widget_test.go

# 2. Componentes independentes em paralelo após falha inicial dos testes:
T015 [P] [US2] internal/ui/chart_trigger.go
T016 [P] [US2] internal/ui/chart_widget.go

# 3. Composição do diálogo e integração:
T017 [US2] internal/ui/chart_dialog.go
T018 [US2] internal/ui/details_monitoring.go + resources_dialog.go + window.go + monitoring_loop.go
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Concluir Phase 1 (T001–T003) e Phase 2 (T004–T010).
2. Concluir Phase 3 — User Story 1 (T011–T013).
3. Validar taxas de **Storage I/O**, **Network I/O** e **Network total** na aba **Monitoring** antes de avançar para os gráficos.

### Incremental Delivery

1. Phase 1 + Phase 2 → formatadores, cálculos puros de disco/rede/per-vCPU, `HistoryStore` limitado e preferências prontas.
2. Phase 3 (US1) → atividade de disco e rede na aba **Monitoring** com deduplicação validada por contrato.
3. Phase 4 (US2) → clique/teclado abrindo gráficos temporais nativos em Fyne (VM + Host) com lacunas sem interpolação e detalhamento por vCPU.
4. Phase 5 (US3) → **Collection interval** e **History retention** configuráveis e persistidos em **Settings → Monitoring**.
5. Phase 6 → documentação (`README.md`, `CHANGELOG.md`, `docs/architecture.md`, `docs/learning/023-monitoring-activity-history.md`) e `make verify` (incluindo `zsh -ilc 'make sonar'` com `SONAR_TOKEN`).

---

## Notes

- Manter complexidade cognitiva `<= 15` por função (código e testes) para aprovar o SonarQube de primeira.
- Nenhuma dependência externa nova no `go.mod`: gráficos usam exclusivamente primitivas `canvas` do Fyne v2.8.3.
- Não commitar nem fazer push sem pedido explícito do responsável; integração somente na branch `dev` após `make verify` aprovado.
