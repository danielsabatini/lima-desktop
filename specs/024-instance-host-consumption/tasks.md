---

description: "Task list for Instance Host Resource Consumption (024)"
---

# Tasks: Instance Host Resource Consumption

**Input**: Design documents from `specs/024-instance-host-consumption/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/collection.md](contracts/collection.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI da constituição; cada tarefa de teste MUST ser escrita e falhar antes da tarefa de implementação correspondente. Manter complexidade cognitiva `<= 15` por função (código e testes) para aprovação no SonarQube (`go:S3776`).

**Organization**: Tarefas organizadas por história de usuário (P1 → P2 → P3) para entrega incremental e validação independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo (arquivos distintos, sem dependência de tarefa incompleta)
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`)
- Todos os caminhos de arquivo são exatos e relativos à raiz do repositório

---

## Phase 1: Foundational — Platform Process Attribution (`internal/platform`)

**Purpose**: Implementar e validar o leitor seguro e somente leitura dos arquivos PID documentados pelo Lima e da árvore de processos do usuário no host Linux, com fallback explícito para `!linux`.

**⚠️ CRITICAL**: Bloqueia todas as histórias de usuário.

- [X] T001 [P] Escrever testes unitários e concorrentes (`-race`) em `internal/platform/process_metrics_test.go` cobrindo: parsing de `/proc/<pid>/stat` (inclusive nome de processo contendo espaços e `)`), parsing de `/proc/<pid>/smaps_rollup` (`Pss:`) e fallback `/proc/<pid>/statm` (`VmRSS`), validação de `Dir` e arquivos PID (`ha.pid`, `qemu.pid`, `*.drv.pid`) recusando symlinks e tamanhos inválidos, validação de `boot-session.tmp` contra `boot_id` divergente, expansão determinística de árvore de processos filhos sem heurística por nome e leitura real do processo corrente no Linux (`data-model.md` seção 1; `contracts/collection.md` seção 1; spec FR-001, FR-002, NFR-001, NFR-005)
- [X] T002 Implementar `ProcessTarget` (`ProcessTarget.Name`, `ProcessTarget.Dir`, `ProcessTarget.VMType`), `ProcessTick` (`ProcessTick.PID`, `ProcessTick.StartTime`, `ProcessTick.CPUTicks`), `ProcessMemoryKind` (`MemoryMethodNone`, `MemoryMethodPSS`, `MemoryMethodRSS`), `InstanceProcessSample` (`InstanceProcessSample.Supported`, `InstanceProcessSample.FoundAny`, `InstanceProcessSample.Complete`, `InstanceProcessSample.Processes`, `InstanceProcessSample.MemoryBytes`, `InstanceProcessSample.MemoryMethod`, `InstanceProcessSample.Limitation`), `HostProcessSnapshot` (`HostProcessSnapshot.HostCPUTicks`, `HostProcessSnapshot.HostCPUKnown`, `HostProcessSnapshot.LogicalCPUs`, `HostProcessSnapshot.Instances`) e parsers puros em `internal/platform/process_metrics.go`, leitor Linux em `internal/platform/process_metrics_linux.go` (`//go:build linux`) e fallback `!linux` em `internal/platform/process_metrics_other.go` (`//go:build !linux`) (depende de T001; `data-model.md` seção 1; `contracts/collection.md` seção 1; `research.md` R1–R4)

---

## Phase 2: Foundational — Domain Calculation, Accuracy & History (`internal/inventory`)

**Purpose**: Implementar cálculo puro de `% of host` / `equivalent CPUs`, proteção contra mudança de PID / `starttime`, classificação explícita de precisão (`Exact`, `Partial`, `Estimated`, `Unavailable`), agregação entre instâncias e extensão de `HistoryStore` / `MonitorState`.

