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

## Closing Note

Nota de encerramento (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)). A
conferência pelo roteiro acima não teve o resultado registrado, e o estado "Pendente" fica como
registro histórico.

- **Com evidência**: testes manuais do monitoramento entregue na `022`, na `023` e na `024`
  encontraram dois defeitos, o checkbox **Enable host monitoring** que não marcava de forma
  confiável e valores sobrepostos (títulos sobre valores, seções sobre separadores). Os defeitos
  estão registrados no **Input** e no **Background** da
  [026-monitoring-cards](../026-monitoring-cards/spec.md) e foram corrigidos nela (commit `9d0d641`,
  [validação](../026-monitoring-cards/validation.md)).
- **Sem evidência registrada**: a execução completa do [roteiro](quickstart.md), seu resultado e a
  data, e a aprovação do responsável para esta entrega.
- Parte do comportamento descrito nesta spec deixou de existir; veja a nota de supersessão em
  [spec.md](spec.md).

## Traceability

Ligação de requisitos e critérios sem rastreamento às tarefas e evidências existentes (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Evidence |
|---|---|
| [NFR-004](spec.md) (Cross-Platform & Driver Compatibility) | [tasks.md](tasks.md) T002 (leitor em `process_metrics_linux.go`, `//go:build linux`, e fallback em `process_metrics_other.go`, `//go:build !linux`) e T016 (`go vet` em `darwin` e `windows`); **Automated Checks** acima (`go vet` em Linux, macOS e Windows). Leitura com uma instância real no driver QEMU e comportamento com `vz` ou drivers externos: sem evidência registrada |
