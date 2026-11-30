# Data Model: Activity Panel

**Feature**: [spec.md](spec.md)

Complementa o [modelo da funcionalidade 001](../001-instance-manager/data-model.md). Tudo em memória.

## Operation

| Field | Description |
|---|---|
| `ID` | Número sequencial, único na sessão, que identifica o item |

## History

| Rule | Description |
|---|---|
| Ordem | Da mais recente para a mais antiga, pela criação |
| Limite | 50 itens; ao exceder, sai o concluído mais antigo |
| Ativas | Nunca removidas |
| Instância excluída | Os itens continuam |
