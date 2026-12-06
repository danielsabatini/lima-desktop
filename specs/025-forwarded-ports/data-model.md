# Data Model: Forwarded Ports

**Feature**: [spec.md](spec.md)

Estende `lima.Event` e adiciona o estado de portas encaminhadas em memória em `internal/inventory`. O
Lima (`limactl watch`) permanece como única fonte da verdade (SSOT).

## PortForwardType & PortForwardEvent (new, `internal/lima`)

Representa `event.status.portForward` decodificado de `limactl watch --json --history`.

```go
type PortForwardType string

const (
    PortForwardForwarding    PortForwardType = "forwarding"
    PortForwardStopping      PortForwardType = "stopping"
    PortForwardFailed        PortForwardType = "failed"
    PortForwardNotForwarding PortForwardType = "not-forwarding"
)

type PortForwardEvent struct {
    Type      PortForwardType
    Protocol  string // "tcp", "udp" ou "unix"
    GuestAddr string // sanitizado e redigido
    HostAddr  string // sanitizado e redigido; obrigatório em forwarding
    Error     string // sanitizado e redigido; usado em failed
}
```

Extensão em `lima.Event`:

| Field | Type | Description |
|---|---|---|
| `PortForward` | `*PortForwardEvent` | Evento de encaminhamento de porta, ou `nil` quando o evento do `watch` não traz `portForward` válido |

Regras de decodificação em `parsePortForward`:
- `Type` MUST ser um dos 4 valores acima; caso contrário retorna `nil`.
- `Protocol` MUST ser `"tcp"`, `"udp"` ou `"unix"`; caso contrário retorna `nil`.
- `GuestAddr` MUST ser não vazio após `cleanText(..., redactor)`.
- Para `PortForwardForwarding`, `HostAddr` MUST ser não vazio após `cleanText(..., redactor)`.
- `Error` é limpo com `cleanText(..., redactor)`.

## ForwardedPort & PortForwards (new, `internal/inventory`)

```go
type ForwardedPort struct {
    Protocol  string // "tcp", "udp" ou "unix"
    GuestPort string // porta numérica (ex.: "8080") ou caminho do socket (ex.: "/run/docker.sock")
    HostAddr  string // ex.: "127.0.0.1:8080", "0.0.0.0:8080" ou "~/sock"
    Failed    bool
    Error     string
}
```

Métodos auxiliares puros em `ForwardedPort`:
- `ExposedBeyondLoopback() bool`: usa `net.SplitHostPort(HostAddr)` e `netip.ParseAddr(host)`; retorna
  `true` quando `!Failed` e o host é um endereço IP válido com `!addr.IsLoopback()` (ex.: `0.0.0.0`,
  `::`, IP da LAN).
- `Loopback() bool`: retorna `true` quando `!Failed` e o host é um endereço IP de loopback
  (`127.0.0.1`, `::1`).

### State Machine (`PortForwards`, `internal/inventory/ports.go`)

Estrutura protegida por `sync.Mutex`, com mapa por nome de instância (`byName map[string]map[portKey]portRecord`), onde `portKey` é `{protocol, guestAddr}`:

| Input (`lima.Event`) | Transition |
|---|---|
| `event.Exiting == true` | Remove todas as entradas de `event.Instance` |
| `event.PortForward == nil` | Sem alteração |
| `Type == PortForwardNotForwarding` | Ignorado |
| `Type == PortForwardForwarding` | Grava `{HostAddr, Failed: false}` em `byName[inst][key]` (idempotente; limpa falha anterior) |
| `Type == PortForwardFailed` | Grava `{HostAddr, Failed: true, Error}` em `byName[inst][key]` |
| `Type == PortForwardStopping` | Remove `key` de `byName[inst]` |
| `Reset()` | Limpa `byName` inteiro |

### Projection (`PortForwards.List(instance string) []ForwardedPort`)

1. Para cada registro ativo ou com falha da instância, extrai `GuestPort`:
   - para `tcp`/`udp`, extrai a porta via `net.SplitHostPort(guestAddr)` (se falhar, usa `guestAddr`);
   - para `unix`, usa `guestAddr` diretamente.
2. Consolida registros que tenham o mesmo `(Protocol, GuestPort, HostAddr, Failed, Error)` (por
   exemplo, `0.0.0.0:5353` e `[::]:5353` → `127.0.0.1:5353` viram uma única entrada).
3. Ordena de forma determinística:
   - ativas antes de falhas;
   - protocolo na ordem `tcp`, `udp`, `unix`;
   - porta numérica crescente (ou ordem lexicográfica para sockets);
   - `HostAddr` crescente.
