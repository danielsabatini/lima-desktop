# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos em inglês. Complementa o [contrato visual](../../002-visual-identity/contracts/visual.md).

## New Instance Button

Acima da lista e do aviso "Outdated", na largura da lista, destacado, com o ícone de adicionar.

## New Instance Dialog

Título "New instance". De cima para baixo:

| Element | Text | Behaviour |
|---|---|---|
| Modelo | "Template" | `default` pré-selecionado; a lista é lida ao abrir a aplicação e, se ainda não terminou, "Loading templates…" |
| Falha dos modelos | mensagem única de erro e "Try again" | No lugar do formulário |
| Nome | "Name", exemplo "for example: dev" | Motivo abaixo do campo quando inválido |
| Local | "Location" e `<diretório do Lima>/<nome>` | Somente leitura; `<name>` enquanto não houver nome válido |
| Recursos | "CPUs (1 to N)", "Memory GiB (1 to N)", "Disk GiB (5 or more)" | Em três colunas; motivo abaixo quando inválido |
| Aviso de disco | "The disk is larger than the free space (N GiB)." | Não bloqueia |
| Compartilhamento | "Share my home folder with the instance (read-only)" | Desmarcado; desabilitado, com o motivo, se a pasta não puder ser compartilhada |
| Início | "Start after creating" | Marcado |
| Disco | "The disk grows as it is used." | Abaixo dos recursos |
| Proteção | "Protect the instance against deletion" | Desmarcada, abaixo de "Start after creating"; acrescenta `limactl protect <nome>` ao comando |
| Rede | "Creating may download a system image from the network." | |
| Comando | "Equivalent command" e "Copy" | Acompanha os campos; `<name>` enquanto não houver nome válido; com recursos inválidos, "Fix the values above to see the command."; "Copy" só com tudo válido |
| Botões | "Cancel" e "Create" | "Create" só com tudo válido; Enter nos campos não cria; Escape cancela |

Mensagens: "Use letters and numbers, separated by single dots, hyphens or underscores.",
"An instance named N already exists.", "Another operation is in progress for this name.",
"CPUs must be a whole number from 1 to N." (e equivalentes).

## Activity

Ação "Create"; em andamento "Creating…"; concluída "Created".

### Steps

Cada etapa é uma linha completa da área, com hora de início, instância, ação, marca (concluída,
atual ou com falha), texto e duração. As linhas ficam acima da linha da operação, a mais nova no
topo; a linha da operação continua com o estado e a duração total.

| Situation | Steps | Button |
|---|---|---|
| Em andamento | Visíveis, a atual em negrito | Nenhum ("Show details" se houver aviso) |
| Erro ou aviso | Visíveis, a última marcada como falha no erro | "Show details" |
| Sucesso | Recolhidas | "Show steps" / "Hide steps" |

| Step | Text |
|---|---|
| Arquivo necessário | "Preparing the system image" |
| Download | "Downloading the system image: not in the cache yet" |
| Cache | "Using the system image already downloaded" |
| Outros arquivos | "container tools" no lugar de "system image" para o pacote do containerd |
| Disco | "Preparing the disk" |
| Boot | "Booting the virtual machine" |
| Fase do Lima 2.3.0 | "Step N of M: <descrição>" |
| Fase do Lima 2.0.0 | "Essential step N of M: <descrição>" (ou "Optional", "Final") |
| Agente | "Waiting for the guest agent" |

O resumo, com uma operação em andamento e uma etapa, é "<instância>: <etapa>". A altura inicial da
área mostra três linhas na janela de 1024 × 768 e duas na de 800 × 600 (antes, sempre duas).

## Protection Actions

Nas ações do painel de detalhes, antes de "Delete": "Protect" ou "Unprotect". O cadeado mostra o
estado da instância, e o nome, o que o botão faz: aberto em "Protect" (sem proteção) e fechado em
"Unprotect" (protegida). Em uma instância protegida, o motivo da exclusão indisponível é "Instance
is protected against deletion. Use Unprotect first". Quando as ações não cabem na largura, como na janela mínima, o botão mostra
somente o cadeado. Não aparecem na lista. "Unprotect" confirma com o título "Unprotect instance N?",
o texto "The instance can be deleted after this." e o comando equivalente. Na atividade:
"Protecting…"/"Protected" e "Unprotecting…"/"Unprotected". "CLI commands" inclui os dois comandos.

> A [funcionalidade 008](../../008-instance-console/contracts/ui.md) torna todos os botões da barra
> superior somente ícones em todas as larguras (mantendo o cadeado indicando o estado atual) e
> posiciona "Edit" entre o cadeado e "Delete".

## Instance Information

No painel de detalhes, abaixo do quadro de detalhes, um quadro "Instance information" ocupa o espaço
restante. Mostra informações sobre a instância selecionada que podem causar dúvidas no uso, de cima
para baixo:

| Content | Text | When |
|---|---|---|
| Ações indisponíveis | Uma linha por motivo, no formato já definido | Sempre que houver |
| Problemas informados para a instância | "Lima reports a problem:" | Sempre que houver |
| Título dos avisos | "Good to know" | Sempre |
| Nenhuma pasta | "• No folder of this computer is shared with the instance." | Sem compartilhamentos |
| Pastas para leitura | "• The instance can read these folders of this computer: <pastas>." | Se houver |
| Pastas com escrita | "• The instance can read and change these folders of this computer: <pastas>." | Se houver |
| Recuperação | "• Start is accepted while the instance is Broken and may recover it." | `Broken` |
| Distribuição | "• The Linux distribution is only shown while the instance is running." | Linux que não está `Running` |
| Disco | "• The disk grows as it is used: the allocated size is its limit." | Sempre |
| Recursos | "• CPUs, memory and disk show what is allocated, not what is in use." | Sempre |
| Alterar recursos | "• To change CPUs, memory or disk, stop the instance and use \"limactl edit\". The disk can only grow." | Sempre |
| Convidado experimental | "• <Sistema> guests are experimental in Lima (since version <versão>)." (Windows 2.2.0; FreeBSD 2.1.0) | Windows e FreeBSD |
| Desligamento | "• Stopping may take a few minutes: Lima forces it if the guest does not respond." | Windows e FreeBSD |

| Area | Subject | Content |
|---|---|---|
| Instance information | A instância selecionada | Motivos, problemas e avisos; muda com o estado e o sistema |
| Activity | O que foi feito, em todas as instâncias | Operações, etapas, resultados, erros e alertas, com "Show details" |
| Barra e avisos do topo e da lista | A plataforma e a aplicação | Ambiente Lima, lista desatualizada e avisos |

Nada acima do quadro se move quando o conteúdo muda. Substitui a posição dos motivos do
[contrato visual](../../002-visual-identity/contracts/ui.md). Quando o conteúdo não couber, somente o quadro
exige rolagem. Pastas não informadas pelo Lima não são mencionadas; a pasta pessoal é escrita como "~".

## Outdated Notice

Sem erro conhecido: "Lima has not answered recently. The list may not reflect its current state."

## Empty List

"Create one with New instance, or with the Lima command line. For example:"
