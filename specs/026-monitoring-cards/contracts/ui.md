# Contract: Monitoring Cards UI

**Feature**: [spec.md](../spec.md)

Textos visíveis em inglês; temas claro e escuro; `800 × 600` e `1024 × 768`. Este contrato substitui as seções de layout da aba **Monitoring** e do diálogo **Resources** em [022](../../022-resource-monitoring/contracts/ui.md), [023](../../023-monitoring-activity-history/contracts/ui.md) e [024](../../024-instance-host-consumption/contracts/ui.md). Os demais itens desses contratos (estados, gráficos, Settings) continuam válidos.

## 1. Components (`internal/ui/monitoring_card.go`)

- **Usage row**: título à esquerda (`metricTrigger` com `›` quando abre gráfico, ou rótulo em negrito), valor em negrito à direita, barra de `6 px` alinhada ao texto e linha de detalhe abaixo (oculta quando vazia).
- **Usage bar**: trilho na cor de separador e preenchimento na cor primária, ou na cor de alerta quando `warn`; valor desconhecido mostra só o trilho.
- **Metric tile**: título (`metricTrigger`) e valor em negrito que quebra linha.
- **Key/value row**: legenda à esquerda e valor em negrito à direita.
- **Card**: moldura arredondada (`frame`) com cabeçalho de ícone, título, subtítulo e estado da coleta (verde em `Updated`, alerta em `Stale`/`Failed`).
- Nenhum contêiner de monitoramento usa espaçamento negativo.

## 2. Instance Details — `Monitoring` Tab

```text
[✓] Enable instance monitoring                Updated 14:00:05   ← fixo
┌ rolagem ─────────────────────────────────────────────────────┐
│ CPU ›                                                  25.0% │
│ ████████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ │
│ 2 vCPUs                                                      │
│ Memory ›                                       1 GiB / 4 GiB │
│ Storage                                       5 GiB / 20 GiB │
│ ──────────────────────────────────────────────────────────── │
│ Disk read ›            Disk write ›                          │
│ 2 MiB/s                1 MiB/s                               │
│ Network RX ›           Network TX ›                          │
│ 8 Mbps                 4 Mbps                                │
│ ──────────────────────────────────────────────────────────── │
│ Uptime                                                 2h 1m │
└──────────────────────────────────────────────────────────────┘
```

- **CPU ›** → `ChartGuestCPU`; **Memory ›** → `ChartGuestMemory`; **Disk read ›** e **Disk write ›** → `ChartGuestStorageIO`; **Network RX ›** e **Network TX ›** → `ChartGuestNetworkIO`.
- **Storage** é o sistema de arquivos raiz do convidado.
- Monitoramento desabilitado: nota `Instance monitoring is disabled…` no lugar das métricas.
- Estados `Not running`, `Starting…`, `Linux guests only`, `Stale` e `Failed`: nota acima das métricas.

## 3. `Resources` Dialog

```text
[✓] Enable host monitoring
┌ 🖥 Host overview                          Updated 14:00:10 ┐
│   Linux · AMD64 · 8 logical CPUs                           │
│ CPU ›                                               25.0%  │
│ Memory ›                                   6 GiB / 16 GiB  │
│ Storage                                  80 GiB / 200 GiB  │
└────────────────────────────────────────────────────────────┘
┌ 🗄 Instances summary                                        ┐
│   4 total · 3 running · 1 stopped                          │
│ Allocated vCPUs           12 / 8 host CPUs · exceeds host  │
│ Allocated memory        24 GiB / 16 GiB host · exceeds host│
│ Instances host CPU         Instances host memory           │
│ Measured instances                          3 / 3 running  │
│ Totals show resources allocated to running instances…      │
└────────────────────────────────────────────────────────────┘
```

- **CPU ›** → `ChartHostCPU`; **Memory ›** → `ChartHostMemory`; **Storage** é o armazenamento do Lima.
- Linhas de detalhe: `<N> logical CPUs`, `<available> available` e `Running instances`.
- Barras de alocação usam a cor de alerta quando `CPUsOvercommitted` ou `MemoryOvercommitted`.
- Taxas de disco e rede do computador não são exibidas.
