# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Estende o diálogo **Edit instance** de [006](../../006-instance-editing/contracts/ui.md). Textos da
interface em inglês.

## Edit Instance Dialog — Name Field

No topo do formulário de `Edit instance <name>`, acima dos campos de recursos:

| Element | Text / State | Behaviour |
|---|---|---|
| Campo `Name` | Preenchido com o nome atual | Habilitado quando `!instance.Protected`; desabilitado quando `instance.Protected` |
| Motivo de proteção | `"Protected instances cannot be renamed. Use Unprotect first."` | Exibido abaixo do campo `Name` quando `instance.Protected` (aviso) |
| Erro de nome | Mesmas mensagens de `inventory.CheckName` (ou `"Name cannot be empty."`) | Exibido abaixo do campo quando o texto diferir do atual e for inválido, vazio ou já existir |
| Comando equivalente | `limactl rename [<flags>…] <old> <new>` (quando o nome muda) ou `limactl edit <flags>… <old>` (quando o nome não muda) | Atualizado em tempo real, copiável somente quando tudo for válido e houver mudança |
| Botão `Save` | Habilitado apenas com tudo válido e ao menos uma alteração (nome, recurso ou compartilhamento) | Enter nos campos não confirma; Esc cancela |

## Activity and Selection

- Quando o nome muda: ação `"Rename"`, em andamento `"Renaming…"`, concluída `"Renamed"`.
- Quando apenas recursos/compartilhamento mudam: mantém `"Edit"` / `"Editing…"` / `"Edited"`.
- Após `Rename` confirmado, a janela seleciona automaticamente o novo nome se o nome antigo estava
  selecionado e não exibe faixa `"Instance <old> no longer exists"`.
