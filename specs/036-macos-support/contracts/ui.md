# Contract: User Interface on macOS

Textos da interface em inglês, como no restante da aplicação. Nenhum layout novo: a entrega usa os
componentes existentes (botões de acesso, **Instance information**, opção de tela de **Edit**,
cartões de monitoramento).

## Unavailability Reasons

Exibidos em **Instance information** e na dica do botão correspondente.

| Situation | Text |
|---|---|
| **Console** em `vz` ou `krunkit` | `Serial console is only available for QEMU instances` (texto atual) |
| **Display** em `vz` com tela habilitada | `Shown in the Lima window of this instance. Closing that window stops the instance: use Stop`; no **Overview**, o campo **Display** mostra `Lima window` |
| **Display** em `vz` com tela desabilitada | `Turn on Graphical display in Edit while the instance is stopped` |
| **Display** em `krunkit` | `This instance's driver does not offer a display to Lima Desktop` |
| **Display** de `qemu` com o Compartilhamento de Tela ausente (R8) | `Screen Sharing is not available on this Mac, so the display cannot be opened` |
| Métrica sem equivalente nativo ou cuja leitura falhou | `Not available` no lugar do valor (o mesmo texto das demais telas), nunca zero |

- No Linux, os textos atuais não mudam (FR-018), inclusive `DisplayOffReason` com `(VNC)`.

## Edit → General → Graphical Display

| Driver | Label | Values written |
|---|---|---|
| `qemu` | `Graphical display (VNC)` (atual) | `vnc` / `none` |
| `vz` | `Graphical display` | `vz` / `none` |
| `krunkit` | oculto | — |

## Keyboard Shortcuts

| Platform | Refresh list | Help text |
|---|---|---|
| Linux | `Ctrl+R` | `Ctrl+R` |
| macOS | `Command+R` | `Command+R` |

`Ctrl+]` (sair do console serial) é igual nas duas plataformas.

## Visual Prototype

A entrega não altera layout, hierarquia nem componentes: muda textos, a visibilidade de uma opção
existente e o rótulo de um atalho. Por isso não há protótipo HTML (Princípio VII). Se a
implementação exigir mudança de layout, ela para e volta ao protótipo antes de seguir.
