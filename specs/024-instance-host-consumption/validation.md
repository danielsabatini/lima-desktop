# Validation: Instance Host Resource Consumption

**Feature**: [spec.md](spec.md)

## Automated Checks

`make verify` aprovado em 2026-12-04: formatação (`gofmt`), `go vet` (Linux, macOS e Windows),
`golangci-lint` (`0 issues`), testes unitários e de UI (com `-race` em `internal/platform`,
`internal/lima`, `internal/inventory`, demais pacotes de concorrência e nos testes concorrentes de
`internal/ui`), testes de integração no Lima **2.0.0** e **2.3.0**, `govulncheck` sem
vulnerabilidades conhecidas e SonarQube **PASSED** (cobertura do código novo **90,4%**, duplicação
**0,25%**, **0** apontamentos abertos).

- Cobertura por pacote no `make verify`:
  - `internal/applog`: `90.9%`
  - `internal/environment`: `87.7%`
  - `internal/inventory`: `93.1%`
  - `internal/lima`: `92.9%`
  - `internal/platform`: `81.1%`
  - `internal/singleinstance`: `79.6%`
  - `internal/ui`: `95.4%` (com `-race` em `TestNewWindowRunsInTheBackground` e
    `TestMonitoringCollectorsLifecycleRace`)
- Testes em `internal/platform/process_metrics_test.go` e `process_metrics_linux_test.go` cobrem
  parsing seguro de `/proc/<pid>/stat` (nomes com espaços e `)`), `smaps_rollup` PSS vs `statm`
  RSS, recusa de symlinks em arquivos PID, rejeição por `boot-session.tmp` divergente, expansão de
  árvore de filhos sem heurística por nome e leitura real no processo corrente.
- Testes concorrentes (`-race`) em `internal/inventory/monitoring_host_processes_test.go` cobrem
  `% of host` + equivalente em CPUs, proteção contra reutilização de PID (`starttime`),
  classificação `Exact`/`Partial`/`Estimated`/`Unavailable`, agregação mista, uso por convidados
  não-Linux e histórico de `ChartInstanceHostCPU` / `ChartInstanceHostMemory`.
- Testes de UI em `internal/ui/monitoring_host_ui_test.go` cobrem aba **Monitoring** (Linux e
  não-Linux em execução + `Stopped`), **Resources** (0 em execução e agregado `Partial`), gráficos
  **Host CPU ↗** e **Host memory ↗** com escala IEC bytes e encaixe em `800 × 600` e `1024 × 768`
  claro/escuro.

## Manual Validation

Pendente: conferência pelo responsável na janela real usando o [roteiro](quickstart.md).
