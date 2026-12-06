# Research: Monitoring Activity, History Charts and Collection Settings

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-03 em `/sys/block`, `/proc/diskstats`, `/proc/net/dev` e `/proc/stat` do Linux AMD64, bem como no código vigente da `022-resource-monitoring` já integrado na `dev` (`internal/lima/guest_metrics.go`, `internal/inventory/monitoring.go`, `internal/ui/details_monitoring.go`, `internal/ui/resources_dialog.go`, `internal/ui/dialogs.go`).

## R1. Single-Command Guest Extension for Disk I/O, Network I/O and Per-vCPU

- **Finding**: A `022` já coleta todas as métricas do guest Linux em uma única invocação `limactl shell --start=false --workdir=/ <name> sh -c <guestMetricsScript>` (evitando múltiplos subprocessos por ciclo).
  - **Per-vCPU**: `grep '^cpu' /proc/stat` já faz parte do script atual e já retorna `cpu0`, `cpu1`, ..., `cpuN`. Nenhuma leitura adicional é necessária no convidado: basta estender `parseGuestStat` para devolver os contadores por vCPU ordenados por índice numérico.
  - **Disk I/O**: `/proc/diskstats` expõe, segundo `Documentation/admin-guide/iostats.rst` do kernel Linux, `fields[2]` (nome do dispositivo), `fields[5]` (setores lidos) e `fields[9]` (setores escritos), sempre em setores de **512 bytes**. Listar `/sys/block` retorna exclusivamente os dispositivos de bloco inteiros (nunca partições como `vda1` ou `nvme0n1p1`).
  - **Network I/O**: `/proc/net/dev` lista cada interface seguida de `:` e 16 contadores (coluna 0 pós-`:` = `rx_bytes`, coluna 8 pós-`:` = `tx_bytes`). Em tráfego acumulado alto, o primeiro número pode vir sem espaço após `:`, exigindo `strings.Cut(line, ":")` antes de `strings.Fields`.
- **Decision**: Acrescentar ao `guestMetricsScript` existente apenas três seções leves com `|| true` (mantendo coleta parcial):
  - `===BLOCK===` (`ls -1 /sys/block 2>/dev/null || true`)
  - `===DISKSTATS===` (`cat /proc/diskstats 2>/dev/null || true`)
  - `===NETDEV===` (`cat /proc/net/dev 2>/dev/null || true`)
  Aumentar `maxGuestMetricsBytes` de `64 KiB` para `128 KiB` para acomodar convidados com muitos dispositivos/interfaces mantendo limite rígido contra saída excessiva.
- **Alternatives considered**: Executar `iostat` ou `ip -s link` (rejeitado: `iostat` exige pacote `sysstat` não instalado por padrão; `ip -s` varia entre iproute2 e BusyBox/Alpine, enquanto `/proc/diskstats` e `/proc/net/dev` são ABI estável do kernel Linux).

## R2. Deduplication Rules for Block Devices and Network Interfaces

- **Finding**:
  - Em `/proc/diskstats`, tanto `nvme0n1`/`vda` quanto suas partições `nvme0n1p1`/`vda1` aparecem com os mesmos setores contabilizados; somar ambos duplicaria a taxa. Além disso, `/sys/block` inclui dispositivos virtuais sem I/O de disco real (`loop*`, `ram*`, `zram*`, `sr*`, `fd*`) e dispositivos empilhados (`dm-*`, `md*`) cujo I/O já é contabilizado no disco físico/virtual subjacente.
  - Em `/proc/net/dev`, além de `lo`, ambientes com Docker/Podman/containerd/libvirt criam pares `veth*`, `docker*`, `br-*`, `cni*`, `virbr*`, `podman*`, `flannel*`, `cali*`, `kube*`, `nerdctl*`, `cilium*`, `lxcbr*`, `incusbr*` e túneis virtuais (`tunl*`, `sit*`, `gre*`, `ip6tnl*`, `dummy*`), cujo tráfego atravessa também a interface principal da VM (`eth0`, `lima0`, `enp*`, `ens*`).
- **Decision**:
  - **Armazenamento**: usar a lista de `/sys/block` (fallback para padrão de disco inteiro `^(vd|sd|hd|xvd)[a-z]+$|^nvme[0-9]+n[0-9]+$|^mmcblk[0-9]+$` quando `===BLOCK===` estiver ausente) e excluir prefixos virtuais/empilhados (`loop`, `ram`, `zram`, `sr`, `fd`, `dm-`, `md`).
  - **Rede**: excluir `lo` e os prefixos de bridges/containers/interfaces virtuais documentados (`veth`, `docker`, `br-`, `virbr`, `cni`, `podman`, `flannel`, `cali`, `kube`, `nerdctl`, `cilium`, `lxcbr`, `incusbr`, `dummy`, `tunl`, `sit`, `ip6tnl`, `gre`). Documentar a regra explicitamente em `contracts/collection.md` e nos comentários de código.
