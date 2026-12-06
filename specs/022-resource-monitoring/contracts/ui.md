# Contract: Resource Monitoring UI

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

Todos os textos visíveis na interface gráfica são em **inglês** (`FR-005`), respeitando os temas claro e escuro e as dimensões **800 × 600** e **1024 × 768** (`FR-022`).

## 1. Top Bar and Help (`internal/ui/environment_bar.go`, `internal/ui/help_dialog.go`)

- **Group layout**:
  ```text
  [System] [Light] [Dark]  |  [Disks] [Networks] [Resources]  |  [Refresh] [Settings] [Help]
  ```
- **Icon**: SVG original de 24×24 (traço de atividade/pulso desenhado para o projeto, sem material de terceiros), temático (`theme.NewThemedResource`), tamanho `30 × 30` igual aos demais ícones.
- **Availability**: o botão **Resources** permanece **sempre habilitado**, inclusive quando não há instâncias em execução ou o ambiente Lima está indisponível (tela de setup), conforme `FR-001`.
- **Help legend**: atualizar a linha da barra superior em `help_dialog.go` para descrever `Resources (activity pulse)` junto de `Disks` e `Networks`.

## 2. Resources Modal Dialog (`internal/ui/resources_dialog.go`)

- **Opening / Closing**:
  - Diálogo modal sobre a janela principal (`showSizedDialog`, ~`680 × 480`, com conteúdo em `container.NewVScroll`).
  - Previne abertura duplicada (`Overlays().Top() != nil`).
  - Botão **Close** e tecla `Esc` fecham e devolvem o foco ao botão **Resources** da barra superior (`FR-002`).
  - Navegável por teclado.
- **Structure**:
  1. **Quick toggle & status row**: checkbox `Enable host monitoring` (sincronizado com **Settings → Monitoring**) + rótulo de status (`Disabled`, `Collecting…`, `Updated HH:MM:SS`, `Stale (HH:MM:SS)` ou `Failed`).
  2. **Section `Host resources`** (separada das instâncias):
     - Quando desabilitado: nota explicando que o monitoramento do host está desabilitado (`Host monitoring is disabled. Enable it above or in Settings to inspect live host usage.`).
     - Quando habilitado: grade limpa em 3 colunas (caption + valor bold selecionável):
       - **Logical CPUs**: ex. `8` (ou `Not available`)
       - **Host CPU**: ex. `18.4%` (ou `Not available` na 1ª amostra)
       - **Host memory**: ex. `6.2 / 15.6 GiB (39.7%) · 9.4 GiB avail`
       - **Lima storage**: ex. `103.0 / 233.9 GiB (46.1%) · 120.3 GiB avail`
       - **Last updated**: ex. `14:32:05` (ou `Not available`)
     - Quando `Stale` ou `Failed`: exibe a mensagem estruturada do erro sem substituir valores indisponíveis por zero.
  3. **Section `Instances summary`** (visão consolidada, independente do toggle do host quando o inventário estiver disponível):
     - Quando o inventário do Lima está indisponível (setup ou falha de listagem): exibe `Not available` (nunca `0`).
     - Quando disponível:
       - **Instances**: ex. `4 total · 2 running · 2 stopped`
       - **Allocated vCPUs (running)**: ex. `6 / 8 host CPUs` (adiciona `· exceeds host` quando `CPUsOvercommitted`, e `· partial` quando `RunningCPUsPartial`)
       - **Allocated memory (running)**: ex. `12.0 / 15.6 GiB host` (adiciona `· exceeds host` quando `MemoryOvercommitted`, e `· partial` quando `RunningMemoryPartial`)
       - Nota curta: `Totals show resources allocated to running instances, not actual consumption.`
- **Live updates**: enquanto o diálogo **Resources** estiver aberto, novas coletas do host ou atualizações do inventário redesenham os valores na goroutine da UI (`setText` preserva seleções de texto inalteradas).

## 3. Instance Details — `Monitoring` Tab (`internal/ui/details_tabs.go`, `internal/ui/details_monitoring.go`)

