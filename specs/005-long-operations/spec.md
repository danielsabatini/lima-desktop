# Feature Specification: Long Operations

**Feature Branch**: `005-long-operations`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: User description: "Operações longas: acompanhar ao reabrir a aplicação e mostrar as etapas
do Stop."

## Clarifications

### Session 2026-11-30

- Q: O que entra? → A: Reconhecer operações em andamento ao abrir a aplicação e mostrar as etapas do
  Stop. O aviso na criação de convidados experimentais fica de fora.
- Q: Quais operações reconhecer? → A: Também as iniciadas fora da aplicação, como pelo terminal,
  desde que o Lima as informe com segurança.
- Q: Se um início não termina, o que o usuário pode fazer? → A: Desligar, com confirmação, sem forçar.
- Q: Como marcar uma operação não pedida na aplicação? → A: Com o texto "(outside Lima Desktop)" no
  estado. As imagens da atividade, do desligamento e da confirmação foram aprovadas.
- Q: Onde avisar que o Lima 2.0.0 não permite o reconhecimento? → A: Na barra superior, com os avisos
  do ambiente, pois é um limite da plataforma e não da instância.

## Background

Na [funcionalidade 004](../004-instance-creation/spec.md), uma instância Windows ficou mais de 11
minutos iniciando. A aplicação foi reaberta nesse intervalo, deixou de acompanhar o início e permitiu
pedir um desligamento sobre a mesma instância. O desligamento levou 3 minutos, sem explicação, até o
Lima forçá-lo.

O Lima informa `Running` cerca de 1 segundo após o início, mas o boot continua por um minuto ou mais;
a listagem, sozinha, não revela que uma operação está em andamento.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Recognize Operations in Progress (Priority: P1)

Ao abrir a aplicação, ou enquanto ela está aberta, o usuário vê os inícios e desligamentos em
andamento, mesmo os que não pediu nesta janela.

**Why this priority**: Sem isso, a aplicação mostra uma instância como pronta enquanto ela ainda
inicia e permite ações conflitantes.

**Independent Test**: Iniciar uma instância pela CLI do Lima, abrir a aplicação durante o boot e
conferir a atividade e as ações disponíveis.

**Acceptance Scenarios**:

1. **Given** uma instância iniciando, **When** a aplicação abre, **Then** a atividade mostra o início
   em andamento, com a etapa atual e o tempo desde o início informado pelo Lima.
2. **Given** um início em andamento reconhecido, **When** o Lima informa que a instância está pronta,
   **Then** o item indica sucesso.
3. **Given** um desligamento em andamento, **When** a aplicação abre, **Then** a atividade o mostra
   até o Lima informar `Stopped`.
4. **Given** uma operação reconhecida, **When** o usuário vê o item, **Then** ele indica que não foi
   pedida nesta janela.
5. **Given** uma operação reconhecida, **When** o usuário vê as ações da instância, **Then** elas
   ficam indisponíveis pelo mesmo motivo das operações pedidas na aplicação, exceto o previsto na
   User Story 3.
6. **Given** o Lima 2.0.0, que não informa as fases, **When** a aplicação abre, **Then** o
   comportamento é o anterior, e a barra superior explica que operações iniciadas fora da aplicação
   são acompanhadas a partir do Lima 2.1.0.

---

### User Story 2 - Follow a Shutdown (Priority: P2)

Durante um desligamento, o usuário vê o que o Lima está fazendo e por que pode demorar.

**Why this priority**: Um desligamento de até 3 minutos sem explicação parece travado.

**Independent Test**: Desligar uma instância e conferir as etapas; repetir com um convidado que não
responde ao botão de desligar.

**Acceptance Scenarios**:

1. **Given** um desligamento, **When** o Lima pede ao convidado que desligue, **Then** a atividade
   mostra essa etapa.
2. **Given** um convidado que não responde, **When** o Lima força o desligamento, **Then** a
   atividade mostra essa etapa como alerta, e o resultado indica que o desligamento foi forçado.
3. **Given** um desligamento concluído, **When** o usuário vê o item, **Then** as etapas seguem a
   regra das demais operações.

---

### User Story 3 - Stop an Instance That Is Starting (Priority: P3)

