# Contract: limactl and Viewer

**Feature**: [../spec.md](../spec.md)

| Use | Arguments | Notes |
|---|---|---|
| Ligar/desligar a tela | `edit --set=.video.display="vnc"` ou `"none"` `-- <name>` | Junto com as demais alterações do **Edit**; também em `rename` |
| Ler a configuração | `list --json` → `config.video.display` | — |
| Driver de vídeo | `shell --start=false --workdir=/ <name> test -d /dev/dri` | 0 = existe; 1 = não existe; outro = desconhecido |
| Sessão | `<dir>/vncdisplay`, `<dir>/vncpassword` | Leitura limitada e validada, sem seguir links |
| Abrir | `remote-viewer <arquivo .vv privado>` | `type=vnc`, `host`, `port`, `password`, `title`, `delete-this-file=1` |

Comando equivalente (CLI commands e **Edit**):
`limactl edit --set '.video.display="vnc"' <name>`;
`remote-viewer vnc://127.0.0.1:<port>` (senha em `~/.lima/<name>/vncpassword`).
