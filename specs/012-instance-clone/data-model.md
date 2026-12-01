# Data Model: Instance Clone

**Feature**: [spec.md](spec.md)

Estende `Operation` e `Request` ([001](../001-instance-manager/data-model.md),
[011](../011-instance-rename/data-model.md)). Tudo em memória.

## CloneRequest (new, `internal/lima`)

| Field | Type | Description | Rule |
|---|---|---|---|
| `Name` | `string` | Nome da origem | MUST satisfazer `lima.ValidateName` |
| `NewName` | `string` | Nome da cópia | MUST satisfazer `lima.ValidateName` e MUST ser diferente de `Name` |

## Operation & Request (extension)

| Field | Type | Description | Rule |
|---|---|---|---|
| `Request.TargetName` | `string` | Nome da cópia em `ActionClone` | MUST estar preenchido; não pode existir na listagem pré-execução nem ter operação ativa |
| `Operation.TargetName` | `string` | Nome da cópia associado à operação `Clone` | Usado pela UI para selecionar a cópia e encadear `Start` |

Regras de `ActionClone`:

- **Disponibilidade**: `Stopped`, ambiente pronto, nome válido, versão atendida e nenhuma operação
  ativa em `Name`; `Protected` não impede.
- **Revalidação**: a origem continua elegível e `TargetName` é válido, diferente de `Name` e não
  existe na nova listagem.
- **Confirmação**: a nova listagem contém `Name` e `TargetName`, e a cópia tem CPUs, memória e
  disco iguais aos da origem.
- **Falha**: se a nova listagem mostrar `TargetName`, o resultado sugere excluir a cópia incompleta
  (mesma regra de limpeza da criação).
- **Demora usual**: 3 minutos (`slowStartThreshold`), por depender do tamanho do disco.
- **Settle**: ao terminar, registra o instante para `Name` e `TargetName` (fases anteriores são
  ignoradas).

## Clone Follow-up (extension of `followUp`)

| Field | Type | Description |
|---|---|---|
| `followUps[TargetName].start` | `bool` | Inicia a cópia depois de `Clone` com `StateSucceeded`; descartado em qualquer outro desfecho |

## Clone Dialog State (UI)

| Field | Description | Rule |
|---|---|---|
| Source | Instância selecionada ao abrir | Somente leitura |
| Name | Nome da cópia, sugerido por `SuggestCloneName` | Validado por `CheckName` com a listagem atual e as operações ativas |
| Start after cloning | Caixa, desmarcada | Gera o `followUp` |
| Source size | Bytes do diretório da origem, ou desconhecido | Medido fora da goroutine da interface |
| Space warning | `CloneSpaceWarning(size, host)` | Só aparece com as duas medições conhecidas e tamanho > espaço livre |

## Identity Reset (revision)

| Field | Type | Description | Rule |
|---|---|---|---|
| `CloneRequest.ResetToken` | `string` | Vazio = cópia fiel; preenchido = redefinir a identidade | Quando preenchido: 16 dígitos hexadecimais minúsculos, novo a cada abertura do diálogo |
| `CloneRequest.CopyDir` | `string` | Diretório da cópia, vizinho do diretório da origem | Obrigatório com `ResetToken`: caminho absoluto cujo último elemento é `NewName` |

- **Script**: arquivo embutido no binário; o token substitui o marcador do nome do arquivo de estado.
- **Remoção**: somente `CopyDir/ssh.known_hosts`, somente após `limactl clone` terminar com sucesso e
  somente se `CopyDir` for um diretório real (não um link). Arquivo ausente não é erro. Falha na
  remoção termina a operação como `Failed`, com sugestão de excluir a cópia.
- **Diálogo**: caixa desmarcada; habilitada somente quando `Instance.OS == "Linux"`.
