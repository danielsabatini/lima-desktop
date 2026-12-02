# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos separados e nenhum shell.

| Use | Arguments | Kind |
|---|---|---|
| Listar | `snapshot list --quiet -- <instance>` | consulta, com o prazo das consultas; um nome por linha na saída padrão |
| Criar | `snapshot create --tag=<name> -- <instance>` | operação, sem prazo nem cancelamento |
| Aplicar | `snapshot apply --tag=<name> -- <instance>` | idem |
| Excluir | `snapshot delete --tag=<name> -- <instance>` | idem |

Comando equivalente copiável: o mesmo sem `--`, com `--tag=<name>` protegido para o shell quando
necessário, por exemplo `limactl snapshot create --tag=before-upgrade dev`.
