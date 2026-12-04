# Contract: Simple Monitoring Screens UI

**Feature**: [spec.md](../spec.md)

Substitui as seções de layout da aba **Monitoring** e de **Resources** de [026](../../026-monitoring-cards/contracts/ui.md), [022](../../022-resource-monitoring/contracts/ui.md), [023](../../023-monitoring-activity-history/contracts/ui.md) e [024](../../024-instance-host-consumption/contracts/ui.md). Textos visíveis em inglês; temas claro e escuro; `800 × 600` e `1024 × 768`.

## 1. Cards

- Títulos simples, sem `›`, sem clique e sem gráficos.
- **Usage row**: título à esquerda, valor em negrito à direita, barra de uso e linha de detalhe.
- **Rates grid**: legenda pequena e valor em destaque, em 2×2.

## 2. `Resources` (top bar, activity pulse)

```text
[✓] Enable host monitoring
┌ 🖥 Host overview                                           ┐
│   Linux · AMD64 · 8 logical CPUs                           │
│ ────────────────────────────────────────────────────────── │
│ CPU                                                 25.0%  │
│ ████████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░ │
│ 8 logical CPUs                                             │
│ Memory                                     6 GiB / 16 GiB  │
│ Storage                                  80 GiB / 200 GiB  │
│ ────────────────────────────────────────────────────────── │
│ Disk read                   Disk write                     │
│ 12 MiB/s                    4 MiB/s                        │
│ Network RX                  Network TX                     │
│ 16 Mbps                     4 Mbps                         │
└────────────────────────────────────────────────────────────┘
```

- **Storage** é o armazenamento do Lima. A grade de taxas e o separador acima dela aparecem somente quando `HostSnapshot.IOSupported` é verdadeiro.
- Monitoramento desabilitado: nota `Host monitoring is disabled…` no lugar das métricas; falha de coleta: nota de alerta.

## 3. `Instance monitoring` (actions bar, activity pulse)

- Ícone sempre habilitado entre **Snapshots** e **Delete**; abre um diálogo modal; `Esc` e **Close** fecham e devolvem o foco ao ícone.

```text
[✓] Enable instance monitoring
┌ 🗄 web                                            Running ┐
│   Linux · QEMU · 4 vCPUs                                   │
│ ────────────────────────────────────────────────────────── │
│ CPU                                                 25.0%  │
│ Memory                                      1 GiB / 4 GiB  │
│ Storage                                    5 GiB / 20 GiB  │
│ ────────────────────────────────────────────────────────── │
│ Disk read                   Disk write                     │
│ Network RX                  Network TX                     │
│ ────────────────────────────────────────────────────────── │
│ Uptime                                              2h 1m  │
└────────────────────────────────────────────────────────────┘
```

- Estado da instância à direita, verde em `Running`.
- Notas: monitoramento desabilitado, `Guest metrics are unavailable while the instance is not running.`, `Waiting for the instance to finish starting…`, `Guest metrics are supported on Linux instances only.` e erros de coleta.

## 4. Details and Settings

- Abas dos detalhes: **Overview**, **Storage**, **Network**.
- **Settings → Monitoring**: **Host monitoring**, **Instance monitoring** e **Collection interval**, sem **History retention**.
- Ajuda: a legenda da barra de ações inclui `Monitoring (activity pulse)`.
