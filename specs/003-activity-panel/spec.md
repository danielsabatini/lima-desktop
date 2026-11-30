# Feature Specification: Activity Panel

**Feature Branch**: `003-activity-panel`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: User description: "No lugar de as ações ficarem no meio da tela, misturadas com o layout,
uma área abaixo que possa ser oculta, que mostra o que está acontecendo e um pequeno histórico."

## Clarifications

### Session 2026-11-30

- Q: Quanto tempo o histórico deve durar? → A: Somente a sessão, até 50 itens; some ao fechar. O
  registro permanente continua no log.
- Q: Quando a área deve aparecer aberta? → A: Começa recolhida, com uma linha de resumo; uma falha a
  abre; a escolha do usuário é lembrada.
- Q: O que acontece com a faixa de operação no painel de detalhes? → A: Sai por completo; o andamento
  e o resultado ficam na área de atividade, e a lista continua mostrando o progresso na linha.
- Q: Qual altura a área aberta deve ter? → A: O usuário a ajusta arrastando a divisória, e o tamanho
  é lembrado. Por padrão, mostra as duas operações mais recentes.
- Q: Qual o tamanho da janela? → A: Abre em 1024 × 768 e tem mínimo de 800 × 600.
- Q: Na validação, o aviso em uma segunda linha cortava a lista. Como exibir o andamento? → A: Em uma
  linha, com textos curtos; o que foi pedido já aparece na coluna da ação, e a altura padrão
  acompanha os dois itens mais recentes.
- Q: Como simplificar a situação de cada item? → A: Apenas uma palavra: o verbo do andamento
  ("Starting…"), o resultado ("Started") ou "Error" e "Warning", estes com o botão "Show details",
  que explica. Os estados normais de um início não geram alerta.

## Background

Nas funcionalidades [001](../001-instance-manager/spec.md) e
[002](../002-visual-identity/spec.md), o andamento e o resultado de uma operação aparecem dentro do
painel de detalhes. No uso real, isso desloca o restante do painel a cada operação, mostra apenas a
instância selecionada e perde o resultado anterior.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Follow What Is Happening (Priority: P1)

O usuário acompanha, em uma área na parte inferior da janela, todas as operações em andamento, de
qualquer instância, sem que o restante da tela se mova.

**Why this priority**: É o problema relatado e o que justifica a área.

**Independent Test**: Iniciar duas instâncias, alternar a seleção e conferir o andamento das duas na
área de atividade, com o painel de detalhes parado.

**Acceptance Scenarios**:

1. **Given** uma operação em andamento, **When** o usuário abre a área de atividade, **Then** vê a
   hora, a instância, a ação, o verbo do andamento e o tempo decorrido.
2. **Given** operações em instâncias diferentes, **When** o usuário seleciona qualquer uma, **Then**
   a área mostra todas.
3. **Given** a área recolhida com uma operação em andamento, **When** o usuário olha o rodapé,
   **Then** vê quantas operações estão em andamento.
4. **Given** uma operação demorada, **When** o usuário vê o item, **Then** ele aparece como alerta,
   com acesso aos detalhes que explicam a demora.
5. **Given** um início em que o Lima informa `Running` antes de o sistema estar pronto, ou `Broken`
   por instantes, **When** o usuário vê o item, **Then** ele continua como início em andamento, sem
   alerta.
6. **Given** o início, o andamento ou o fim de uma operação, **When** o usuário vê o painel de
   detalhes, **Then** o conteúdo dele não muda de lugar por causa da operação.

---

### User Story 2 - Review Recent Results (Priority: P2)

O usuário consulta os resultados das operações recentes e abre o diagnóstico das que não tiveram
sucesso.

**Why this priority**: Evita perder o resultado quando outra operação começa.

**Independent Test**: Executar operações com sucesso e com falha e conferir a lista.

**Acceptance Scenarios**:

1. **Given** operações concluídas, **When** o usuário abre a área, **Then** vê as mais recentes
   primeiro, cada uma com o resultado e a duração.
2. **Given** uma operação que falhou, **When** o usuário vê o item, **Then** ele aparece como erro, e
   os detalhes informam o problema, a ação sugerida, o estado informado pelo Lima e o diagnóstico.
3. **Given** uma instância excluída, **When** o usuário vê a área, **Then** o registro da exclusão
   continua nela.
4. **Given** a aplicação reaberta, **When** o usuário abre a área, **Then** o histórico anterior não
   aparece.

---

### User Story 3 - Show or Hide the Area (Priority: P3)

O usuário abre e recolhe a área quando quer, e a aplicação lembra a escolha.

**Why this priority**: Conveniência sobre as histórias anteriores.

**Independent Test**: Recolher, abrir, reabrir a aplicação e provocar uma falha.

**Acceptance Scenarios**:

1. **Given** a primeira abertura, **When** o usuário vê a janela, **Then** a área está recolhida.
2. **Given** uma escolha de abrir ou recolher, **When** a aplicação é reaberta, **Then** a escolha é
   mantida.
3. **Given** a área recolhida, **When** uma operação termina sem sucesso, **Then** a área é aberta.
4. **Given** a navegação por teclado, **When** o usuário alcança o controle da área, **Then** pode
   abri-la, recolhê-la e acionar o diagnóstico de um item.

---

### Edge Cases

