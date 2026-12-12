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
| [NFR-005](spec.md) (Cross-Platform & Guest Compatibility) | `go vet` em Linux, macOS e Windows (**Automated Checks** acima; [tasks.md](tasks.md) T024); [tasks.md](tasks.md) T011 (compatibilidade parcial com fixtures sem as novas seções e filtragem de discos e interfaces) e T004 (primeira amostra `Not available`); fixtures Debian e Alpine da [022](../022-resource-monitoring/validation.md). Ubuntu e Fedora: sem evidência registrada |
