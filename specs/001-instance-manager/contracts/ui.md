# Contract: User Interface

**Feature**: [../spec.md](../spec.md) | **Data Model**: [../data-model.md](../data-model.md)

Contrato da interface exposta ao usuário. Todos os textos da interface estão em inglês (FR-056).

## Glossary

Termos canônicos usados em todos os textos da interface: **instance** (máquina virtual do Lima),
**environment** (host e instalação do Lima), **Lima home** (diretório de dados do Lima),
**allocated** (recurso configurado, não utilização), **operation** (ação solicitada pelo Lima
Desktop).

## Window (FR-050)

- Título da janela: "Lima Desktop". O ícone da aplicação fica para a spec de identidade visual.
- Tamanho inicial de 1024 × 640 e mínimo de 800 × 500, abaixo do qual textos e botões seriam
  cortados; a divisão entre lista e detalhes é redimensionável.

## Main Window Layout (FR-050)

```text
┌───────────────────────────────────────────────────────────────────┐
│ Environment bar: ● Lima v2.3.0 | linux/x86_64 | ~/.lima           │
│                  [warnings]              [Troubleshoot] [Refresh] │
├──────────────────────────────┬────────────────────────────────────┤
│ Instance list                │ Instance details                   │
│    name   Running [Stop][Re] │  operation progress / result       │
│  ● OS | vmType | arch        │  name, status, guest OS, allocated │
│    CPU | memory | disk       │  CPU/memory/disk, arch, vmType,    │
│    name   Stopped    [Start] │  directory                         │
│  ○ ...                       │  [Start] [Stop] [Restart] [Delete] │
└──────────────────────────────┴────────────────────────────────────┘
```

Quando o ambiente não está pronto, a área de instâncias é substituída pela visão de Guided Setup.
Padrões de referência e divergências justificadas em [../research.md](../research.md) (R20).

## Status Indicator

Todo estado é exibido com indicador visual **e** texto; a cor nunca é a única forma de comunicar o
estado (princípio VII). Cores vêm das cores semânticas do tema padrão (R17).

| State | Indicator shape | Semantic color |
|---|---|---|
| `Running` | Círculo cheio | Sucesso |
| `Stopped` | Círculo vazado | Neutra |
| `Installing` | Indicador de atividade | Neutra |
| `Broken`, `Uninitialized`, `Unknown` | Ícone de alerta | Aviso |

Instância com `errors` não vazio mostra também o ícone de alerta ao lado do estado, e os erros
(com redação) aparecem nos detalhes.

## Instance List

- Ordem alfabética por nome, sem diferenciar maiúsculas de minúsculas.
- A seleção é preservada pelo nome entre atualizações do inventário.
- Cada linha tem o indicador de estado e três linhas de texto: nome, estado e ações rápidas;
  sistema operacional convidado, driver e arquitetura; CPU, memória e disco alocados. Os valores de
  uma mesma linha são separados por "|".
- Nomes longos são truncados com reticências na lista; o nome completo aparece nos detalhes (o
  Fyne não oferece tooltips, R17).
- A lista rola verticalmente, e a instância selecionada permanece visível após atualizações.
- Estado anômalo é exibido na própria linha (indicador de alerta); falha de inventário é exibida
  como faixa acima da lista, com "Outdated" e "Try again", sem alterar as linhas.

## Details Panel

O painel de detalhes e os comandos da CLI foram substituídos pela funcionalidade
[002-visual-identity](../../002-visual-identity/contracts/ui.md).

- Sem instância selecionada: "Select an instance to see its details".
- Campo "Guest OS": a distribuição informada pelo convidado quando conhecida; senão, o tipo
  reportado pelo Lima (FR-059, FR-060).
- Campo "Deletion protection": "Protected" ou "Not protected" (FR-034).
- Mensagem e erros reportados pelo Lima, com redação, aparecem abaixo dos campos sob "Lima reports
  a problem:".