- **Nenhuma atividade**: a área informa que ainda não há atividade.
- **Mais de 50 itens**: os concluídos mais antigos saem; operações em andamento nunca são removidas.
- **Ação não executada** porque o estado mudou antes: registrada como não executada, com o motivo.
- **Resultado não confirmado**: registrado como tal, com o que o Lima informa.
- **Falha enquanto um diálogo está aberto**: a área abre sem tirar o foco do diálogo.
- **Mensagem longa**: é exibida por completo, sem alargar a janela.
- **Instância recriada com o mesmo nome**: os registros anteriores continuam, como histórico.

## Requirements *(mandatory)*

### Functional Requirements

#### Activity Area (User Story 1)

- **FR-001**: A aplicação MUST oferecer, na parte inferior da janela, uma área "Activity" que pode
  ser aberta e recolhida.
- **FR-002**: Cada operação solicitada pela aplicação MUST ter um item com hora de início, instância,
  ação, situação e tempo decorrido ou duração.
- **FR-003**: Enquanto a operação estiver em andamento, a situação do item MUST ser o verbo da ação
  solicitada. O estado informado pelo Lima continua na lista e no painel de detalhes, separado do
  pedido.
- **FR-004**: Uma operação demorada MUST aparecer como "Warning", com acesso aos detalhes que
  explicam a demora.
- **FR-005**: Estados esperados durante um início, como `Running` antes de o sistema estar pronto ou
  `Broken` por instantes, MUST NOT gerar alerta no item.
- **FR-006**: Recolhida, a área MUST mostrar uma linha de resumo: o número de operações em andamento
  e, sem nenhuma, o resultado mais recente ou a ausência de atividade.
- **FR-007**: A contagem de operações em andamento MUST deixar a barra superior e passar ao resumo da
  área.
- **FR-008**: O painel de detalhes MUST NOT exibir andamento nem resultado de operações. A lista
  continua exibindo o progresso na linha da instância.

#### History (User Story 2)

- **FR-009**: Os itens MUST ser ordenados do mais recente para o mais antigo.
- **FR-010**: Um item concluído com sucesso MUST informar o resultado em uma palavra, com ícone. Uma
  falha MUST aparecer como "Error" e os demais finais como "Warning", com ícones distintos e o botão
  "Show details", que informa o problema, a ação sugerida, o estado informado pelo Lima e o
  diagnóstico daquela operação.
- **FR-011**: A área MUST manter no máximo 50 itens, sem remover operações em andamento.
- **FR-012**: O histórico MUST existir somente enquanto a aplicação estiver aberta e MUST NOT ser
  gravado em arquivo além do que o log já registra. Somente a visibilidade e a altura da área são
  persistidas.
- **FR-013**: Itens MUST NOT expor informações sensíveis, seguindo a redação já adotada.

#### Visibility (User Story 3)

- **FR-014**: A área MUST começar recolhida na primeira abertura, e a escolha do usuário MUST ser
  lembrada.
- **FR-015**: Uma operação que termine sem sucesso MUST abrir a área, sem tirar o foco de um diálogo.
- **FR-016**: Abrir, recolher e acionar o diagnóstico MUST ser possíveis pelo teclado.

#### Layout and Preservation (all User Stories)

- **FR-017**: A janela MUST abrir em 1024 × 768 e MUST NOT encolher abaixo de 800 × 600. Esses
  tamanhos substituem o mínimo de 800 × 500 das funcionalidades anteriores. Com a área recolhida ou
  aberta na altura padrão, o painel de detalhes MUST continuar sem rolagem a partir do mínimo; com a
  área aumentada pelo usuário, MAY rolar, sem esconder conteúdo. A exigência de cinco instâncias
  visíveis da funcionalidade 002 vale com a área recolhida.
- **FR-018**: A área aberta MUST ter rolagem própria e, por padrão, altura para as duas operações
  mais recentes.
- **FR-018a**: O usuário MUST poder ajustar a altura arrastando a divisória ou pelo teclado. A altura
  MUST ser lembrada e MUST NOT impedir que o restante da janela mantenha um espaço mínimo.
- **FR-019**: Operações, confirmações, aviso ao fechar, faixa de avisos e área Troubleshoot MUST ser
  preservados.

### Key Entities

- **Activity Item**: registro em memória de uma operação solicitada: hora, instância, ação, situação,
  duração e, quando houver, resultado e diagnóstico.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% das operações testadas, o conteúdo do painel de detalhes permanece na mesma
  posição antes, durante e depois.
- **SC-002**: Com várias operações simultâneas, 100% delas aparecem na área, qualquer que seja a
  seleção.
- **SC-003**: 100% das operações sem sucesso abrem a área e oferecem o diagnóstico.
- **SC-004**: Após 60 operações, a área mantém 50 itens e todas as que estão em andamento.
- **SC-005**: Em 100% das reaberturas testadas, a escolha de abrir ou recolher é mantida e o histórico
  começa vazio.
- **SC-007**: Na primeira abertura da área, as duas operações mais recentes ficam visíveis, e a
  altura escolhida é mantida ao reabrir.
- **SC-006**: 100% dos cenários das funcionalidades anteriores continuam aprovados, considerando a
  mudança de lugar do andamento e do resultado.

## Assumptions

- Somente operações solicitadas pela aplicação entram na área; mudanças feitas pela CLI continuam
  aparecendo apenas na lista.
- Não há limpeza manual, filtro nem exportação do histórico.
- A faixa que anuncia exclusões e instâncias removidas continua como está.
- Textos da interface em inglês; Linux AMD64 como plataforma validada.
