# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos explícitos e separados e nenhum
shell.

## Disk Commands (`limactl disk`)

| Use | Arguments | Kind | Confirmation |
|---|---|---|---|
| Listar | `disk list --json` | consulta (com timeout de consulta, limite 16 MiB); NDJSON no `stdout` | — |
| Criar | `disk create --size=<N>GiB -- <disk>` | operação destacada (`Detached: true`) | `<disk>` presente em `disk list --json` |
| Redimensionar | `disk resize --size=<N>GiB -- <disk>` | operação destacada (`Detached: true`) | `size >= N GiB` em `disk list --json` |
| Excluir | `disk delete -- <disk>` | operação destacada (`Detached: true`); **nunca** `--force` | `<disk>` ausente em `disk list --json` |
| Destravar | `disk unlock -- <disk>` | operação destacada (`Detached: true`) | `instance == ""` em `disk list --json` |

### JSON Fields Decoded from `limactl disk list --json`

```json
{
  "name": "data1",
  "size": 1073741824,
  "format": "qcow2",
  "dir": "/home/user/.lima/_disks/data1",
  "instance": "",
  "instanceDir": "",
  "mountPoint": "/mnt/lima-data1"
}
```

- `dir` e `instanceDir` são redigidos com `lima.Redactor` antes de sair de `internal/lima`.
- Linha sem `name` ou com JSON inválido falha toda a leitura (nunca retorna lista parcial).

### Copyable CLI Commands

Mesmos comandos sem `--` (somente gerados quando `lima.ValidateName(name) == nil` e tamanho válido):

- `limactl disk create <disk> --size <N>GiB`
- `limactl disk resize <disk> --size <N>GiB`
- `limactl disk delete <disk>`
- `limactl disk unlock <disk>`

## Instance Additional Disks (`limactl list` & `limactl edit` / `rename`)

### JSON Fields Decoded from `limactl list --json`

Dentro de `config.additionalDisks`:

```json
"additionalDisks": [
  {
    "name": "data1",
    "mountPoint": "/mnt/lima-data1"
  }
]
```

### `--set` Expressions in `limactl edit` and `limactl rename`

Adicionadas às flags existentes de `EditRequest` somente para os discos efetivamente alterados:

- Para cada disco `d` em `AttachDisks`:
  - `--set` `.additionalDisks = (.additionalDisks // []) + [{"name": "<d>"}]`
- Para cada disco `d` em `DetachDisks`:
  - `--set` `del(.additionalDisks[] | select(. == "<d>" or .name == "<d>"))`

Na versão copiável para o usuário (`EditCommand`), cada expressão `--set` é protegida com
`shellQuote(...)`.