- **Alternatives considered**: Somar todas as interfaces exceto `lo` (rejeitado: duplicaria tráfego de containers em VMs com containerd/Docker, violando FR-004).

## R3. Rate Calculation, Dynamic Interfaces, Counter Resets and Gap Semantics

- **Finding**:
  - Armazenando contadores por nome de dispositivo/interface (`map[string]CounterPair`) em vez de apenas o somatório, é possível detectar com exatidão quando uma interface de rede foi adicionada, removida ou teve seus contadores reiniciados.
  - **Regra de transição segura**: se entre `prev` e `curr` o conjunto de chaves mudou, ou algum contador individual diminuiu (`curr < prev`), ou `gap <= 0`, ou `gap > maxGapForInterval(interval)`, ou o guest reiniciou (`currUptime < prevUptime`), a taxa daquele ciclo é marcada como indisponível (`Known = false`), uma **lacuna explícita** (`gap`) é registrada no histórico e `curr` passa a ser a nova baseline.
  - **Lacuna dinâmica baseada no intervalo configurável**: como o intervalo agora varia de `2 s` a `60 s`, o limite `maxSampleGap` deve ser proporcional ao intervalo: `max(30*time.Second, 3*interval)` — evitando descartar amostras legítimas quando o intervalo for `30 s` ou `60 s`, ao mesmo tempo em que continua detectando suspensão do host ou grandes saltos de relógio.
  - **Unidades**:
    - Disco: `bytesPerSec = float64(deltaBytes) / gap.Seconds()` → formatado em IEC `B/s`, `KiB/s`, `MiB/s`, `GiB/s`.
    - Rede (taxa): `bitsPerSec = float64(deltaBytes) * 8 / gap.Seconds()` → formatado em decimal SI (base 1000) `bps`, `kbps`, `Mbps`, `Gbps`.
    - Rede (acumulado): `totalBytes` somado das interfaces elegíveis atuais → formatado em IEC `B`, `KiB`, `MiB`, `GiB`, `TiB` com indicação de referência temporal (`since boot`).
- **Decision**: Implementar todas as funções de taxa, filtro, reset e per-vCPU como funções puras em `internal/inventory/monitoring_activity.go`, estendendo `MonitorState`.
- **Alternatives considered**: Calcular deltas sobre a soma agregada ignorando troca de interfaces (rejeitado: remover uma interface causaria queda no total ou picos falsos, violando FR-004 e SC-002).

## R4. Bounded In-Memory History Buffer and Stopped Instance Retention

- **Finding**:
  - Com retenção máxima de `60 min` e intervalo mínimo de `2 s`, o pior caso teórico é `3600 / 2 = 1800` amostras por série.
  - Cada ponto (`HistoryPoint{At time.Time, Value float64, Secondary float64, Valid bool}`) ocupa ~40 bytes; 1800 pontos ocupam ~72 KiB por série. Com 2 séries para o host e até 4 séries por instância (mantendo histórico de até `16` instâncias recentes na sessão com limpeza imediata ao excluir), o teto de memória total permanece abaixo de ~5 MiB mesmo no pior caso extremo.
  - Para atender `FR-009` (histórico de instância desligada consultável até expirar pela janela de retenção, enquanto uso atual mostra `Not running`): quando a instância selecionada muda de `Running` para `Stopped`, o `MonitorState` limpa os valores atuais do guest (para nunca exibir uso antigo como atual), registra uma lacuna (`AppendGap`) nas séries daquela instância e preserva as séries em memória até que seus pontos expirem pela janela de retenção (ou até a instância ser excluída).
- **Decision**: Implementar `HistorySeries` e `HistoryStore` em `internal/inventory/monitoring_history.go` com `maxHistoryPoints = 1800`, expiração baseada em `now - retention`, `Trim(now, retention)` acionado imediatamente ao reduzir a retenção, limpeza imediata em `Delete` e marcação explícita de lacunas (`Valid = false`).
- **Alternatives considered**: Ring buffer sem timestamp (rejeitado: não preservaria timestamps reais nem representaria lacunas temporais com fidelidade, contra FR-008).

## R5. Native Fyne Time-Series Chart Without External Dependencies