- Ordem, de cima para baixo: progresso ou resultado da operação (visível sem rolagem), campos da
  instância e ações. Um motivo de indisponibilidade comum a ações consecutivas aparece uma vez.
- **Requested vs observed** (identidade, R20): durante uma operação, o painel exibe lado a lado
  "Lima reports: <estado observado>" e "Requested: <operação>", até a confirmação.
- O resultado da última operação da instância permanece visível no painel até a próxima operação
  sobre ela ou até o encerramento da aplicação.

## Row Actions

Cada linha da lista oferece as ações rápidas disponíveis para o estado: Start, ou Stop e Restart.
**Delete não aparece na linha**, apenas no painel de detalhes (R20); como Delete aparece sempre e
somente no painel, seu posicionamento é consistente (FR-052). As ações da linha seguem as
mesmas regras de disponibilidade e os mesmos diálogos do painel de detalhes.

## CLI Command (FR-058)

Elemento de identidade do Lima Desktop (R20). No painel de detalhes, cada ação de ciclo de vida tem
o controle "Show CLI command", que exibe o comando equivalente e o botão "Copy", sem executar nada.
Os diálogos de confirmação também exibem o comando da ação confirmada. Formato exibido conforme
[limactl.md](limactl.md), seção "User-facing equivalent commands".

## Troubleshoot Area (FR-042, FR-043c)

Aberta pelo botão "Troubleshoot" da barra de ambiente. Contém:

- O caminho do arquivo de log, em uma linha com rolagem horizontal, copiável, e o botão "Open logs
  folder". Se a pasta não puder ser aberta, o caminho permanece exibido para cópia.
- O diagnóstico da última operação com falha, com redação (R11), quando houver.
- O botão "Check environment again", que repete a descoberta (FR-010).
- Sem falhas registradas: "No recent failures".
- Avisos de funcionamento degradado, quando houver: "Log file unavailable" (R14) e "Single
  instance check unavailable" (R13), com o motivo.

"Check again" e "Check environment again" ficam desabilitados enquanto uma descoberta está em
andamento e exibem "Checking…".

## Copy Feedback

Todo botão "Copy" (comandos, caminho do log, comando da CLI) exibe "Copied" por 2 segundos após a
cópia.

## View States (FR-051)

| State | Content |
|---|---|
| `Loading` | Indicador de atividade e "Checking Lima environment…" ou "Loading instances…" |
| `SetupRequired` | Um cartão por pré-requisito ausente: problema, comandos copiáveis, link oficial e o botão "Check again" (FR-005–FR-010) |
| `Incompatible` | Versão instalada, versão mínima exigida, link oficial e "Check again" |
| `Empty` | "No Lima instances found", a explicação de que instâncias criadas pela CLI do Lima aparecem aqui automaticamente, o comando de exemplo `limactl start` (copiável) e o link para a documentação oficial do Lima |
| `Ready` | Lista e detalhes |
| `InventoryError` | Problema, sugestão e "Try again"; o último inventário, se exibido, marcado como "Outdated" (FR-020) |

## Field Display Rules

- Campo indisponível: "Not available", nunca `0` (FR-015).
- Recursos sempre rotulados "Allocated" (FR-036).
- Memória e disco em GiB, com uma casa decimal; CPUs como número inteiro.
- Tempo decorrido em `mm:ss` até 59:59 e em `h:mm:ss` a partir de 1 hora.

## Error Messages

Formato único, em inglês: "<what failed>: <cause>." seguido, quando houver, de "<suggested
action>." Exemplo: "Could not start instance dev: Lima reported that the instance is protected.
Unprotect it with the Lima CLI." O detalhe técnico fica no diagnóstico (Troubleshoot).

## Actions

- Disponibilidade e motivos conforme a tabela "Action availability" de
  [../data-model.md](../data-model.md). Ação indisponível aparece desabilitada, com o motivo em
  texto auxiliar (FR-055; o Fyne não oferece tooltips, R17).

## Dialogs

