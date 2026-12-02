# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos da interface em inglês. Sem tooltips.

## Details Action Bar

| Element | State | Behaviour |
|---|---|---|
| Botão de ícone **Snapshots** (câmera), entre **Clone** e **Delete** | Habilitado pela regra de `ActionSnapshots` | Abre o diálogo; indisponível, o motivo aparece em **Instance information** |

## Snapshots Dialog

Título: `Snapshots of <instance>`.

| Element | Text / State | Behaviour |
|---|---|---|
| Nota | `"Snapshots are experimental in Lima. They are kept inside the instance disk and are not a backup."` | Sempre visível |
| Campo `New snapshot` e botão `Create` | Vazio | Valida em tempo real; Enter não cria |
| Erro de nome | `"Use letters and numbers, separated by single dots, hyphens or underscores, with at least one letter (64 at most)."` ou `"A snapshot named <name> already exists."` | Abaixo do campo |
| Comando equivalente | `limactl snapshot create --tag=<name> <instance>` ou `"Type a name to see the command."` | Com botão de copiar |
| Lista | Uma linha por nome, com botões `Apply` e `Delete`; `"No snapshots yet."`; `"Reading snapshots…"` | Rola dentro do diálogo |
| Falha | Causa redigida e `Try again` | Sem ações |
| Instância protegida | `"The instance is protected: Apply and Delete need Unprotect first."` | `Apply` e `Delete` desabilitados |
| Nome repetido ou só com dígitos | `"Lima cannot tell this snapshot apart safely."` na linha | `Apply` e `Delete` desabilitados |
| Botão `Close` | — | `Esc` fecha |

## Confirmations

| Action | Title | Message | Buttons |
|---|---|---|---|
| Apply | `Apply snapshot <name>` | `"The disk of <instance> goes back to this snapshot. Changes made after it are lost."` e o comando | `Cancel` (foco), `Apply` (perigo) |
| Delete | `Delete snapshot <name>` | `"The snapshot is removed from <instance>. This cannot be undone."` e o comando | `Cancel` (foco), `Delete` (perigo) |

## Activity

| Action | In progress | Done |
|---|---|---|
| `Create snapshot` | `Creating <name>…` | `<name> created` |
| `Apply snapshot` | `Applying <name>…` | `<name> applied` |
| `Delete snapshot` | `Deleting <name>…` | `<name> deleted` |

## Help

A linha das ações de gerenciamento passa a incluir **Snapshots** (câmera).

## Snapshot Indicator (revision)

| Element | State | Behaviour |
|---|---|---|
| Campo `Snapshots` nos detalhes, ao lado de **Directory** | `None`, `<n>`, `Reading…`, `Unavailable` ou `Shown when stopped` | Atualizado pelas leituras de FR-014 |
| Botão **Snapshots** | Importância alta quando `<n>` > 0; comum nos demais casos | Mesma ação de antes |
