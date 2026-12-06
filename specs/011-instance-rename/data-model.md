# Data Model: Instance Rename

**Feature**: [spec.md](spec.md)

Estende `EditRequest` ([006](../006-instance-editing/data-model.md)) e `Operation`
([001](../001-instance-manager/data-model.md)). Tudo em memória.

## EditRequest (extension)

| Field | Type | Description | Rule |
|---|---|---|---|
| `EditRequest.Name` | `string` | Nome atual da instância | MUST satisfazer `lima.ValidateName` |
| `EditRequest.NewName` | `string` | Novo nome desejado, ou vazio | Quando preenchido: MUST satisfazer `lima.ValidateName` e MUST ser diferente de `Name` |

Ao menos um campo entre `NewName`, `CPUs`, `MemoryGiB`, `DiskGiB` e `ShareHome` deve estar
preenchido.

## Operation & Request (extension)

| Field | Type | Description | Rule |
|---|---|---|---|
| `Request.TargetName` | `string` | Novo nome da instância em `ActionRename` | MUST estar preenchido quando `Action == ActionRename` e não pode existir na listagem pré-execução nem ter outra operação ativa |
| `Operation.TargetName` | `string` | Novo nome associado à operação `Rename` | Usado pela UI para mover a seleção de `InstanceName` para `TargetName` após `StateSucceeded` |

Regras de `ActionRename`:

- Disponibilidade: `Stopped`, ambiente pronto, nome válido, versão atendida, `Protected == false` e
  nenhuma operação ativa em `Name` ou `TargetName`.
- Confirmação: nova listagem não contém mais `Name` e contém `TargetName` com todos os valores
  editados esperados.
- Demora: `slowStopThreshold` (1 minuto), como ações locais.
