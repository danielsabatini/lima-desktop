# Data Model: Instance Graphical Display

**Feature**: [spec.md](spec.md)

## Instance (extension, `internal/lima`)

| Field | Type | Description | Rule |
|---|---|---|---|
| `Instance.Display` | `string` | `config.video.display` listado (`none`, `vnc`, outro) | Vazio quando não informado |
| `Instance.DisplayActive` | `bool` | `vncdisplay` e `vncpassword` existem como arquivos regulares | Verificado só quando `Display == "vnc"` |

## EditRequest (extension)

| Field | Type | Description | Rule |
|---|---|---|---|
| `EditRequest.Display` | `string` | `"vnc"`, `"none"` ou vazio (não altera) | Outro valor é recusado |

## DisplaySession (new)

| Field | Type | Rule |
|---|---|---|
| `Host` | `string` | Somente `127.0.0.1` |
| `Port` | `int` | 5900 + número de exibição (0–99) |
| `Password` | `string` | 1–64 caracteres imprimíveis; nunca registrada |

## Guest (extension, `internal/inventory`)

| Field | Type | Description |
|---|---|---|
| `graphics` | desconhecido / sim / não | Resposta de `test -d /dev/dri`, perguntada para instâncias Linux ligadas com VNC |

## ActionDisplay availability

Ambiente pronto, nome válido, versão atendida, instância `Running` e, nesta ordem de motivos:
`Display == "vnc"`, `DisplayActive`, visualizador disponível. Ao contrário do **Console**, não é
oferecido durante **Start**, **Restart** ou **Stop**: a sessão VNC só existe com a instância ligada.
