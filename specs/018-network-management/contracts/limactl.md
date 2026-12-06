# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos explícitos e separados e nenhum
shell.

## Network Commands (`limactl network`)

| Use | Arguments | Kind | Confirmation |
|---|---|---|---|
| Listar (JSON) | `network list --json` | consulta (timeout de consulta, limite 16 MiB); NDJSON no `stdout` | — |
| Listar (tabela 2.0.0) | `network list` | consulta de fallback somente quando `network list --json` omitir `name` (Lima 2.0.0) | — |
| Criar (somente `user-v2`) | `network create --mode=user-v2 --gateway=<subnet> -- <network>` (ex.: `10.0.0.0/24`; o Lima usa só a sub-rede, research R13) | operação destacada (`Detached: true`) | `<network>` presente em `network list` com `mode == "user-v2"` |
| Excluir | `network delete --force -- <network>` | operação destacada (`Detached: true`); `--force` é obrigatório na CLI do Lima | `<network>` ausente em `network list` |

### JSON Fields Decoded from `limactl network list --json`

No Lima **2.3.0**:

```json
{"name":"bridged","mode":"bridged","interface":"br0"}
{"name":"host","mode":"host","gateway":"192.168.106.1","dhcpEnd":"192.168.106.254","netmask":"255.255.255.0"}
{"name":"shared","mode":"shared","gateway":"192.168.105.1","dhcpEnd":"192.168.105.254","netmask":"255.255.255.0"}
{"name":"user-v2","mode":"user-v2","gateway":"192.168.104.1","netmask":"255.255.255.0"}
```

No Lima **2.0.0** (`name` omitido no JSON; reconciliado com `limactl network list`):

```json
{"mode":"bridged","interface":"en0"}
{"mode":"host","gateway":"192.168.106.1","dhcpEnd":"192.168.106.254","netmask":"255.255.255.0"}
{"mode":"shared","gateway":"192.168.105.1","dhcpEnd":"192.168.105.254","netmask":"255.255.255.0"}
{"mode":"user-v2","gateway":"192.168.104.1","netmask":"255.255.255.0"}
```

Tabela correspondente em `limactl network list` (2.0.0):

```text
NAME       MODE       GATEWAY             INTERFACE
bridged    bridged    -                   en0
host       host       192.168.106.1/24    -
shared     shared     192.168.105.1/24    -
user-v2    user-v2    192.168.104.1/24    -
```

Regras de reconciliação (2.0.0):

1. Cabeçalho tabular deve iniciar por `NAME` e conter `MODE`, `GATEWAY` e `INTERFACE`.
2. A quantidade de linhas de dados na tabela deve ser idêntica à quantidade de objetos JSON.
3. Para cada índice `i`, `table[i].mode == json[i].mode`, o IP de `table[i].gateway` (antes de `/`, ou
   `""` quando `-`) deve coincidir com `json[i].gateway`, e `table[i].interface` (ou `""` quando `-`)
   deve coincidir com `json[i].interface`.
4. Qualquer divergência ou JSON inválido falha toda a leitura (nunca retorna lista parcial).

### Copyable CLI Commands

Gerados somente quando `NetworkRequest.validate() == nil`:

- Criação (`user-v2`): `limactl network create <network> --gateway <subnet>` (ex.: `--gateway 10.0.0.0/24`)
- Exclusão: `limactl network delete --force <network>`

## Instance Networks (`limactl list` & `limactl edit` / `rename`)

### JSON Fields Decoded from `limactl list --json`

Dentro de `config.networks`:

```json
"networks": [
  {
    "lima": "user-v2",
    "macAddress": "52:55:55:ca:5c:e9",
    "interface": "lima0",
    "metric": 100
  }
]
```

Campos adicionais decodificados quando configurados fora da aplicação: `socket`, `vzNAT` (`bool`) e
`vnl` (`socket` e `vnl` são redigidos com `lima.Redactor`).

### `--set` Expressions in `limactl edit` and `limactl rename`

Adicionadas às flags de `EditRequest` somente para as redes `lima:<name>` efetivamente alteradas:

- Para cada rede `n` em `AttachNetworks`:
  - `--set` `.networks = (.networks // []) + [{"lima": "<n>"}]`
- Para cada rede `n` em `DetachNetworks`:
  - `--set` `del(.networks[] | select(.lima == "<n>"))`

Na versão copiável (`EditCommand`), cada expressão `--set` é protegida com `shellQuote(...)`.
