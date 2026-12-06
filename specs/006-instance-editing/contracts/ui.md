# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos em inglês. Complementa os contratos das funcionalidades anteriores.

## Edit Button

No quadro de detalhes, à direita de **Directory**, **Edit** fica imediatamente à esquerda de **CLI**.
Os dois têm a mesma largura. O botão **CLI** abre o diálogo "CLI commands for <name>".

**Edit** é habilitado conforme `inventory.CheckAction(..., lima.ActionEdit)`. Quando indisponível,
o motivo aparece em **Instance information**.

> A [funcionalidade 008](../../008-instance-console/contracts/ui.md) move "Edit" para a barra
> superior de ações (somente ícone), entre o cadeado de proteção e "Delete".
> A [funcionalidade 011](../../011-instance-rename/contracts/ui.md) acrescenta o campo "Name" no
> topo do diálogo "Edit instance" (desabilitado em instâncias protegidas) para renomear via
> `limactl rename`.

## Edit Instance Dialog

Título "Edit instance <nome>". De cima para baixo:

| Element | Text | Behaviour |
|---|---|---|
| Recursos | "CPUs (1 to N)", "Memory GiB (1 to N)", "Disk GiB (M or more)" | Preenchidos com os valores atuais; motivo abaixo quando inválido |
| Aviso de disco | "The disk can only grow." | Sempre; e "The disk is larger than the free space (N GiB)." quando exceder o livre |
| Compartilhamento | "Share my home folder with the instance (read-only)" | Reflete o estado atual; desabilitado se `MountsKnown` falso ou pasta pessoal insegura |
| Aviso de pastas | "Changing this replaces the custom folders currently shared with this instance." | Alerta quando a instância tiver outras pastas e o usuário alterar o compartilhamento |
| Comando | "Equivalent command" e "Copy" | Atualiza conforme os campos; "Make a change above to see the command." quando nada mudou ou "Fix the values above to see the command." quando inválido |
| Botões | "Cancel" e "Save" | "Save" só com tudo válido e alguma alteração; Enter nos campos não salva; Esc cancela |

## Activity and Instance Information

- Atividade: ação "Edit"; em andamento "Editing…"; concluída "Edited".
- **Instance information**: remove a frase sobre usar `limactl edit` no terminal.