- **Finding**: O Fyne v2.8.3 já adotado no projeto não possui widget de gráfico embutido, mas oferece `widget.BaseWidget` com `canvas.Rectangle`, `canvas.Line` e `canvas.Text`. Um widget próprio `timeSeriesChart` (~180 linhas) evita adicionar qualquer dependência externa (Princípio II / NFR-004), segue automaticamente as cores do tema claro/escuro (`theme.ColorNamePrimary`, `theme.ColorNameWarning`, `theme.ColorNameForeground`, `theme.ColorNameSeparator`) e permite desenhar:
  - eixos X (timestamps reais início/meio/fim da janela) e Y (0%–100% para percentuais; escala automática limpa `0..max` para disco e rede);
  - segmentos contínuos **somente entre pontos adjacentes válidos** dentro de `maxSampleGap`, interrompendo a curva em lacunas sem interpolar (`FR-008`, `FR-011`);
  - distinção dupla para gráficos de 2 séries (**Storage I/O**: Read vs. Write; **Network I/O**: RX vs. TX) combinando cores distintas do tema, linha sólida (`2 px`) para série primária e linha tracejada (`dashed` via segmentos curtos) para série secundária, mais legenda textual explícita — não dependendo somente de cor (`FR-011`).
  - zero custo quando fechado: o widget só existe enquanto o diálogo modal de gráfico está aberto (`NFR-003`).
- **Decision**: Implementar `timeSeriesChart` em `internal/ui/chart_widget.go` e o diálogo modal `chartDialog` em `internal/ui/chart_dialog.go` sem adicionar nenhuma dependência externa ao `go.mod`.
- **Alternatives considered**: Introduzir `gonum/plot` ou renderização PNG externa (rejeitado: dependência pesada desnecessária, não segue o tema Fyne dinamicamente e aumenta superfície de ataque).

## R6. Clickable Metric Cells and Nested Modal Stack (`Resources` → Chart)

- **Finding**:
  - Na aba **Monitoring**, manteremos a grade textual compacta em altura fixa (`heightOf{reference: overview}`, `019` FR-008), substituindo os títulos estáticos dos campos com gráfico por controles acionáveis por clique e teclado (`keyLink` / `metricActionButton` com rótulo `Guest CPU ↗`, `Guest memory ↗`, `Storage I/O ↗`, `Network I/O ↗`, foco visível e suporte a `Enter`/`Space`, ocupando a mesma altura de linha do caption!). Os novos campos textuais (**Storage I/O** e **Network I/O**) entram na grade preservando o encaixe em `800 × 600` e `1024 × 768` (rolagem interna à aba quando necessário, altura do quadro inalterada).
  - No diálogo **Resources**, `Host CPU ↗` e `Host memory ↗` usam o mesmo controle acionável.
  - Em `internal/ui/dialogs.go`, `showSizedDialog` já preserva e restaura `previousKeys := canvas.OnTypedKey()` ao fechar. Portanto, abrir `chartDialog` sobre `resourcesDialog` funciona com a pilha nativa de overlays do Fyne: basta `showChart` verificar `w.charting != nil` (em vez de bloquear quando `Overlays().Top() != nil`), garantindo no máximo 1 gráfico aberto por vez e que `Esc`/`Close` fecha apenas o gráfico e devolve o foco ao botão dentro de `Resources`!
- **Decision**: Criar `metricChartTrigger` em `internal/ui/chart_trigger.go` (ou em `details_monitoring.go`) e controlar unicidade de `chartDialog` por `w.charting != nil`, fechando-o automaticamente se o ambiente mudar ou a instância exibida for excluída.
- **Alternatives considered**: Fechar `Resources` ao abrir o gráfico do host (rejeitado: pioraria o fluxo do usuário e perderia o retorno de foco ao controle de origem dentro de `Resources`).

## R7. Configurable Interval and Retention Preferences Validation

- **Finding**: `internal/ui/monitoring_prefs.go` já persiste `monitoring.host` e `monitoring.instance` como strings validadas em `fyne.Preferences`. Estender com `monitoring.interval_seconds` (inteiro `2`–`60`, padrão `5`) e `monitoring.retention_minutes` (inteiro `5`–`60`, padrão `15`), usando validação pura `ParseMonitoringInterval` e `ParseMonitoringRetention`, garante:
  - recusa inline de entradas vazias, não numéricas ou fora da faixa em **Settings → Monitoring**;
  - fallback seguro para `5 s` e `15 min` se o valor salvo nas preferências estiver corrompido ou fora da faixa;
  - aplicação imediata em `Window.setMonitoringTiming(interval, retention)`: atualiza `MonitorState`, apara amostras expiradas em todas as séries e reinicia os coletores ativos (somente os que estiverem habilitados, sem duplicar goroutines!).
- **Decision**: Estender `MonitoringPreferences` em `internal/ui/monitoring_prefs.go` e a seção **Monitoring** em `internal/ui/settings_dialog.go` com campos numéricos validados + botão **Apply** (com feedback claro de erro ou confirmação, mantendo `Troubleshoot` no índice 0).
- **Alternatives considered**: Aplicar a cada tecla digitada sem validação explícita (rejeitado: digitar `"15"` passaria por `"1"`, inválido, gerando erros ruidosos ou reinícios repetidos do ticker).
