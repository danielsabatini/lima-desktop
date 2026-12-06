# Data Model: Instance Snapshots

**Feature**: [spec.md](spec.md)

Estende `Request` e `Operation` ([001](../001-instance-manager/data-model.md)). Tudo em memória.

## SnapshotRequest (new, `internal/lima`)

| Field | Type | Description | Rule |
|---|---|---|---|
| `SnapshotRequest.Name` | `string` | Instância | MUST satisfazer `lima.ValidateName` |
| `SnapshotRequest.Action` | `Action` | `ActionSnapshotCreate`, `ActionSnapshotApply` ou `ActionSnapshotDelete` | Outra ação é recusada |
| `SnapshotRequest.Tag` | `string` | Nome do snapshot | Criação: `ValidateSnapshotName`. Aplicar/excluir: não vazio, sem caracteres de controle e não só dígitos |

## Snapshot List

`[]string`, na ordem informada pelo Lima, com repetições preservadas; linhas vazias ignoradas.

## Operation & Request (extension)

| Field | Type | Description | Rule |
|---|---|---|---|
| `Request.Snapshot` | `string` | Nome do snapshot da operação | Obrigatório nas três ações |
| `Operation.Snapshot` | `string` | Exibido na **Activity** e no log | — |
| `Request.Snapshots` | `SnapshotListFunc` | Lista os nomes, antes (revalidação) e depois (confirmação) | Confirmação: criar exige presente; excluir, ausente; aplicar não confirma |

Regras:

- **Disponibilidade** (`ActionSnapshots`, `ActionSnapshotCreate`): `Stopped`, ambiente pronto, nome
  válido, versão atendida, sem operação ativa. `ActionSnapshotApply` e `ActionSnapshotDelete` exigem
  também `Protected == false`.
- **Revalidação**: criar exige nome ausente; aplicar e excluir, exatamente uma ocorrência. Falha na
  listagem descarta a operação.
- **Resultado**: criar/excluir sem a evidência esperada termina como `Unconfirmed`.
- **Demora usual**: 3 minutos.

## Snapshot Dialog State (UI)

`Loading` → `Listed` (zero ou mais nomes) ou `Failed` (causa redigida, **Try again**). Em `Failed`,
**Create** fica desabilitado. O diálogo fecha ao confirmar uma ação ou quando o ambiente muda.

## Snapshot Count (revision, UI)

Guardado por nome de instância, na janela, somente enquanto a instância está `Stopped`:

| State | Shown in the field | Button |
|---|---|---|
| ausente (instância não `Stopped`) | `Shown when stopped` | comum |
| lendo | `Reading…` | comum |
| lido com n = 0 | `None` | comum |
| lido com n > 0 | `n` | destacado |
| falha | `Unavailable` | comum |

- A entrada é removida quando a instância deixa de estar `Stopped` ou de existir, e quando uma
  operação de snapshot dela termina; a seleção de uma instância sem entrada inicia a leitura.
- Um resultado só é guardado se a entrada ainda estiver em leitura (leitura obsoleta é descartada).
