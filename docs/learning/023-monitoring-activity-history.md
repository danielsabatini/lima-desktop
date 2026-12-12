# Monitoring Activity, History Charts and Collection Settings Learning Notes

Conceitos de Go, Linux e Fyne usados na funcionalidade
[023-monitoring-activity-history](../../specs/023-monitoring-activity-history/spec.md), com localização
no código e documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Whole-disk filtering via `/sys/block` | `/proc/diskstats` mistura discos e partições; cruzar com `/sys/block` (excluindo virtuais/empilhados) evita contabilizar I/O duas vezes | `internal/lima/guest_metrics.go` | [Linux `iostats.rst`](https://docs.kernel.org/admin-guide/iostats.html) |

O histórico em memória com lacunas, o widget de gráfico desenhado com `canvas` e a legenda
clicável que abria os gráficos foram retirados em entregas posteriores, nas funcionalidades
[027-host-io-activity](../../specs/027-host-io-activity/spec.md) e
[030-monitoring-cleanup](../../specs/030-monitoring-cleanup/spec.md); o código atual não tem
equivalente.