- [X] T003 [P] Escrever testes unitários e concorrentes (`-race`) em `internal/inventory/monitoring_host_processes_test.go` cobrindo: 1ª amostra de CPU `Not available`, cálculo `% of host` e `equivalent CPUs`, proteção contra mudança de conjunto de PIDs ou `starttime` (restart/reutilização de PID), classificação `Exact`/`Partial`/`Estimated`/`Unavailable`, agregação entre múltiplas instâncias (0 em execução, todas exatas, mistura com `Partial` e `Unavailable`), histórico de `ChartInstanceHostCPU` / `ChartInstanceHostMemory` e limpeza em parada/exclusão (`data-model.md` seção 2; `contracts/collection.md` seção 2; spec FR-003–FR-012, NFR-005)
- [X] T004 Estender `ChartMetric` com `ChartInstanceHostCPU` e `ChartInstanceHostMemory` em `internal/inventory/monitoring_history.go` e implementar `MeasurementAccuracy` (`AccuracyUnavailable`, `AccuracyExact`, `AccuracyPartial`, `AccuracyEstimated`), `InstanceHostConsumption` (`InstanceHostConsumption.CPUPercent`, `InstanceHostConsumption.EquivalentCPUs`, `InstanceHostConsumption.EquivalentCPUsKnown`, `InstanceHostConsumption.MemoryBytes`, `InstanceHostConsumption.MemoryKnown`, `InstanceHostConsumption.Accuracy`, `InstanceHostConsumption.Limitation`), `AggregatedInstanceConsumption` (`AggregatedInstanceConsumption.RunningCount`, `AggregatedInstanceConsumption.MeasuredCount`, `AggregatedInstanceConsumption.CPUPercent`, `AggregatedInstanceConsumption.EquivalentCPUs`, `AggregatedInstanceConsumption.EquivalentCPUsKnown`, `AggregatedInstanceConsumption.MemoryBytes`, `AggregatedInstanceConsumption.MemoryKnown`, `AggregatedInstanceConsumption.Accuracy`, `AggregatedInstanceConsumption.Limitation`) e funções puras em `internal/inventory/monitoring_host_processes.go` (depende de T003; `data-model.md` seção 2; `contracts/collection.md` seção 2)
- [X] T005 Estender `InstanceMonitorSnapshot` (`InstanceMonitorSnapshot.HostConsumption`), `AllocationSummary` (`AllocationSummary.EffectiveConsumption`) e `MonitorState` (`RecordInstanceHostProcesses`, `RecordHostProcesses`, `HistorySnapshot` para `ChartInstanceHostCPU`/`ChartInstanceHostMemory`, baselines de PIDs por instância e limpeza em `Stop`/`Delete`/`Restart`) em `internal/inventory/monitoring.go` (depende de T004; `data-model.md` seção 2; `research.md` R2–R4)

**Checkpoint**: Fundação de plataforma e domínio completa e verificada com `-race`.

---

## Phase 3: User Story 1 - View Selected Instance Host CPU and Memory Consumption (Priority: P1) 🎯 MVP

**Goal**: Exibir **Host CPU** (`% of host · X CPUs`) e **Host memory** (IEC sem dupla contagem + indicação de precisão/limitação) na aba **Monitoring** para a instância selecionada (inclusive convidados em execução não-Linux), respeitando todos os estados do ciclo de vida e mantendo a altura fixa da `019`.

**Independent Test**: Com **Instance monitoring** habilitado em uma instância em execução (testando Linux e não-Linux), validar 1ª amostra (`Host CPU` `Not available`, `Host memory` em IEC), 2ª amostra (`% of host · CPUs`), sinalização `Partial`/`Estimated`/`Not available` conforme retorno dos processos, e limpeza imediata ao desligar.

### Implementation for User Story 1

- [X] T006 [US1] Adicionar `ReadHostProcesses` em `ui.Services` (`internal/ui/app.go`) e injetar `platform.ReadHostProcessesSample` em `cmd/lima-desktop/main.go` e no fake de testes em `internal/ui/inventory_ui_test.go` (depende de T002; `plan.md` Project Structure)
- [X] T007 [US1] Atualizar `internal/ui/details_monitoring.go` para exibir **Host CPU** (`<pct>% of host · <eq> CPUs`, com sufixo `(partial)` quando aplicável), **Host memory** (IEC com sufixo `(estimated)`/`(partial)` quando aplicável), manter a grade visível com campos do host quando `Status == MonitorUnsupportedOS` (convidado em execução não-Linux) e mostrar `HostConsumption.Limitation` quando presente, preservando a altura fixa da `019` (`contracts/ui.md` seção 1; spec FR-003–FR-008, FR-014)
- [X] T008 [US1] Integrar a leitura periódica de processos no host para a instância selecionada em `internal/ui/monitoring_loop.go` (executando para qualquer instância `Running` com **Instance monitoring** habilitado, inclusive não-Linux, sem invocar `limactl shell`) e atualizar `internal/ui/window.go` (`data-model.md` seção 2; `research.md` R4; spec FR-006–FR-008)

**Checkpoint**: User Story 1 (MVP) funcional e testável na aba **Monitoring**.

---

## Phase 4: User Story 2 - View Aggregated Instance Consumption in Host Resources Overview (Priority: P2)

**Goal**: Coletar e exibir em **Resources → Instances summary** (quando **Host monitoring** estiver habilitado) o consumo agregado efetivo das instâncias em execução no host (**Instances host CPU**, **Instances host memory**, **Measured instances**) separado de *Allocated*, sinalizando `Partial` quando alguma VM em execução não possuir medição completa.

**Independent Test**: Com **Host monitoring** habilitado, validar o diálogo **Resources** com 0 instâncias em execução, com múltiplas instâncias exatas e com mistura de instância exata + indisponível/parcial, confirmando marcação `Partial` e separação clara entre recursos configurados e consumidos.

### Implementation for User Story 2

- [X] T009 [US2] Estender `collectHostOnce` em `internal/ui/monitoring_loop.go` para coletar em uma única chamada local `ReadHostProcesses` as instâncias `Running` do inventário atual quando **Host monitoring** estiver habilitado (sem invocar `limactl shell`) e repassar para `MonitorState.RecordHostProcesses` (`research.md` R4; spec FR-009–FR-011, NFR-002)
- [X] T010 [US2] Atualizar `internal/ui/resources_dialog.go` (e `allocationSummary` em `internal/ui/monitoring_loop.go`) para exibir na 2ª linha de **Instances summary** os campos **Instances host CPU**, **Instances host memory** e **Measured instances**, distinguindo `Disabled`, `0 running`, `Not available`, `Partial`/`Estimated` e exibindo a nota de limitação quando houver (`contracts/ui.md` seção 2; spec FR-003, FR-004, FR-009, FR-010)

