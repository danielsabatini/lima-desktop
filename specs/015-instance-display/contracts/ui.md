# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

## Edit Instance

| Element | Text / State | Behaviour |
|---|---|---|
| Caixa `Graphical display (VNC)` | Marcada quando `Display == "vnc"` | Mudar gera `--set` no comando; exige reinício para valer |
| Nota | `"Open it with Display while the instance runs. The guest needs a desktop and a graphics driver."` | Sempre visível |
| Nota de outro modo | `"This instance uses another display (<value>). Check the box to use VNC instead."` | Quando `Display` não é `none`, vazio nem `vnc` |

## Display Button

Terceiro botão da barra inferior: `Shell`, `Console`, `Display`, `CLI` (largura igual).

| Situação | Motivo em **Instance information** |
|---|---|
| Não `Running` | `Display: Not available while the instance is <state>` (agrupado como hoje) |
| Sem VNC | `"Turn on Graphical display (VNC) in Edit while the instance is stopped"` |
| VNC sem sessão | `"Restart the instance to start its graphical display"` |
| Sem visualizador | `"Install remote-viewer (package virt-viewer) to open the display"` |

## Notes

- Sem driver de vídeo: `"The guest has no graphics driver: Display shows text only. Use a kernel with
  graphics support (for example, linux-image-amd64 on Debian cloud images)."`
- Com VNC: `"Choose the screen resolution in the display settings of the guest."`

## Activity

Ação `Display`, `Launching viewer…`, `Viewer launched`.
