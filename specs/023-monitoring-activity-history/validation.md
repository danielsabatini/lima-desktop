# Validation: Monitoring Activity, History Charts and Collection Settings

**Feature**: [spec.md](spec.md)

## Automated Checks

`make verify` aprovado em 2026-12-03: formatação (`gofmt`), `go vet` (Linux, macOS e Windows),
`golangci-lint` (`0 issues`), testes unitários e de UI (com `-race` em `internal/platform`,
`internal/lima`, `internal/inventory`, demais pacotes de concorrência e nos testes concorrentes de
`internal/ui`), testes de integração no Lima **2.0.0** e **2.3.0**, `govulncheck` sem
vulnerabilidades conhecidas e SonarQube **PASSED** (cobertura do código novo **91,2%**, duplicação
**0,26%**, **0** apontamentos abertos).

- Cobertura por pacote no `make verify`:
  - `internal/applog`: `90.9%`
  - `internal/environment`: `87.7%`
  - `internal/inventory`: `93.5%`
  - `internal/lima`: `92.9%`
  - `internal/platform`: `81.7%`
  - `internal/singleinstance`: `79.6%`
  - `internal/ui`: `95.4%` (com `-race` em `TestNewWindowRunsInTheBackground` e
    `TestMonitoringCollectorsLifecycleRace`)
- Testes de contrato em `internal/lima/guest_metrics_test.go` cobrem per-vCPU, exclusão de partições
  e dispositivos virtuais/empilhados (`loop*`, `dm-*`), exclusão de interfaces de rede
  (`lo`, `docker*`, `veth*`, `br-*`, `virbr*`, `cni*`, `podman*`) e contadores colados após `:`.
- Testes concorrentes (`-race`) em `internal/inventory/monitoring_activity_test.go` e
  `monitoring_history_test.go` cobrem cálculo de taxas de disco/rede, adição/remoção de interfaces,
  reset de contadores, teto `1800` pontos por série, lacunas sem interpolação, retenção após
  desligamento e limpeza imediata em exclusão.
- Testes de UI em `internal/ui/chart_widget_test.go` e `monitoring_activity_ui_test.go` cobrem
  exibição de **Storage I/O** / **Network I/O** / **Network total**, acionamento por clique e teclado
  dos 6 gráficos (incluindo sobreposição em **Resources** e detalhamento **Per-vCPU**), validação e
  persistência em **Settings → Monitoring** (`2`–`60 s`, `5`–`60 min`) e encaixe em `800 × 600` e
  `1024 × 768` claro/escuro.

## Manual Validation

Pendente: conferência pelo responsável na janela real usando o [roteiro](quickstart.md).
