# Contract: Activity Metrics, On-Demand History Charts and Timing Settings UI

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

Todos os textos visíveis na interface permanecem em **inglês** (`FR-016`), nos temas claro e escuro e nas resoluções **800 × 600** e **1024 × 768**.

## 1. Units and Formatters (`internal/ui/format.go`)

- **Storage I/O rate (IEC bytes/s, base 1024)**: `FormatByteRate(bytesPerSec float64)`:
  - negativo / NaN / Inf → `Not available`
  - `B/s`, `KiB/s`, `MiB/s`, `GiB/s` (até 1 casa decimal, removendo `.0`).
- **Network I/O rate (decimal SI bits/s, base 1000)**: `FormatBitRate(bitsPerSec float64)`:
  - negativo / NaN / Inf → `Not available`
  - `bps`, `kbps`, `Mbps`, `Gbps` (até 1 casa decimal, removendo `.0`).
- **Network cumulative volume (IEC bytes)**: reutiliza `FormatIECBytes` com rótulo de referência temporal (`since boot`).

## 2. Clickable Metric Triggers (`internal/ui/chart_trigger.go`)

- Controle reutilizável `metricTrigger` (botão compacto de estilo caption/link, navegável por `Tab` e acionável por clique, `Enter` ou `Space`, com indicador visual `↗` que não depende somente de cor).
- **Campos acionáveis na aba `Monitoring`**:
  - `Guest CPU ↗` → abre `ChartGuestCPU`
  - `Guest memory ↗` → abre `ChartGuestMemory`
  - `Storage I/O ↗` → abre `ChartGuestStorageIO`
  - `Network I/O ↗` → abre `ChartGuestNetworkIO`
- **Campos acionáveis no diálogo `Resources`**:
  - `Host CPU ↗` → abre `ChartHostCPU`
  - `Host memory ↗` → abre `ChartHostMemory`

## 3. Extended `Monitoring` Tab (`internal/ui/details_monitoring.go`)

- Preserva rigorosamente a **altura fixa** do quadro de abas (`heightOf{reference: overview}`, `019` FR-008) com `container.NewVScroll` interno.
- Grade textual em 3 colunas (4 linhas, todas as células com valores selecionáveis em negrito):
  - **Row 1**: `Guest CPU ↗`, `Load average`, `Guest memory ↗`
  - **Row 2**: `Swap`, `Root filesystem`, `Storage I/O ↗` (`R: <rate> · W: <rate>` ou `Not available`)
  - **Row 3**: `Network I/O ↗` (`RX: <rate> · TX: <rate>` ou `Not available`), `Network total` (`RX <vol> · TX <vol> (since boot)` ou `Not available`), `Host disk used`
  - **Row 4**: `Kernel`, `Uptime`, `Last updated`
- Quando a instância está `Stopped` (`Not running`) mas possui histórico não expirado (`snap.HasHistory == true`), os triggers de gráfico continuam clicáveis para consultar o histórico recente remanescente da sessão (`FR-009`), exibindo nota indicando histórico anterior ao desligamento.

## 4. On-Demand Time-Series Chart Dialog (`internal/ui/chart_widget.go`, `internal/ui/chart_dialog.go`)

- **Opening / Nesting / Closing**:
  - Diálogo modal dedicado (~`640 × 440`, cabendo em `800 × 600` e `1024 × 768` claro/escuro).
  - Pode abrir diretamente sobre a janela principal (a partir da aba **Monitoring**) ou sobre o diálogo **Resources** (pilha nativa de overlays do Fyne).
  - No máximo 1 diálogo de gráfico aberto por vez (`w.charting != nil`).
  - `Esc` e **Close** fecham apenas o diálogo de gráfico e devolvem o foco ao `metricTrigger` que o abriu (`FR-011`).
  - Fecha automaticamente se a instância exibida for excluída ou o ambiente mudar.
- **Content**:
  1. **Header & Status**: título `<Target> — <Metric>` (ex.: `web — Guest CPU`, `Host — Host CPU`), legenda da janela (`Last <N> min · every <I> s`) e aviso explícito quando exibindo histórico de instância desligada (`Instance is not running — showing retained history before stop.`).
  2. **Chart canvas (`timeSeriesChart`)**:
     - Área de desenho com borda sutil e fundo compatível com tema claro/escuro.
     - Eixo Y com rótulos legíveis (`0%`, `50%`, `100%` para percentuais; `0`, metade e topo arredondado em bytes/s ou bits/s para disco/rede).
     - Eixo X com timestamps reais (`HH:MM:SS`) do início, meio e fim da janela.
     - Segmentos contínuos **somente entre amostras válidas adjacentes** dentro de `maxSampleGap`; períodos sem dados ficam em branco sem interpolação (`FR-008`, `FR-011`).
     - Séries duplas (Storage: `Read` sólido + `Write` tracejado; Network: `RX` sólido + `TX` tracejado) com legenda textual explícita indicando estilo de traço + cor.
     - Quando `< 2` pontos válidos existirem na janela, exibe mensagem explicativa clara (`Collecting samples… At least two samples are needed to plot the chart.` ou indicação de monitoramento desabilitado) sem desenhar linha zerada falsa (`FR-012`).
  3. **Summary row**: valores textuais selecionáveis de `Current` (ou `Not running` / `Not available`), `Min` e `Max` na janela (para ambas as séries nos gráficos duplos).
  4. **Per-vCPU breakdown (somente em `ChartGuestCPU`)**: lista compacta em grade (ex.: `vCPU 0: 18.4%   vCPU 1: 31.2%`) atualizada ao vivo, ou `Not available` quando indisponível ou na 1ª amostra (`FR-005`, `FR-011`).
- **Live Updates**: enquanto `w.charting != nil`, cada coleta do alvo correspondente atualiza o diálogo na goroutine da UI (`NFR-003` — zero custo de desenho quando fechado).

## 5. Extended `Settings → Monitoring` Section (`internal/ui/settings_dialog.go`)

- Mantém **Troubleshoot** no índice 0 e **Monitoring** no índice 1 (`016` SC-001).
- Abaixo dos dois checkboxes existentes (**Host monitoring** e **Instance monitoring**), adiciona o bloco **Collection & history**:
  - Campo **Collection interval (seconds)** — padrão `5`, nota de faixa `Allowed: 2 to 60 seconds`.
  - Campo **History retention (minutes)** — padrão `15`, nota de faixa `Allowed: 5 to 60 minutes`.
  - Botão **Apply** (`newKeyButton`, navegável por teclado) + rótulo de validação/feedback inline (`Saved` ou mensagem clara explicando qual campo está fora da faixa/inválido).
  - Entradas inválidas não alteram a configuração ativa nem salvam preferências (`FR-014`).
  - Entradas válidas aplicam imediatamente (reiniciando coletores ativos com o novo intervalo sem duplicação e aparando o histórico para a nova retenção) e salvam em `fyne.Preferences` (`FR-015`).
