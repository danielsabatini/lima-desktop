# Contract: Interface Changes

**Feature**: [../spec.md](../spec.md) | **Base**: [../../001-instance-manager/contracts/ui.md](../../001-instance-manager/contracts/ui.md)

Substitui, no contrato da funcionalidade 001, o painel de detalhes e a área de comandos da CLI.
Todo o restante daquele contrato continua válido.

## Details Panel

A faixa "Operation" e os tamanhos de janela foram substituídos pela funcionalidade
[003-activity-panel](../../003-activity-panel/contracts/ui.md).

De cima para baixo:

| Part | Content |
|---|---|
| Header | Nome em destaque; indicador e texto do estado à direita |
| Actions | Start, Stop e Restart à esquerda; Delete à direita; todos com ícone e texto |
| Reasons | Uma linha por motivo, no formato "<ações>: <motivo>" |
| Operation | Progresso ou resultado, como no contrato 001; ausente sem operação |
| Allocated resources | Três blocos: "Allocated CPUs", "Allocated memory" e "Allocated disk" |
| Details | Quadro com "Guest OS", "Architecture", "Virtualization driver", "Deletion protection" e "Directory", e o botão "CLI commands" |
| Problems | "Lima reports a problem:", somente quando houver |

- O espaço entre os blocos é igual ao espaço entre eles e o quadro abaixo.
- Ações juntas em um motivo são escritas como "Start and Delete" ou "Start, Stop and Restart"; quando
  forem todas, "All actions".
- Sem rolagem vertical a partir de 800 × 500, salvo conteúdo adicional (FR-019).

## CLI Commands Dialog

- Título "CLI commands for <name>"; para cada ação, o nome, o comando e "Copy"; botão "Close".
- Esc fecha, e o foco volta ao botão "CLI commands".
- O botão não aparece quando o nome não permite montar um comando seguro.
- Nada é executado.

## Environment Bar

- Resumo no formato "Lima <versão> | <sistema>/<arquitetura> | <diretório>", com o mesmo separador
  das linhas da lista; sem o Lima, "Lima is not available | <sistema>/<arquitetura>".

## Theme Selector

- Na barra do ambiente, um seletor com "System theme", "Light theme" e "Dark theme".
- Preferência `theme` com os valores `system`, `light` e `dark`.

> A [funcionalidade 004](../../004-instance-creation/contracts/ui.md) move os motivos e os problemas
> para a área "Instance information", abaixo dos detalhes.
> A [funcionalidade 006](../../006-instance-editing/contracts/ui.md) encurta o rótulo do botão
> para "CLI", ao lado de "Edit", mantendo "CLI commands for <name>" no diálogo.
> A [funcionalidade 008](../../008-instance-console/contracts/ui.md) usa somente ícones com cores
> semânticas na barra superior de ações (com proteção, "Edit" e "Delete" à esquerda e "Start",
> "Stop" e "Restart" à direita), adota os mesmos ícones compactos (`28 × 28`) com o estado na 2ª
> linha da lista e coloca "Shell", "Console" e "CLI" em linha própria abaixo de "Directory".
> A [funcionalidade 010](../../010-top-bar-and-help/contracts/ui.md) redesenha a barra superior
> com ícone e título "Lima Desktop" à esquerda, três ícones de tema e ícones utilitários
> ("Refresh", "Troubleshoot" com chave inglesa e "Help" com "?") à direita, e move o resumo do
> ambiente para o canto direito do cabeçalho da área "Activity".
