# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos em inglês. Sem tooltips.

## Frame Tabs

| Element | State | Behaviour |
|---|---|---|
| `Overview`, `Storage` | A atual tem um traço embaixo | `Space`, `Enter` ou clique selecionam |
| `Storage (<n>)` | Quando há `n` > 0 discos adicionais | — |
| Botões `Shell`, `Console`, `Display`, `CLI` | Abaixo do conteúdo, em qualquer aba | Como hoje |

## Overview

Três linhas de três colunas: `Guest OS`, `Architecture`, `Virtualization driver`; `Guest user`,
`SSH`, `Deletion protection`; `Directory` (duas colunas) e `Display` (`VNC`, `None` ou o valor
informado).

## Storage

Duas colunas (discos à esquerda; snapshots e pastas à direita), com rolagem dentro do quadro.

| Section | Content | Empty | Unknown |
|---|---|---|---|
| `Snapshots` | Como na 013 | `None` | `Unavailable` |
| `Additional disks` | Coluna da esquerda; uma linha por disco: nome `\|` caminho no convidado, ou `Not mounted` | `None` | `Not available` |
| `Shared folders` | Uma linha por pasta: caminho e `Read only` ou `Read and write` | `None` | `Not available` |

## Instance Information

Sai a frase `Additional disks: …`. As frases sobre pastas compartilhadas permanecem.
