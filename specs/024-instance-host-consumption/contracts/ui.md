# Contract: Instance Host Consumption UI

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

Todos os textos visíveis na interface permanecem em **inglês** (`FR-014`), respeitando os temas claro e escuro e as dimensões **800 × 600** e **1024 × 768**.

## 1. Extended `Monitoring` Tab (`internal/ui/details_monitoring.go`)

- Mantém formato puramente textual, compacto e **altura fixa** do quadro de abas (`019` FR-008) via `container.NewVScroll`.
- Grade em 3 colunas (5 linhas, mantendo compatibilidade com os testes existentes):
  - **Row 1**: `Guest CPU ↗`, `Load average`, `Guest memory ↗`
  - **Row 2**: `Swap`, `Root filesystem`, `Storage I/O ↗`
  - **Row 3**: `Network I/O ↗`, `Network total`, `Kernel`
  - **Row 4 (Host footprint & consumption)**: `Host CPU ↗`, `Host memory ↗`, `Host disk used`
  - **Row 5**: `Uptime`, `Last updated`, spacer
- **Formatting of `Host CPU` and `Host memory` on the instance**:
  - Quando `Status != MonitorCurrent && Status != MonitorStale` (ex.: `Stopped` -> `Not running`, `Starting` -> `Starting…`, `Disabled` -> `Disabled`): mostra `Not available` (ou `Not running` no status badge), mantendo `Host CPU ↗` e `Host memory ↗` clicáveis para consultar histórico retido quando `HasHistory == true`.
  - Quando em execução (`Linux` ou não-Linux!) com `Instance monitoring` habilitado:
    - **Host CPU**: `<pct>% of host · <eq> CPUs` (ex.: `12.5% of host · 1.0 CPUs`), com sufixo ` (partial)` quando `Accuracy == AccuracyPartial`, ou `Not available` na 1ª amostra / indisponível.
    - **Host memory**: `<IEC size>` (ex.: `1.2 GiB`), com sufixo ` (estimated)` quando `Accuracy == AccuracyEstimated` ou ` (partial)` quando `Accuracy == AccuracyPartial`, ou `Not available` quando indisponível.
  - **Limitation notice**: quando `HostConsumption.Limitation != ""` e `Enabled == true` em instância em execução, exibe a explicação na linha de aviso (`v.notice`) sem ocultar as demais métricas disponíveis.
- **Non-Linux running guests**: quando `MonitorUnsupportedOS` (`Linux guests only`) e a instância está `Running` com **Instance monitoring** habilitado, a grade permanece visível exibindo `Not available` nos campos do guest e os valores reais de `Host CPU`, `Host memory` e `Host disk used`!

## 2. Extended `Resources` Dialog (`internal/ui/resources_dialog.go`)

- Seção **Instances summary** passa a exibir 2 linhas em grade de 3 colunas:
  - **Row 1 (Allocated — unchanged)**: `Instances`, `Allocated vCPUs (running)`, `Allocated memory (running)`
  - **Row 2 (Effective host consumption)**:
    - `Instances host CPU`:
      - Se **Host monitoring** estiver desabilitado: `Disabled`
      - Se `RunningCount == 0`: `0.0% of host · 0.0 CPUs`
      - Se `AccuracyUnavailable`: `Not available`
      - Caso válido: `<pct>% of host · <eq> CPUs` + sufixo ` (partial)` ou ` (estimated)` quando aplicável
    - `Instances host memory`:
      - Se **Host monitoring** estiver desabilitado: `Disabled`
      - Se `RunningCount == 0`: `0 B`
      - Se `AccuracyUnavailable`: `Not available`
      - Caso válido: `<IEC size>` + sufixo ` (partial)` ou ` (estimated)` quando aplicável
    - 3ª célula: `Measured instances` (`<Measured> / <Running> running` quando `RunningCount > 0`, ou `0 running`).
  - Nota abaixo da grade: mantém `Totals show resources allocated to running instances, not actual consumption.` e, quando `EffectiveConsumption.Limitation != ""`, exibe nota curta explicando a limitação (`Partial`/`Estimated`/`Unavailable`).

## 3. Extended On-Demand Charts (`internal/ui/chart_widget.go`, `internal/ui/chart_dialog.go`)

- Novo tipo `chartUnitBytes` (auto-escalado em IEC bytes `B`..`TiB` usando `FormatIECBytes`!) para `ChartInstanceHostMemory`!
- Metadados de `describeChartMetric`:
  - `ChartInstanceHostCPU`: título `<name> — Host CPU`, legenda `"Solid line: CPU % of host"`, unidade `chartUnitPercent`.
  - `ChartInstanceHostMemory`: título `<name> — Host memory`, legenda `"Solid line: Host memory (IEC)"`, unidade `chartUnitBytes`.
- Quando `HostConsumption.Accuracy` for `Partial` ou `Estimated` (e o gráfico for de consumo no host), exibe aviso no diálogo informando a classificação e limitação conhecida.
- Suporta fechamento por `Esc` e **Close** devolvendo o foco a `Host CPU ↗` / `Host memory ↗`, lacunas sem interpolação e retenção pós-desligamento (`HistoricalOnly`).