| Action | Dialog | Confirm enabled when |
|---|---|---|
| Stop | "Stop instance <name>?" e um aviso de que processos em execução no convidado serão encerrados | Sempre |
| Restart | "Restart instance <name>?" e o mesmo aviso de encerramento de processos | Sempre |
| Delete | "Delete instance <name>?", "This cannot be undone." e o campo "Type the instance name to confirm" | O texto digitado é exatamente igual ao nome (diferencia maiúsculas; sem remoção de espaços) |
| Quit with operations running | "Quit Lima Desktop?" e "Operations are still running. Closing Lima Desktop will not stop them." com [Quit] e [Cancel] | Sempre |

O cancelamento de qualquer diálogo não executa nenhuma ação (FR-023a, FR-033). Comandos de
instalação que exigem privilégios aparecem com o rótulo "Run in a terminal. Requires administrator
privileges." (R16).

## Operation Feedback (FR-038–FR-041)

O local do andamento e do resultado e o tamanho mínimo da janela foram substituídos pela
funcionalidade [003-activity-panel](../../003-activity-panel/contracts/ui.md).

- Várias operações em instâncias diferentes: cada linha exibe o próprio progresso, e a barra de
  ambiente mostra "<n> operations in progress".
- Durante a operação: rótulo "Starting…", "Stopping…", "Restarting…" ou "Deleting…", com o tempo
  decorrido (`mm:ss`).
- Acima do limiar (R12): "This is taking longer than usual. Lima is still working."
- Durante o início, se o Lima já informar `Running`: "Lima reports Running before the guest is
  ready."
- Resultado, com ícone e texto na cor normal: "<action>: Succeeded", "<action>: Completed, but Lima
  reports <state>" ou "Failed: <message>" com a ação sugerida. O botão "Show details" abre a área Troubleshoot com o diagnóstico dessa operação.

## Notifications

- Exclusão confirmada pelo Lima: faixa abaixo da barra de ambiente com "Instance <name> was
  deleted" e o botão "Dismiss"; a seleção é limpa e o foco vai para a lista (FR-040).
  *(Após a introdução da área **Activity**, o resultado da exclusão passou a aparecer apenas na
  **Activity**, removendo a faixa superior redundante; a limpeza de seleção e foco na lista
  permanecem.)*
- A instância selecionada foi excluída externamente: faixa "Instance <name> no longer exists",
  com "Dismiss", e seleção limpa; o foco vai para a lista, sem sair de um diálogo aberto (FR-045).
  A exclusão feita pela própria aplicação mostra apenas "was deleted".
- Segunda abertura da aplicação: faixa no topo da janela com "Lima Desktop is already running",
  que pode ser fechada e some sozinha após 10 segundos (FR-057).
- Há uma única faixa: uma mensagem nova substitui a anterior.

## Keyboard (FR-054, R17)

| Key | Effect |
|---|---|
| Tab / Shift+Tab | Move o foco entre a barra de ambiente, a lista, os detalhes e as ações |
| Up / Down | Muda a instância selecionada na lista |
| Ctrl+R | Atualiza o inventário |
| Enter / Esc | Confirma ou cancela o diálogo ativo; Enter só confirma quando o botão está habilitado. No diálogo de exclusão, Enter no campo de nome não confirma: é preciso acionar o botão Delete (Tab até ele e Enter ou Espaço) |

**Focus rules**: ao fechar um diálogo, o foco volta ao controle que o abriu; quando a instância
selecionada deixa de existir, o foco vai para a lista.

## Theme (FR-053)

Adota a variante clara ou escura do sistema operacional ao iniciar e, quando o sistema a altera
com a aplicação aberta, segue o comportamento padrão do Fyne (FR-053). Contraste e escala de
exibição seguem o tema padrão (R17).

> A [funcionalidade 004](../../004-instance-creation/contracts/ui.md) acrescenta "Protect" e
> "Unprotect"; a orientação para desproteger pela CLI deixa de valer.
> Os motivos das ações indisponíveis e os problemas da instância ficam na área "Instance
> information", abaixo dos detalhes.
