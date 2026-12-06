# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Nenhum novo subcomando do `limactl` é invocado. Esta funcionalidade estende o consumo da saída JSON
do `limactl watch --json --history` já especificado em `005-long-operations` (disponível a partir do
Lima **2.1.0**).

## Watch Event Fields Decoded (`limactl watch --json --history`)

Dentro de `event.status`:

```json
{
  "instance": "lab-1",
  "event": {
    "time": "2026-12-03T17:55:40.497856988-03:00",
    "status": {
      "running": true,
      "sshLocalPort": 43477,
      "portForward": {
        "type": "forwarding",
        "protocol": "tcp",
        "guestAddr": "0.0.0.0:8080",
        "hostAddr": "127.0.0.1:8080"
      }
    }
  }
}
```

### Accepted `portForward` Values

| Field | Accepted Values | Sanitization |
|---|---|---|
| `type` | `forwarding`, `stopping`, `failed`, `not-forwarding` | Valor desconhecido descarta `portForward` |
| `protocol` | `tcp`, `udp`, `unix` | Valor desconhecido descarta `portForward` |
| `guestAddr` | Não vazio (ex.: `0.0.0.0:8080`, `[::]:5353`, `/run/x.sock`) | `cleanText` + `Redactor` |
| `hostAddr` | Obrigatório em `forwarding`; opcional nos demais | `cleanText` + `Redactor` |
| `error` | Opcional (usado em `failed`) | `cleanText` + `Redactor` |

### Compatibility Across Lima Versions

- **Lima 2.1.0 – 2.3.0**: `limactl watch --json --history` emite `status.portForward` com o mesmo
  schema.
- **Lima 2.0.0**: `limactl watch` não existe; `Window.startWatch` não o executa e a interface exibe
  `Shown from Lima 2.1.0`.