- **Tab bar**: `Overview` | `Storage (N)` | `Network (N)` | `Monitoring` (sem número no título).
- **Fixed height**: usa `heightOf{reference: overview}` da `019`, com `container.NewVScroll` interno, garantindo que nada acima de **Instance information** mude de altura ou exija rolagem fora da aba em `800 × 600` e `1024 × 768` (`FR-004`, `FR-022`).
- **Tab selection**: começa em `Overview` ao abrir o app; mantém `Monitoring` selecionada ao trocar de instância na lista; navegável por teclado e destacada pela linha `tabMark` (`FR-003`).
- **No duplication**: não repete `Allocated CPUs/memory/disk` (já nos cartões acima) nem `Guest OS`, `Architecture`, `Virtualization driver` (já em `Overview`).
- **Textual layout (preparado para clique-para-gráfico na `023`)**:
  - **Top bar inside tab**: checkbox `Enable instance monitoring` (sincronizado com **Settings → Monitoring**) + rótulo compacto de estado:
    - `Disabled` — monitoramento de instâncias desabilitado;
    - `Not running` — instância desligada (`Stopped`, `Broken`, etc.);
    - `Starting…` — instância iniciando / aguardando acessibilidade;
    - `Linux guests only` — convidado não-Linux (Windows, FreeBSD ou desconhecido);
    - `Collecting…` — coleta inicial em andamento;
    - `Updated HH:MM:SS` — métricas atuais;
    - `Stale (HH:MM:SS)` — última coleta falhou, exibindo valores anteriores + motivo;
    - `Failed` — falha sem amostra anterior + motivo.
  - **3-column grid (3 rows, células nomeadas caption + bold selectable value)**:
    - **Row 1**:
      - `Guest CPU`: `<pct>% (<N> vCPUs)` (ou `Not available` na 1ª amostra / indisponível)
      - `Load average`: `<1m>, <5m>, <15m>` (ou `Not available`)
      - `Guest memory`: `<used> / <total> (<pct>%) · <avail> avail`
    - **Row 2**:
      - `Swap`: `<used> / <total>` (ou `None` quando confirmado `SwapTotal == 0`, ou `Not available`)
      - `Root filesystem`: `<used> / <total> (<pct>%) · <avail> avail`
      - `Host disk used`: `<size> (excl. additional disks)` (ou `Not available`)
    - **Row 3**:
      - `Kernel`: `<version>` (sanitizado)
      - `Uptime`: `<duration>` (ex.: `2d 4h 15m`, `45m`, `< 1m`)
      - `Last updated`: `HH:MM:SS` (ou `Not available`)
  - Quando a instância está `Disabled`: mostra mensagem curta (`Instance monitoring is disabled. Enable it above or in Settings to collect live usage for the selected instance.`) sem valores falsos.
  - Quando `Not running` ou `Linux guests only` (com monitoramento habilitado): exibe o estado/motivo claro para as métricas do guest e ainda exibe `Host disk used` quando disponível (`FR-010`).

## 4. Settings Dialog — `Monitoring` Section (`internal/ui/settings_dialog.go`)

- **Section list order**:
  1. `Troubleshoot` *(selecionada inicialmente ao abrir **Settings**, preservando `SC-001` da `016`)*
  2. `Monitoring`
- **Section `Monitoring` content**:
  - Título `Monitoring` e breve explicação read-only (coleta local somente leitura, sem agentes, a cada 5 s; instâncias coletam apenas a selecionada).
  - Checkbox `Host monitoring` — descrição: `Collect CPU, memory and Lima storage usage of this computer.` (desabilitado por padrão).
  - Checkbox `Instance monitoring` — descrição: `Collect live CPU, memory, root filesystem and host disk usage for the selected Linux instance.` (desabilitado por padrão).
  - Alterar qualquer checkbox grava imediatamente em `fyne.Preferences` (`monitoring.host` / `monitoring.instance`), inicia ou cancela o coletor correspondente e sincroniza os controles rápidos no diálogo **Resources** e na aba **Monitoring** (`FR-013`, `FR-014`, `FR-015`).

## 5. Units and Formatting (`internal/ui/format.go`)

- Capacidades de memória e armazenamento usam unidades IEC (`B`, `KiB`, `MiB`, `GiB`, `TiB`) com função pura `FormatIECBytes(bytes uint64)` (sempre até 1 casa decimal, removendo `.0` quando inteiro, coerente com `FormatDiskSize`).
- Percentuais formatados com 1 casa decimal (`%.1f%%`, ex.: `24.5%`).
- Duração de uptime formatada de forma legível (`Xd Yh Zm`, `Xh Ym`, `Xm`, `< 1m`).
- Qualquer valor indisponível usa exatamente `Not available`, nunca `0` ou `0%`.
