# Data Model: Instance Details Tabs

**Feature**: [spec.md](spec.md)

Nenhuma entidade nova. Uma extensão em `lima.AdditionalDisk`:

| Field | Type | Description | Rule |
|---|---|---|---|
| `NotMounted` | `bool` | O YAML anexa o disco com `mount: false` | O valor zero significa montado, o padrão do Lima |

Estado da interface: a aba selecionada (`Overview` ou `Storage`), mantida somente na sessão, com
`Overview` como valor inicial.
