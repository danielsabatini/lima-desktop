# Data Model: Settings Dialog

**Feature**: [spec.md](spec.md)

Nenhuma entidade de domínio nova e nenhuma preferência nova. Reutiliza `inventory.Operation` (última
falha), `Services.LogFile` e `Services.Warnings`.

## Settings Section (UI, `internal/ui`)

| Field | Type | Description | Rule |
|---|---|---|---|
| `name` | `string` | Nome exibido na lista de seções | Texto da interface em inglês |
| `content` | função que monta o conteúdo | Conteúdo da seção, montado ao abrir a área | Recebe a ação de fechar a área |

Seções nesta funcionalidade, na ordem: `Troubleshoot`. A primeira vem selecionada ao abrir.
