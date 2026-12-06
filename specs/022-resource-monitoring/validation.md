# Validation: Resource Monitoring

**Feature**: [spec.md](spec.md)

## Automated Checks

`make verify` aprovado em 2026-12-03: formatação (`gofmt`), `go vet` (Linux, macOS e Windows),
`golangci-lint` (`0 issues`), testes unitários e de UI (com `-race` em `internal/platform`,
`internal/lima`, `internal/inventory`, demais pacotes de concorrência e nos testes concorrentes de
`internal/ui`), testes de integração no Lima **2.0.0** e **2.3.0**, `govulncheck` sem
vulnerabilidades conhecidas e SonarQube **PASSED** (cobertura do código novo **91,5%**, duplicação
**0,27%**, **0** apontamentos abertos).

- Na primeira execução do SonarQube, foram apontadas 7 ocorrências de complexidade cognitiva acima
  de 15 (`go:S3776`) em `internal/inventory/monitoring.go`, `internal/inventory/monitoring_test.go`,
  `internal/lima/guest_metrics_test.go`, `internal/ui/monitoring_loop.go` e
  `internal/ui/monitoring_ui_test.go`. As funções foram decompostas em auxiliares coesos e os testes
  divididos mantendo 100% das asserções; na execução seguinte o quality gate foi aprovado com 0
  violações.
- Cobertura por pacote no `make verify`:
  - `internal/applog`: `90.9%`
  - `internal/environment`: `87.7%`
  - `internal/inventory`: `94.3%`
  - `internal/lima`: `93.0%`
  - `internal/platform`: `81.7%`
  - `internal/singleinstance`: `79.6%`
  - `internal/ui`: `95.9%` (com `-race` em `TestNewWindowRunsInTheBackground` e
    `TestMonitoringCollectorsLifecycleRace`)
- Testes de contrato em `internal/lima/guest_metrics_test.go` cobrem fixtures anonimizadas Debian e
  Alpine sem swap, coleta parcial, rejeição de montagens não-raiz, remoção de sequências ANSI CSI /
  caracteres de controle e redação da pasta pessoal (`~`).
- Testes de integração em `internal/lima/guest_metrics_integration_test.go` cobrem Lima **2.0.0** e
  **2.3.0**, comprovando que `GuestMetrics` com `--start=false` nunca inicia instâncias desligadas e
  rejeita nomes inválidos antes de invocar `limactl`.

## Manual Validation

Pendente: conferência pelo responsável na janela real usando o [roteiro](quickstart.md).