O usuário desliga uma instância cujo início não termina.

**Why this priority**: Sem isso, o único caminho é o terminal.

**Independent Test**: Iniciar uma instância e desligá-la durante o boot.

**Acceptance Scenarios**:

1. **Given** um início em andamento, pedido na aplicação ou reconhecido, **When** o usuário vê as
   ações, **Then** "Stop" está disponível.
2. **Given** o pedido de desligamento, **When** a confirmação aparece, **Then** ela explica que o
   início será interrompido, que pode levar alguns minutos e que o Lima pode forçar o desligamento.
3. **Given** um início interrompido por esse desligamento, **When** ele termina, **Then** o item
   indica "Interrupted" como alerta, e não como erro.

---

### Edge Cases

- **Reabrir durante o próprio boot da aplicação**: as operações pedidas antes de fechar aparecem
  como reconhecidas, pois a aplicação não guarda histórico.
- **Informação do Lima indisponível ou encerrada**: o acompanhamento é retomado; enquanto isso, vale
  o comportamento anterior, sem inventar estado.
- **Instância excluída durante uma operação reconhecida**: o item termina quando o Lima deixa de
  listá-la.
- **Instâncias criadas pelo terminal**: passam a ser acompanhadas sem reabrir a aplicação.
- **Instância que fica degradada**: o início termina como alerta, com a mensagem do Lima.
- **Restart reconhecido**: aparece como desligamento seguido de início.

## Requirements *(mandatory)*

### Functional Requirements

#### Recognition (User Story 1)

- **FR-001**: Com Lima 2.1.0 ou posterior, a aplicação MUST reconhecer inícios e desligamentos em
  andamento a partir do que o Lima informa, inclusive os iniciados fora dela e antes de ela abrir.
- **FR-002**: Uma operação reconhecida MUST aparecer na atividade com a ação, a etapa atual e o
  início informado pelo Lima, indicada como não pedida nesta janela, e MUST terminar quando o Lima
  informar o fim.
- **FR-003**: Uma operação reconhecida MUST impedir ações conflitantes como uma operação pedida na
  aplicação.
- **FR-004**: A aplicação MUST NOT deduzir uma operação em andamento sem informação do Lima, nem
  atribuir a ela um resultado que o Lima não informou.
- **FR-005**: Com Lima anterior ao 2.1.0, a barra superior MUST avisar, junto dos avisos do ambiente,
  que operações iniciadas fora da aplicação são acompanhadas a partir do Lima 2.1.0.

#### Shutdown Steps (User Story 2)

- **FR-006**: O desligamento MUST mostrar as etapas informadas pelo Lima, como a espera pelo
  convidado e o desligamento forçado, nas duas versões suportadas.
- **FR-007**: Um desligamento forçado MUST terminar como alerta, explicando que o convidado não
  respondeu.

#### Stopping While Starting (User Story 3)

- **FR-008**: "Stop" MUST estar disponível durante um início, com uma confirmação própria; as demais
  ações continuam indisponíveis.
- **FR-009**: Um início interrompido por um desligamento pedido pelo usuário MUST terminar como
  "Interrupted", com alerta.

#### Preservation

- **FR-010**: Comportamentos anteriores MUST ser preservados, inclusive a redação de informações
  sensíveis e o encerramento dos comandos de leitura ao fechar a janela.

### Key Entities *(include if feature involves data)*

- **Phase**: o que o Lima informa sobre uma instância: iniciando, com a etapa; pronta; desligando.
- **Recognized Operation**: operação observada, não pedida nesta janela.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes com Lima 2.3.0, um início ou desligamento feito pela CLI aparece na
  atividade em até 5 segundos, com a aplicação já aberta ou aberta durante ele.
- **SC-002**: Em 100% dos testes, nenhuma ação além de "Stop" fica disponível durante um início
  reconhecido.
- **SC-003**: Em 100% dos testes nas duas versões, o desligamento forçado aparece como etapa e como
  alerta.
- **SC-004**: 100% dos cenários das funcionalidades anteriores continuam aprovados.

## Assumptions

- O histórico da atividade continua somente na sessão.
- Linux AMD64 continua sendo a única plataforma validada; textos da interface em inglês.