**Checkpoint**: User Stories 1 e 2 funcionais de forma independente e integrada.

---

## Phase 5: User Story 3 - Inspect Instance Host Consumption History Charts (Priority: P3)

**Goal**: Tornar **Host CPU ↗** e **Host memory ↗** acionáveis por clique e teclado na aba **Monitoring**, abrindo o diálogo de gráfico temporal com suporte a escala IEC bytes (`chartUnitBytes`), atualização ao vivo, lacunas sem interpolação, aviso de precisão e histórico pós-desligamento, com cobertura completa de UI e `-race`.

**Independent Test**: Acionar **Host CPU ↗** e **Host memory ↗** na aba **Monitoring** por clique e teclado, conferir gráfico com escala IEC bytes e `% of host`, aviso quando `Partial`/`Estimated`, histórico retido após desligar a instância, retorno de foco em `Esc`/`Close` e encaixe em `800 × 600` e `1024 × 768` claro/escuro.

### Tests for User Story 3 ⚠️

- [X] T011 [P] [US3] Escrever testes de UI abrangentes em `internal/ui/monitoring_host_ui_test.go` cobrindo: **Host CPU** (`% of host · X CPUs`) e **Host memory** (PSS vs RSS `Estimated` vs `Partial` vs `Unavailable`) na aba **Monitoring** para convidados Linux e não-Linux em execução, limpeza imediata em `Stopped`, agregado em **Resources** (0 em execução, completo, `Partial` com lista mista e `Disabled`), gráficos **Host CPU ↗** e **Host memory ↗** (abertura por clique/teclado, escala IEC bytes, lacunas, histórico pós-desligamento, retorno de foco) e encaixe em `800 × 600` e `1024 × 768` claro/escuro (`contracts/ui.md`; spec FR-001–FR-014, SC-001–SC-005)
- [X] T012 [P] [US3] Estender `internal/ui/monitoring_race_test.go` para exercitar concorrentemente (`-race`) a coleta de processos no host (instância selecionada e agregado) junto a trocas de seleção, alteração de timing e `window.Close()` (`spec` NFR-002, NFR-003)

### Implementation for User Story 3

- [X] T013 [P] [US3] Adicionar `chartUnitBytes` (auto-escalado com `FormatIECBytes`) em `internal/ui/chart_widget.go` e suporte a `ChartInstanceHostCPU` / `ChartInstanceHostMemory` (com aviso de precisão quando `Partial`/`Estimated`) em `internal/ui/chart_dialog.go` (`contracts/ui.md` seção 3; spec FR-012, FR-013)
- [X] T014 [US3] Substituir os rótulos estáticos `Host CPU` e `Host memory` por `metricTrigger` clicáveis e acessíveis por teclado em `internal/ui/details_monitoring.go` (garantindo que os testes de T011 e T012 passem) (depende de T007, T011, T012, T013; `contracts/ui.md` seções 1 e 3; spec FR-013, FR-014)

**Checkpoint**: Todas as histórias de usuário (US1, US2 e US3) implementadas e verificadas.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Atualizar documentação do produto, nota de aprendizado e aprovar todos os quality gates do projeto.

- [X] T015 [P] Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/024-instance-host-consumption.md` (Princípio IX; `plan.md` Project Structure)
- [X] T016 Executar `make check` e `make verify` (incluindo `gofmt`, `go vet` Linux/`darwin`/`windows`, `golangci-lint`, testes com `-race`, integração em Lima `2.0.0` e `2.3.0`, `govulncheck` e quality gate do SonarQube com cobertura >= 80% no código novo e `0` apontamentos abertos) e registrar o resultado em `specs/024-instance-host-consumption/validation.md` (spec SC-006)

---

## Dependencies & Execution Order

- **Phase 1 (`internal/platform`)**: T001 → T002.
- **Phase 2 (`internal/inventory`)**: T003 → T004 → T005.
- **Phase 3 (US1 — P1 MVP)**: depende de T002 e T005 (T006 → T007 → T008).
- **Phase 4 (US2 — P2)**: depende de T006 (T009 → T010).
- **Phase 5 (US3 — P3)**: T011, T012 e T013 em paralelo após T008/T010 → T014.
- **Phase 6 (Polish & Quality Gates)**: T015 → T016.

---

## Notes

- Manter complexidade cognitiva `<= 15` por função (código e testes) para aprovar o SonarQube de primeira (`go:S3776`), evitando também funções com mais de 7 parâmetros (`go:S107`) e funções vazias sem comentário (`go:S1186`).
- Não commitar nem fazer push sem pedido explícito do responsável; integração somente na branch `dev` após `make verify` aprovado.
