---

description: "Task list for Resource Monitoring (022)"
---

# Tasks: Resource Monitoring

**Input**: Design documents from `specs/022-resource-monitoring/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/collection.md](contracts/collection.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI da constituição; cada tarefa de teste MUST ser escrita e falhar antes da tarefa de implementação correspondente.

**Organization**: Tarefas organizadas por história de usuário (P1 → P2 → P3) para permitir implementação incremental e validação independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo (arquivos distintos, sem dependência de tarefa incompleta)
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`)
- Todos os caminhos de arquivo são exatos e relativos à raiz do repositório

---

## Phase 1: Setup (Shared Formatting & Test Fixtures)

**Purpose**: Preparar formatadores compartilhados de unidades IEC/percentual/uptime e fixtures anonimizadas para os testes de contrato.

- [X] T001 [P] Adicionar testes unitários para `FormatIECBytes`, `FormatPercent` e `FormatUptime` (incluindo unidades `B`, `KiB`, `MiB`, `GiB`, `TiB`, 1 casa decimal, remoção de `.0` e `Not available`) em `internal/ui/format_test.go` (`contracts/ui.md` seção 5; spec FR-020)
- [X] T002 [P] Criar fixtures anonimizadas de saída do script de métricas do guest Linux (Debian completo e Alpine/BusyBox sem swap) em `internal/lima/testdata/guest/metrics-debian.txt` e `internal/lima/testdata/guest/metrics-alpine-noswap.txt` (`contracts/collection.md` seção 2)
- [X] T003 Implementar `FormatIECBytes`, `FormatPercent` e `FormatUptime` em `internal/ui/format.go` (depende de T001; `contracts/ui.md` seção 5; spec FR-020)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Construir a máquina de estado concorrente de monitoramento (`internal/inventory`) e as preferências validadas (`internal/ui`), pré-requisitos compartilhados por todas as histórias de usuário.

**⚠️ CRITICAL**: Nenhuma tarefa das fases de histórias de usuário pode começar antes da conclusão desta fase.

