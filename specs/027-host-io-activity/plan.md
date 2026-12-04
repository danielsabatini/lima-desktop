# Implementation Plan: Host I/O Activity and Simple Monitoring Screens

**Branch**: `027-host-io-activity` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Coletar no Linux os contadores de disco e rede do computador no mesmo ciclo da coleta do host, filtrando discos e interfaces físicos por `/sys` e por nome, calcular taxas com as funções da `023` e exibir a grade 2×2 no cartão **Host overview**. Por decisão do responsável, a UI deixa de ter gráficos (remove os títulos clicáveis, os diálogos de gráfico da `023`/`024` e o campo **History retention**), a aba **Monitoring** dá lugar à tela **Instance monitoring**, aberta por um ícone na barra de ações, e **Resources** passa a mostrar só o cartão **Host overview**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão — sem dependências novas
- **Storage**: somente em memória (`HistoryStore` da `023`)
- **Testing**: parsers e filtros com conteúdos fixos e `/sys` temporário em `internal/platform`; taxas, lacunas e histórico em `internal/inventory`; cartão, gráficos e encaixe em `internal/ui`; `make verify`
- **Target Platform**: Linux AMD64 validado; `darwin` e `windows` compilam com coleta não suportada
- **Project Type**: Aplicação desktop
- **Constraints**: somente leitura, sem root, sem comandos externos, sem novo temporizador

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Leitura de `/proc` e `/sys` pelo usuário corrente; nomes de dispositivos validados; sem comandos | Conforme | Conforme | [research.md](research.md) (R1, R2) |
| II — Simplicity & Additive Evolution | Reusa `ComputeStorageActivity`, `ComputeNetworkActivity` e `metricTile`; remove ~900 linhas de UI de gráficos; zero dependências | Conforme | Conforme | [research.md](research.md) (R3, R4) |
| III — Idiomatic Go | Parsers puros pequenos; filtros injetáveis para teste | Conforme | Conforme | [data-model.md](data-model.md) |
| IV — Native Lima Integration | Não envolve o Lima | Conforme | Conforme | — |
| V — Operational Robustness & Resilience | Lacunas em reinício de contador, troca de dispositivos, relógio regressivo e falha de leitura | Conforme | Conforme | [contracts/collection.md](contracts/collection.md) |
| VI — Quality & Testability | Testes antes do código; `-race`; cobertura >= 80% no código novo; SonarQube `PASSED` | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | `*_linux.go`/`*_other.go`; `800 × 600` e `1024 × 768` claro/escuro; teclado | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `027` aprovada em 2026-12-04 | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos em pt-BR; `README.md`, `CHANGELOG.md` e `docs/learning/027-host-io-activity.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/platform/
├── host_io.go                 # HostDiskCounters, HostNetCounters, parsers e filtros de nome
├── host_io_linux.go           # leitura de /proc e verificação de /sys
├── host_io_test.go            # parsers e filtros
├── host_io_linux_test.go      # /sys temporário e leitura real
├── host_metrics.go            # HostSample estendida
├── host_metrics_linux.go      # ReadHostSample com I/O
└── host_metrics_other.go      # IOSupported = false
internal/inventory/
├── monitoring.go              # HostSample/HostSnapshot estendidas; RecordHost com I/O
└── *_test.go
internal/ui/
├── resources_dialog.go        # só Host overview, com grade 2×2
├── details_monitoring.go      # cartão da instância (cabeçalho, barras, taxas, uptime)
├── instance_monitoring_dialog.go  # tela Instance monitoring
├── actions.go                 # ícone de monitoramento
├── details_tabs.go, details_view.go  # sem a aba Monitoring
├── help_dialog.go             # legenda do ícone
├── monitoring_card.go         # addRateGrid
├── settings_dialog.go         # sem History retention
├── monitoring_loop.go         # sem atualização de gráficos
├── chart_dialog.go, chart_widget.go, chart_trigger.go   # removidos
└── *_test.go
cmd/lima-desktop/main.go       # conversão platform → inventory
```

## Complexity Tracking

Nenhuma violação da constituição.
