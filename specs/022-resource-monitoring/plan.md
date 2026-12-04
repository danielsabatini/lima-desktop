# Implementation Plan: Resource Monitoring

**Branch**: `022-resource-monitoring` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Implementar a primeira fatia do **Resource Monitoring** no Lima Desktop de forma somente leitura, local, sem agentes e desabilitada por padrão:
- em `internal/platform`, adicionar leitores Linux para CPU (`/proc/stat`), memória disponível (`/proc/meminfo`), armazenamento do `LIMA_HOME` (`statfs`) e espaço real em blocos do diretório da instância (`st_blocks * 512`), com fallbacks explícitos para `!linux` / `!unix`;
- em `internal/lima`, adicionar `Client.GuestMetrics` usando uma única chamada `limactl shell --start=false --workdir=/ <name> sh -c <script fixo>` com parsing tolerante a coleta parcial, validação estrita e sanitização/redação de entrada não confiável;
- em `internal/inventory`, centralizar toda a lógica pura e concorrente (`MonitorState`, cálculo de CPU % com baseline/reset/salto temporal, memória/swap/disco, resumo consolidado de alocados vs. host, geração contra amostras obsoletas e acompanhamento de ciclo de vida);
- em `internal/ui` e `cmd/lima-desktop`, adicionar o botão **Resources** na barra superior (ao lado de **Disks** e **Networks**) abrindo o diálogo modal do Host + visão consolidada, a 4ª aba **Monitoring** (textual, altura fixa da `019`) nos detalhes da instância, a seção **Monitoring** em **Settings** (estendendo `FR-023` da `002` com preferências validadas e sincronizadas com controles rápidos), a legenda no **Help** e os coletores periódicos de 5 s canceláveis e vinculados ao ciclo de vida da janela.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão do Go (`os`, `syscall`, `runtime`, `strconv`, `strings`, `sync`, `time`, `path/filepath`) — sem dependências novas
- **Storage**: nenhum banco de dados nem persistência de métricas; somente duas preferências booleanas validadas (`monitoring.host`, `monitoring.instance`) em `fyne.Preferences` (padrão desabilitado), estendendo `002` FR-023; o Lima permanece como única fonte da verdade (SSOT) para instâncias e recursos alocados
- **Testing**: `go test -race` em `internal/platform`, `internal/lima`, `internal/inventory` e testes concorrentes de `internal/ui`; fixtures anonimizadas de saída de guest Linux (Debian/Alpine, sem swap, parcial, corrompida, escape ANSI); testes de integração em Lima `2.0.0` e `2.3.0`; testes de UI em `800 × 600` e `1024 × 768` (temas claro e escuro); `make check` e `make verify`
- **Target Platform**: Linux AMD64 validado; pacotes sem Fyne mantidos compatíveis e verificados com `GOOS=darwin` e `GOOS=windows` via `go vet`
- **Project Type**: Aplicação desktop
- **Constraints**: somente leitura; sem agentes nas VMs; sem privilégios administrativos adicionais; monitoramento desabilitado por padrão (zero coletas periódicas até habilitação explícita); coleta do guest exclusivamente para a instância selecionada (Linux e `Running`); uma única chamada `limactl shell --start=false` por ciclo com timeout de 4 s; altura fixa do quadro de abas (`019` FR-008) preservada; encerramento limpo ao fechar a aplicação

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Execução com usuário corrente, sem root; `ValidateName` + argumentos separados sem interpolação shell; limite de saída 64 KiB; sanitização de saída não confiável do guest e redação de caminhos; sem novas dependências | Conforme | Conforme | [research.md](research.md) (R2, R8); [contracts/collection.md](contracts/collection.md) |
| II — Simplicity & Additive Evolution | Fatiada em 3 specs (`022`, `023`, `024`); sem dependências novas; sem novos pacotes; sem banco/daemon/HTTP; reutiliza cartões alocados (`001`), abas (`019`) e `Settings` (`016`); extensão explícita do FR-023 da `002` | Conforme | Conforme | [spec.md](spec.md) (Clarifications); [research.md](research.md) (R1, R6) |
| III — Idiomatic Go | Go 1.27 e Fyne; nomes em inglês; tratamento explícito de erros; sem globais mutáveis nem `init()` com efeitos colaterais; funções pequenas e legíveis | Conforme | Conforme | Project Structure; [data-model.md](data-model.md) |
| IV — Native Lima Integration | Lima permanece SSOT de instâncias e recursos alocados; coleta do guest via CLI oficial `limactl shell --start=false --workdir=/`; nenhum arquivo interno sem contrato do Lima é lido nesta fatia; fechar o app nunca para VMs | Conforme | Conforme | [research.md](research.md) (R2, R4); [contracts/collection.md](contracts/collection.md) |
| V — Operational Robustness & Resilience | Coletores fora da goroutine da UI com `context` e timeout (`2s`/`4s`), sem sobreposição; geração monotônica descarta amostras obsoletas; distinção entre desabilitado, indisponível (`Not available`), `Not running`, `Starting`, `Linux guests only`, `Stale` e `Failed`; funções puras de cálculo e estado; encerramento limpo via `w.cancel`/`w.group` | Conforme | Conforme | [research.md](research.md) (R3, R5); [data-model.md](data-model.md) |
| VI — Quality & Testability | Cálculos e máquina de estado 100% testáveis sem Lima e sem Fyne; `-race` nos pacotes sem UI e testes concorrentes da UI; fixtures anonimizadas; integração em Lima `2.0.0` e `2.3.0`; cobertura >= 80% no código novo; `make verify` | Conforme | Conforme | [contracts/collection.md](contracts/collection.md); [quickstart.md](quickstart.md) |
| VII — UX & Portability | Barra superior, `Resources`, `Settings` (com `Troubleshoot` ainda em 1 clique) e 4 abas em `800 × 600` e `1024 × 768` claro/escuro; navegação por teclado e foco; ícone SVG original; particularidades de SO isoladas em `internal/platform` com build `darwin`/`windows` | Conforme | Conforme | [research.md](research.md) (R1, R4, R7); [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `022-resource-monitoring` aprovada em 2026-12-03; artefatos separados (`spec`, `research`, `data-model`, `contracts`, `quickstart`, `plan`) antes de `tasks` e código | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos Spec Kit em pt-BR com títulos e identificadores em inglês; atualização planejada de `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/022-resource-monitoring.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/platform/
├── host_metrics.go                 # CPUTicks, MemoryStats, FilesystemUsage, HostSample e parsers puros de /proc/stat e /proc/meminfo
├── host_metrics_linux.go           # ReadHostSample (Linux: /proc/stat, /proc/meminfo, statfs)
├── host_metrics_other.go           # ReadHostSample fallback (!linux: *Known = false)
├── host_metrics_test.go            # testes unitários de parsers e leitura no host Linux
├── allocated_size_unix.go          # AllocatedDirSize (Unix: st_blocks * 512, deduplicação de hardlinks, ignora symlinks)
├── allocated_size_other.go         # AllocatedDirSize fallback (!unix: 0, false)
└── allocated_size_test.go          # testes de arquivo esparso (thin), hardlinks, symlinks e caminho relativo

internal/lima/
├── guest_metrics.go                # GuestMetricsSample, Client.GuestMetrics (--start=false) e ParseGuestMetrics (parcial + sanitização)
├── guest_metrics_test.go           # testes de contrato com fixtures anonimizadas (Debian, Alpine, sem swap, parcial, ANSI, inválido)
├── guest_metrics_integration_test.go # testes de integração (2.0.0 e 2.3.0): instância desligada não inicia e nome inválido rejeitado
└── testdata/guest/
    ├── metrics-debian.txt          # saída real anonimizada de convidado Linux completo
    └── metrics-alpine-noswap.txt   # saída real anonimizada formato BusyBox sem swap

internal/inventory/
├── monitoring.go                   # CollectionStatus, HostSnapshot, AllocationSummary, InstanceMonitorSnapshot, MonitorState e cálculos puros
└── monitoring_test.go              # testes com -race: 1ª amostra, normalização 0-100%, reset/reboot/clock jump, geração obsoleta, overcommit, lifecycle

internal/ui/
├── monitoring_prefs.go             # leitura/gravação validada de monitoring.host e monitoring.instance em fyne.Preferences
├── format.go                       # FormatIECBytes, FormatPercent, FormatUptime (extensão do formatador IEC)
├── environment_bar.go              # ícone SVG original resourcesGlyph e botão bar.resources (sempre habilitado)
├── help_dialog.go                  # atualização da legenda da barra superior incluindo Resources
├── resources_dialog.go             # diálogo modal Resources (toggle rápido host, Host resources, Instances summary, live refresh)
├── details_tabs.go                 # 4ª aba tabMonitoring ("Monitoring") mantendo altura fixa
├── details_monitoring.go           # aba Monitoring textual compacta (toggle rápido instância, status, grade 3x3)
├── details_view.go                 # integração da aba Monitoring e repasse do snapshot
├── settings_dialog.go              # segunda seção Monitoring (mantendo Troubleshoot no índice 0)
├── monitoring_loop.go              # coletores independentes de 5s para host e instância selecionada (canceláveis, sem sobreposição)
├── window.go                       # campos de monitoramento em Services/Window, sincronização de toggles, seleção, observação e shutdown limpo
├── monitoring_ui_test.go           # testes de UI: default disabled, sync Settings/quick toggles, persistência, estados, troca de instância, overcommit, 800×600 e 1024×768 claro/escuro
└── monitoring_race_test.go         # teste concorrente (-race) do ciclo start/stop/toggle/close dos coletores

cmd/lima-desktop/
└── main.go                         # injeção de ReadHostMetrics, NewGuestMetrics e AllocatedDirSize em ui.Services

Makefile                            # incluir teste concorrente de monitoramento em UI_RACE_TESTS (se aplicável)
README.md
CHANGELOG.md
docs/architecture.md
docs/learning/022-resource-monitoring.md
```

As dependências permitidas entre pacotes (`docs/architecture.md`) permanecem inalteradas (`ui` continua consumindo `platform` apenas por funções injetadas em `cmd/lima-desktop`).

## Complexity Tracking

Nenhuma violação.