- [X] T004 [P] Escrever testes unitários e concorrentes (`-race`) em `internal/inventory/monitoring_test.go` cobrindo cálculos puros de CPU % (1ª amostra `Not available`, normalização `[0, 100]`, reset de contadores, regressão de relógio, salto `> 30s`, queda de `uptime`), memória (descontando caches recuperáveis), swap (`SwapKnown` + `SwapTotal == 0` vs indisponível), armazenamento (`Used/(Used+Available)`), `ConsolidatedSummary` (incluindo `Overcommitted`, `Partial` e inventário desconhecido) e transições de `MonitorState` (desabilitado por padrão, troca de seleção, descarte de geração obsoleta, `Start`/`Stop`/`Restart`/`Delete`, `Stale` e `Failed`) (`data-model.md` seção 3; spec FR-006–FR-010, FR-016–FR-019, NFR-004, NFR-009)
- [X] T005 [P] Escrever testes unitários em `internal/ui/monitoring_prefs_test.go` validando o padrão desabilitado, leitura/gravação de `"enabled"`/`"disabled"` e fallback seguro para `false` diante de valores corrompidos ou desconhecidos (`data-model.md` seção 4; spec FR-013, SC-001)
- [X] T006 Implementar `CollectionStatus`, `MetricPercent` (`MetricPercent.Value`, `MetricPercent.Known`), `MemoryUsage` (`MemoryUsage.Total`, `MemoryUsage.Used`, `MemoryUsage.Available`, `MemoryUsage.Percent`, `MemoryUsage.Known`), `SwapUsage` (`SwapUsage.Total`, `SwapUsage.Used`, `SwapUsage.Known`), `StorageUsage` (`StorageUsage.Total`, `StorageUsage.Used`, `StorageUsage.Available`, `StorageUsage.Percent`, `StorageUsage.Known`), `HostSnapshot` (`HostSnapshot.Enabled`, `HostSnapshot.Status`, `HostSnapshot.LogicalCPUs`, `HostSnapshot.LogicalCPUsKnown`, `HostSnapshot.CPUPercent`, `HostSnapshot.Memory`, `HostSnapshot.Storage`, `HostSnapshot.LastUpdated`, `HostSnapshot.Error`), `AllocationSummary` (`AllocationSummary.InstancesKnown`, `AllocationSummary.TotalInstances`, `AllocationSummary.RunningInstances`, `AllocationSummary.StoppedInstances`, `AllocationSummary.RunningCPUs`, `AllocationSummary.RunningCPUsPartial`, `AllocationSummary.RunningMemory`, `AllocationSummary.RunningMemoryPartial`, `AllocationSummary.HostCPUs`, `AllocationSummary.HostCPUsKnown`, `AllocationSummary.HostMemory`, `AllocationSummary.HostMemoryKnown`, `AllocationSummary.CPUsOvercommitted`, `AllocationSummary.MemoryOvercommitted`), `InstanceMonitorSnapshot` (`InstanceMonitorSnapshot.Enabled`, `InstanceMonitorSnapshot.InstanceName`, `InstanceMonitorSnapshot.Status`, `InstanceMonitorSnapshot.CPUPercent`, `InstanceMonitorSnapshot.GuestVCPUs`, `InstanceMonitorSnapshot.GuestVCPUsKnown`, `InstanceMonitorSnapshot.Load`, `InstanceMonitorSnapshot.LoadKnown`, `InstanceMonitorSnapshot.Memory`, `InstanceMonitorSnapshot.Swap`, `InstanceMonitorSnapshot.RootStorage`, `InstanceMonitorSnapshot.HostDiskBytes`, `InstanceMonitorSnapshot.HostDiskKnown`, `InstanceMonitorSnapshot.Kernel`, `InstanceMonitorSnapshot.KernelKnown`, `InstanceMonitorSnapshot.Uptime`, `InstanceMonitorSnapshot.UptimeKnown`, `InstanceMonitorSnapshot.LastUpdated`, `InstanceMonitorSnapshot.Error`) e `MonitorState` com todas as transições em `internal/inventory/monitoring.go` (depende de T004; `data-model.md` seção 3; `research.md` R3, R5)
- [X] T007 Implementar `MonitoringPreferences` (`MonitoringPreferences.HostEnabled`, `MonitoringPreferences.InstanceEnabled`) e helpers validados de `fyne.Preferences` em `internal/ui/monitoring_prefs.go` (depende de T005; `data-model.md` seção 4; `research.md` R6)

**Checkpoint**: Fundação pronta — domínio de monitoramento e preferências validados com `-race`.

---

## Phase 3: User Story 1 - Monitor the Selected Running Linux Instance (Priority: P1) 🎯 MVP

**Goal**: Permitir que o usuário visualize na nova aba **Monitoring** (formato textual compacto, altura fixa) CPU %, vCPUs reconhecidas, load average, memória/swap, disco raiz, kernel, uptime, horário da última coleta e espaço efetivamente ocupado no disco do host para a instância Linux selecionada, com controle rápido de habilitação na própria aba.

**Independent Test**: Com uma instância Linux em execução selecionada, abrir a aba **Monitoring**, confirmar estado inicial `Disabled` sem coleta ativa, habilitar pelo controle rápido da aba, verificar 1ª amostra (CPU `Not available`, demais métricas preenchidas) e 2ª amostra (CPU % normalizada 0–100%), conferir `Host disk used` distinto de `Allocated disk` e validar troca para instância `Stopped` e convidado não-Linux.

### Tests for User Story 1 ⚠️

> **NOTE**: Escrever estes testes ANTES da implementação correspondente e confirmar falha inicial.

