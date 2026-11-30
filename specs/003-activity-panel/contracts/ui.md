# Contract: Activity Panel

**Feature**: [../spec.md](../spec.md) | **Base**: [001](../../001-instance-manager/contracts/ui.md) e
[002](../../002-visual-identity/contracts/ui.md)

Substitui a área "Operation Feedback" daqueles contratos e a contagem de operações da barra
superior. Todo o restante continua válido.

## Layout

A área fica abaixo da lista e dos detalhes, separada por uma divisória.

| State | Content |
|---|---|
| Recolhida | Controle "Activity" e o resumo |
| Aberta | Divisória ajustável, controle "Activity", resumo, títulos das colunas e itens com rolagem |

## Summary

| Condition | Text |
|---|---|
| Operações em andamento | "1 operation in progress" ou "<n> operations in progress" |
| Nenhuma em andamento | "<instance> <status>", do item concluído mais recente |
| Sem itens | "No activity yet" |

## Items

Colunas "Time" (`hh:mm:ss` do início), "Instance", "Action", "Status" e "Duration" (formato de tempo
decorrido), mais o botão "Show details" quando aplicável. Do mais recente para o mais antigo.

| Situation | Status | Icon | "Show details" |
|---|---|---|---|
| Em andamento | "Starting…", "Stopping…", "Restarting…" ou "Deleting…" | — | — |
| Demorando | "Warning" | Aviso | Sim |
| Sucesso | "Started", "Stopped", "Restarted" ou "Deleted" | Sucesso | — |
| Falha | "Error" | Erro | Sim |
| Sem confirmação ou não executada | "Warning" | Aviso | Sim |

Nenhum texto dos itens quebra linha.

## Operation Details

- Título "<ação> <instância>"; botão "Close"; Esc fecha, e o foco volta ao botão do item.
- Em andamento: o verbo e "This is taking longer than usual. Lima is still working."
- Concluída: o texto de resultado do contrato 001, com a ação sugerida.
- "Lima reports: <estado atual>" ou "Lima reports: Not available".
- "Diagnostic", para operações concluídas, com redação.
- Substitui a abertura da área Troubleshoot a partir de um item; ela continua mostrando a última
  falha.

## Window

Abre em 1024 × 768; mínimo de 800 × 600.

## Height

- Padrão: controle, títulos e dois itens.
- Arrastar a divisória muda a altura; com o foco nela, Up aumenta e Down diminui em 24 unidades.
- Mínimo: um item. Máximo: o que deixa 250 unidades para a lista e os detalhes.
- O cursor indica o redimensionamento vertical.

## Preferences

| Key | Value |
|---|---|
| `activity.open` | Booleano; padrão falso. Muda só por ação do usuário |
| `activity.height` | Altura escolhida; ausente ou inválida usa o padrão |

Uma operação sem sucesso abre a área sem alterar a preferência e sem mover o foco.

> A [funcionalidade 004](../../004-instance-creation/contracts/ui.md) acrescenta as etapas das
> operações e mostra três linhas na altura inicial quando há espaço.
> Pela mesma funcionalidade, a área "Instance information" dos detalhes pode exigir rolagem quando o
> seu conteúdo não couber.