- [X] T008 [P] [US1] Escrever testes unitários em `internal/platform/allocated_size_test.go` cobrindo arquivo esparso (*thin*/*sparse*, verificando `st_blocks * 512` menor que tamanho aparente), deduplicação de hardlinks, recusa de symlinks e caminho relativo em `AllocatedDirSize` (`data-model.md` seção 1; `contracts/collection.md` seção 1; spec FR-010)
- [X] T009 [P] [US1] Escrever testes de contrato em `internal/lima/guest_metrics_test.go` usando as fixtures de `internal/lima/testdata/guest/` e casos de coleta parcial, saída corrompida/vazia, validação de nome inválido, argumentos explícitos `--start=false --workdir=/`, limite de saída `64 KiB` e sanitização/redação de escapes ANSI em `Kernel` (`data-model.md` seção 2; `contracts/collection.md` seção 2; spec FR-008, FR-009, FR-011, FR-021)
- [X] T010 [P] [US1] Escrever testes de integração (`//go:build integration`) em `internal/lima/guest_metrics_integration_test.go` cobrindo Lima `2.0.0` e `2.3.0`: `GuestMetrics` com `--start=false` nunca inicia uma instância desligada e rejeita nomes inválidos antes de executar `limactl` (`contracts/collection.md` seção 2; spec FR-008, FR-011, NFR-007)

### Implementation for User Story 1

- [X] T011 [P] [US1] Implementar `AllocatedDirSize` em `internal/platform/allocated_size_unix.go` (`//go:build unix`, somando `st_blocks * 512`, deduplicando `(Dev, Ino)` e ignorando symlinks) e fallback `internal/platform/allocated_size_other.go` (`//go:build !unix`) (depende de T008; `data-model.md` seção 1; `research.md` R4)
- [X] T012 [P] [US1] Implementar `GuestCPUTicks` (`GuestCPUTicks.Total`, `GuestCPUTicks.Idle`), `GuestLoadAverage` (`GuestLoadAverage.One`, `GuestLoadAverage.Five`, `GuestLoadAverage.Fifteen`), `GuestMemorySample` (`GuestMemorySample.Total`, `GuestMemorySample.Available`, `GuestMemorySample.SwapTotal`, `GuestMemorySample.SwapFree`, `GuestMemorySample.SwapKnown`), `GuestStorageSample` (`GuestStorageSample.Total`, `GuestStorageSample.Used`, `GuestStorageSample.Available`), `GuestMetricsSample` (`GuestMetricsSample.CPU`, `GuestMetricsSample.CPUKnown`, `GuestMetricsSample.VCPUs`, `GuestMetricsSample.VCPUsKnown`, `GuestMetricsSample.Load`, `GuestMetricsSample.LoadKnown`, `GuestMetricsSample.Memory`, `GuestMetricsSample.MemoryKnown`, `GuestMetricsSample.RootStorage`, `GuestMetricsSample.RootStorageKnown`, `GuestMetricsSample.Kernel`, `GuestMetricsSample.KernelKnown`, `GuestMetricsSample.UptimeSeconds`, `GuestMetricsSample.UptimeKnown`), `Client.GuestMetrics` e `ParseGuestMetrics` em `internal/lima/guest_metrics.go` (depende de T009, T010; `data-model.md` seção 2; `contracts/collection.md` seção 2; `research.md` R2, R8)
- [X] T013 [US1] Adicionar a 4ª aba `tabMonitoring` (`"Monitoring"`) em `internal/ui/details_tabs.go`, mantendo altura fixa `heightOf{reference: overview}`, navegação por teclado, destaque `tabMark` e preservação da aba selecionada ao trocar de instância (`contracts/ui.md` seção 3; spec FR-003, FR-004)
- [X] T014 [US1] Criar a visão textual compacta da aba **Monitoring** (controle rápido `Enable instance monitoring`, rótulo de estado e grade 3×3 com células selecionáveis preparadas para a `023`, sem duplicar recursos alocados nem campos da `Overview`) em `internal/ui/details_monitoring.go` e integrá-la em `internal/ui/details_view.go` (depende de T003, T006, T013; `contracts/ui.md` seção 3; spec FR-004, FR-005, FR-009, FR-010, FR-014, FR-019, FR-020)
- [X] T015 [US1] Implementar o coletor periódico de instância (5 s, timeout 4 s, somente instância selecionada Linux `Running`, sem sobreposição, cancelável) em `internal/ui/monitoring_loop.go` e integrá-lo em `internal/ui/window.go` e `cmd/lima-desktop/main.go` (injetando `NewGuestMetrics` e `AllocatedDirSize`) (depende de T006, T007, T011, T012, T014; `research.md` R5; spec FR-008, FR-015–FR-018)

**Checkpoint**: User Story 1 (MVP) completamente funcional e testável de forma independente na aba **Monitoring**.

---

## Phase 4: User Story 2 - View Host Resources and Consolidated Allocation Overview (Priority: P2)

**Goal**: Disponibilizar o botão **Resources** na barra superior (ao lado de **Disks** e **Networks**, sempre acessível) abrindo o diálogo modal com recursos do host (CPUs lógicas, CPU %, memória, disco de `LIMA_HOME`, última atualização), resumo consolidado de instâncias/recursos alocados (com suporte a *overcommit*), controle rápido de monitoramento do host e documentação do ícone no **Help**.

**Independent Test**: Com 0 instâncias em execução e depois com instâncias ativas (incluindo *overcommit*), abrir **Resources** pela barra superior, confirmar estado inicial desabilitado do host com resumo consolidado visível, habilitar monitoramento do host pelo controle rápido, conferir métricas do host após 1ª e 2ª coletas, fechar com `Esc` verificando retorno do foco e conferir a legenda no **Help**.

### Tests for User Story 2 ⚠️

- [X] T016 [P] [US2] Escrever testes unitários em `internal/platform/host_metrics_test.go` cobrindo parsers de `/proc/stat` (8 campos sem somar `guest`/`guest_nice` novamente) e `/proc/meminfo` (`MemAvailable` e fallback `MemFree+Buffers+Cached`), além de `ReadHostSample` no Linux (`data-model.md` seção 1; `contracts/collection.md` seção 1; spec FR-006, NFR-008)

### Implementation for User Story 2

- [X] T017 [P] [US2] Implementar `CPUTicks` (`CPUTicks.Total`, `CPUTicks.Idle`), `MemoryStats` (`MemoryStats.Total`, `MemoryStats.Available`), `FilesystemUsage` (`FilesystemUsage.Total`, `FilesystemUsage.Used`, `FilesystemUsage.Available`), `HostSample` (`HostSample.LogicalCPUs`, `HostSample.CPU`, `HostSample.CPUKnown`, `HostSample.Memory`, `HostSample.MemoryKnown`, `HostSample.Storage`, `HostSample.StorageKnown`) e parsers puros em `internal/platform/host_metrics.go`, leitor Linux em `internal/platform/host_metrics_linux.go` (`//go:build linux`) e fallback `!linux` em `internal/platform/host_metrics_other.go` (`//go:build !linux`) (depende de T016; `data-model.md` seção 1; `contracts/collection.md` seção 1; `research.md` R1)
- [X] T018 [P] [US2] Adicionar ícone SVG original `resourcesGlyph` e botão sempre habilitado `bar.resources` no grupo central (`[Disks] [Networks] [Resources]`) em `internal/ui/environment_bar.go` e atualizar a legenda da barra superior em `internal/ui/help_dialog.go` (`contracts/ui.md` seção 1; spec FR-001, FR-005)
- [X] T019 [US2] Criar o diálogo modal **Resources** (`showResources`, controle rápido `Enable host monitoring`, seção `Host resources`, seção `Instances summary` com indicação de *allocated*/*overcommit*/*partial*, atualização ao vivo enquanto aberto, prevenção de abertura duplicada e fechamento por `Esc`/`Close` devolvendo foco a `bar.resources`) em `internal/ui/resources_dialog.go` (depende de T003, T006, T018; `contracts/ui.md` seção 2; spec FR-002, FR-006, FR-007, FR-014, FR-019, FR-020)
- [X] T020 [US2] Adicionar o coletor periódico do host (5 s, timeout 2 s, cancelável, sem sobreposição) em `internal/ui/monitoring_loop.go` e conectá-lo ao diálogo **Resources**, à `environmentBar` e ao `ui.Services` (`ReadHostMetrics`) em `internal/ui/window.go` e `cmd/lima-desktop/main.go` (depende de T015, T017, T019; `research.md` R5; spec FR-001, FR-002, FR-006, FR-007, FR-015, FR-016)

**Checkpoint**: User Stories 1 e 2 funcionam de forma independente e integrada.

---

## Phase 5: User Story 3 - Configure Monitoring Preferences and Guarantee Clean Lifecycle (Priority: P3)

**Goal**: Adicionar a seção **Monitoring** em **Settings** (mantendo **Troubleshoot** no índice 0), garantir sincronização imediata e persistência das duas preferências entre reinicializações e assegurar acompanhamento completo de ciclo de vida (`Start`, `Stop`, `Restart`, `Delete`, troca de ambiente e encerramento limpo da aplicação) com cobertura de testes de UI e concorrência.

**Independent Test**: Abrir **Settings** confirmando **Troubleshoot** selecionado inicialmente, navegar até **Monitoring**, alternar **Host monitoring** e **Instance monitoring**, verificar sincronização com **Resources** e aba **Monitoring**, reiniciar janela confirmando persistência, simular `Start`/`Stop`/`Restart`/`Delete` e fechamento da janela durante coleta garantindo encerramento limpo sem vazamento nem interferência nas VMs.

### Tests for User Story 3 ⚠️

- [X] T021 [P] [US3] Escrever testes de UI abrangentes em `internal/ui/monitoring_ui_test.go` cobrindo: estado inicial desabilitado com zero coletas (`SC-001`), sincronização bidirecional entre **Settings → Monitoring** e controles rápidos + persistência entre aberturas (`SC-006`), **Troubleshoot** mantido como 1ª seção em **Settings**, 1ª amostra `Not available` e 2ª amostra válida, convidado não-Linux e `Stopped`, troca rápida de instância descartando amostra obsoleta (`SC-004`), `Stale`/`Failed`, diálogo **Resources** com 0 instâncias / Lima indisponível / *overcommit* (`SC-005`), legenda no **Help**, foco após `Esc`/`Close` e encaixe completo em `800 × 600` e `1024 × 768` nos temas claro e escuro (`contracts/ui.md`; spec FR-001–FR-022, SC-001–SC-009)
- [X] T022 [P] [US3] Escrever testes concorrentes (`-race`) do ciclo de vida dos coletores (habilitar/desabilitar durante coleta lenta, troca rápida de seleção, timeout e `window.Close()` aguardando encerramento sem vazamento de goroutines) em `internal/ui/monitoring_race_test.go` e incluir o padrão em `UI_RACE_TESTS` no `Makefile` (spec FR-015–FR-018, NFR-002, NFR-005, NFR-006, SC-008)

### Implementation for User Story 3

- [X] T023 [US3] Adicionar a segunda seção **Monitoring** (preservando **Troubleshoot** como seção inicial no índice 0) em `internal/ui/settings_dialog.go` com os controles independentes **Host monitoring** e **Instance monitoring** sincronizados via `Window` e `MonitoringPreferences` (`contracts/ui.md` seção 4; spec FR-012, FR-013, FR-014, FR-015)
- [X] T024 [US3] Consolidar o acompanhamento de ciclo de vida (`ObserveInstances`, detecção de parada/reinício/exclusão, troca de ambiente, cancelamento ao desabilitar e encerramento limpo em `Window.Close`) em `internal/ui/window.go` e `internal/ui/monitoring_loop.go`, garantindo que todos os testes de T021 e T022 passem (depende de T020, T021, T022, T023; `data-model.md` seção 3; spec FR-015–FR-018, NFR-005, NFR-006)

**Checkpoint**: Todas as histórias de usuário (US1, US2 e US3) implementadas, sincronizadas e verificadas por testes automatizados.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Atualizar documentação do produto, nota de aprendizado e executar todos os quality gates do repositório.

- [X] T025 [P] Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` (registrando as novas responsabilidades em `platform`, `lima`, `inventory`, `ui` e a extensão das preferências persistidas) e criar `docs/learning/022-resource-monitoring.md` (Princípio IX; `plan.md` Project Structure)
- [X] T026 Executar `make check` e `make verify` (incluindo `gofmt`, `go vet` Linux/`darwin`/`windows`, `golangci-lint`, testes com `-race`, integração em Lima `2.0.0` e `2.3.0`, `govulncheck` e quality gate do SonarQube com cobertura >= 80% no código novo), executar o roteiro manual de `specs/022-resource-monitoring/quickstart.md` e registrar o resultado em `specs/022-resource-monitoring/validation.md` (spec SC-010)
  - Nota: a parte manual desta tarefa (roteiro de `quickstart.md`) não teve o resultado registrado; [validation.md](validation.md) registra a conferência manual como pendente e a nota de encerramento separa o que tem evidência (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: sem dependências — pode iniciar imediatamente (T001 e T002 em paralelo → T003).
- **Phase 2 (Foundational)**: depende da conclusão lógica do contrato, bloqueia todas as histórias de usuário (T004 e T005 em paralelo → T006 e T007).
- **Phase 3 (US1 — P1 MVP)**: depende de Phase 1 (T003) e Phase 2 (T006, T007).
- **Phase 4 (US2 — P2)**: depende de Phase 1 (T003) e Phase 2 (T006, T007); T016–T018 podem rodar em paralelo com US1, e T020 integra com `monitoring_loop.go`/`window.go` após T015.
- **Phase 5 (US3 — P3)**: depende de Phase 3 (T015) e Phase 4 (T020) para sincronização completa de **Settings → Monitoring** e testes ponta a ponta.
- **Phase 6 (Polish & Quality Gates)**: depende de Phase 3, Phase 4 e Phase 5 concluídas.

### Parallel Opportunities

- **Phase 1**: T001 (`internal/ui/format_test.go`) e T002 (`internal/lima/testdata/guest/*`).
- **Phase 2**: T004 (`internal/inventory/monitoring_test.go`) e T005 (`internal/ui/monitoring_prefs_test.go`); em seguida T006 e T007 em paralelo.
- **Phase 3 (US1)**: T008 (`internal/platform`), T009 (`internal/lima` unit) e T010 (`internal/lima` integration) em paralelo; em seguida T011 (`internal/platform`) e T012 (`internal/lima`) em paralelo.
- **Phase 4 (US2)**: T016 → T017 (`internal/platform`) em paralelo com T018 (`environment_bar.go` + `help_dialog.go`).
- **Phase 5 (US3)**: T021 (`monitoring_ui_test.go`) e T022 (`monitoring_race_test.go`) em paralelo.

---

## Parallel Example: User Story 1

```text
# 1. Testes em paralelo (arquivos e pacotes distintos):
T008 [P] [US1] internal/platform/allocated_size_test.go
T009 [P] [US1] internal/lima/guest_metrics_test.go
T010 [P] [US1] internal/lima/guest_metrics_integration_test.go

# 2. Implementação de baixo nível em paralelo após os testes falharem:
T011 [P] [US1] internal/platform/allocated_size_unix.go + allocated_size_other.go
T012 [P] [US1] internal/lima/guest_metrics.go
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Concluir Phase 1 (T001–T003) e Phase 2 (T004–T007).
2. Concluir Phase 3 — User Story 1 (T008–T015).
3. Validar a aba **Monitoring** de forma independente antes de avançar para o diálogo do Host.

### Incremental Delivery

1. Phase 1 + Phase 2 → formatação IEC, máquina de estado `MonitorState` e preferências validadas prontas.
2. Phase 3 (US1) → monitoramento textual da instância Linux selecionada na aba **Monitoring** + espaço real no host.
3. Phase 4 (US2) → botão **Resources** na barra superior + diálogo modal do Host e resumo consolidado + legenda no **Help**.
4. Phase 5 (US3) → seção **Monitoring** em **Settings**, sincronização bidirecional, cobertura completa de UI/concorrência e encerramento limpo.
5. Phase 6 → documentação (`README.md`, `CHANGELOG.md`, `docs/architecture.md`, `docs/learning/022-resource-monitoring.md`) e `make verify`.

---

## Notes

- Todo código novo deve cumprir cobertura mínima de 80% no quality gate do SonarQube (Princípio VI).
- Não commitar nem fazer push sem pedido explícito do responsável; integração somente na branch `dev` após `make verify` aprovado.
