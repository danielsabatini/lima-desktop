# Feature Specification: Instance Creation

**Feature Branch**: `004-instance-creation`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: User description: "Criar máquinas pela aplicação, incluindo a correção do aviso
\"Outdated\" sem mensagem."

## Clarifications

### Session 2026-11-30

- Q: O que o usuário poderá escolher ao criar uma máquina? → A: Um modelo oficial do Lima, o nome,
  CPUs, memória e disco.
- Q: O padrão do Lima permite à máquina ler a pasta pessoal inteira. O que a aplicação deve fazer? →
  A: Nada por padrão; o usuário pode marcar o compartilhamento da pasta pessoal, somente leitura.
- Q: O que acontece depois de criar? → A: Há uma opção de ligar em seguida, marcada por padrão, e a
  área de atividade acompanha as duas etapas.

## Background

Nas funcionalidades [001](../001-instance-manager/spec.md) a
[003](../003-activity-panel/spec.md), as instâncias só podem ser criadas pela CLI do Lima.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create an Instance from a Template (Priority: P1)

O usuário cria uma instância escolhendo um modelo oficial do Lima e um nome, e acompanha a criação.

**Why this priority**: É a capacidade que falta para usar a aplicação sem o terminal.

**Independent Test**: Criar uma instância a partir de um modelo, acompanhar na área de atividade e
conferir pela CLI do Lima que ela existe e não tem acesso às pastas do host.

**Acceptance Scenarios**:

1. **Given** o ambiente pronto, **When** o usuário aciona "New instance", **Then** vê os modelos
   oficiais do Lima, um campo de nome e a opção de criar ou cancelar.
2. **Given** um nome inválido ou já usado, **When** o usuário o digita, **Then** a criação fica
   desabilitada, com o motivo.
3. **Given** os dados válidos, **When** o usuário confirma, **Then** a criação aparece na área de
   atividade como em andamento, e a interface continua utilizável.
4. **Given** a criação concluída, **When** o Lima passa a informar a instância, **Then** ela aparece
   na lista e o item da atividade indica sucesso.
5. **Given** uma criação que falha, **When** o usuário vê o item, **Then** ele indica erro, com
   acesso à mensagem, à ação sugerida e ao diagnóstico.
6. **Given** nenhuma alteração do usuário, **When** a instância é criada, **Then** ela não tem acesso
   a nenhuma pasta do host.
7. **Given** o diálogo de criação, **When** o usuário cancela, **Then** nada é criado.

---

### User Story 2 - Choose Resources (Priority: P2)

O usuário ajusta CPUs, memória e disco antes de criar.

**Why this priority**: Os padrões do modelo podem ser grandes demais para o computador.

**Independent Test**: Criar com valores próprios e conferir os recursos informados pelo Lima.

**Acceptance Scenarios**:

1. **Given** um modelo escolhido, **When** o diálogo é exibido, **Then** os campos mostram valores
   iniciais válidos para o computador.
2. **Given** um valor fora dos limites, **When** o usuário o informa, **Then** a criação fica
   desabilitada, com o limite.
3. **Given** um disco maior que o espaço livre, **When** o usuário o informa, **Then** vê um aviso e
   ainda pode criar.

---

### User Story 3 - Share the Home Folder and Start (Priority: P3)

O usuário decide se a máquina pode ler a sua pasta pessoal e se ela é ligada ao ser criada.

**Why this priority**: Conveniências sobre a criação já funcional.

**Independent Test**: Criar com cada combinação das duas opções e conferir o resultado.

**Acceptance Scenarios**:

1. **Given** o diálogo de criação, **When** é exibido, **Then** o compartilhamento está desmarcado e
   "Start after creating" está marcado.
2. **Given** o compartilhamento marcado, **When** a instância é criada, **Then** ela pode ler a pasta
   pessoal e não pode alterá-la.
3. **Given** "Start after creating" marcado, **When** a criação termina com sucesso, **Then** o início
   aparece como outra operação na área de atividade.
4. **Given** uma criação sem sucesso, **When** ela termina, **Then** nenhum início é tentado.

---

### User Story 4 - Explain Outdated Information (Priority: P4)

Quando o Lima demora a responder, o usuário entende por que a lista está desatualizada.

**Why this priority**: Correção pequena de um aviso sem explicação.

**Independent Test**: Simular um Lima que não responde por mais de 10 segundos.

**Acceptance Scenarios**:

1. **Given** nenhuma resposta recente do Lima e nenhum erro, **When** a lista é marcada como
   desatualizada, **Then** o aviso explica que o Lima não respondeu recentemente e permite tentar de
   novo.

---

### Edge Cases

- **Primeira criação de um modelo**: o Lima pode baixar uma imagem grande; a operação demora e
  continua indicada como em andamento.
- **Sem rede ou falha no download**: é apresentada a falha informada pelo Lima.
- **Instância parcial após uma falha**: aparece na lista com o estado informado pelo Lima; quando a
  aplicação não puder excluí-la, o comando da CLI para isso é informado nos detalhes da falha.
- **Nome criado pela CLI enquanto o diálogo está aberto**: a criação não é executada, com o motivo.
- **Outra ação sobre o mesmo nome durante a criação**: fica indisponível, com o motivo.
- **Duas criações ao mesmo tempo**, com nomes diferentes: ambas são acompanhadas.
- **Fechar a aplicação durante a criação**: o usuário é avisado, e o Lima continua a operação; o
  início opcional não acontece.
- **Lista de modelos indisponível**: a falha é informada, com nova tentativa.
- **Modelo incompatível com o computador ou a versão do Lima**: é apresentada a recusa do Lima.

## Requirements *(mandatory)*

### Functional Requirements

#### Creation (User Story 1)

- **FR-001**: A aplicação MUST oferecer a ação "New instance" quando o ambiente estiver pronto,
  inclusive sem nenhuma instância.
- **FR-002**: A aplicação MUST listar os modelos oficiais informados pelo Lima instalado, sem os
  internos e os experimentais, com o modelo padrão do Lima pré-selecionado.
- **FR-003**: A aplicação MUST NOT aceitar modelos informados pelo usuário, sejam arquivos ou
  endereços.
- **FR-004**: O nome MUST seguir as regras de nomes de instância já adotadas e MUST NOT repetir o de
  uma instância existente; a existência MUST ser verificada de novo antes de criar.
- **FR-005**: A criação MUST ser acompanhada na área de atividade, como as demais operações, e o
  sucesso MUST ser confirmado pelo Lima.
- **FR-006**: Durante a criação, a aplicação MUST permanecer responsiva e MUST NOT permitir outra
  operação sobre o mesmo nome.
- **FR-007**: Por padrão, a instância criada MUST NOT ter acesso a pastas do host.
- **FR-008**: A aplicação MUST permitir ver e copiar o comando equivalente da CLI do Lima antes de
  criar.
- **FR-009**: A aplicação MUST informar que a criação pode baixar uma imagem pela rede.
- **FR-010**: A aplicação MUST NOT cancelar nem forçar a criação, e MUST NOT alterar instâncias
  existentes.

#### Resources (User Story 2)

- **FR-011**: A aplicação MUST permitir definir CPUs, memória e disco em números inteiros, com
  valores iniciais que respeitem o computador.
- **FR-012**: CPUs e memória MUST ficar entre 1 e o total do computador; o disco MUST ser de pelo
  menos 5 GiB.
- **FR-013**: Um disco maior que o espaço livre conhecido MUST gerar um aviso, sem impedir a criação.

#### Sharing and Starting (User Story 3)

- **FR-014**: A aplicação MUST oferecer, desmarcado, o compartilhamento da pasta pessoal somente para
  leitura, explicando o que ele permite, e MUST NOT oferecer escrita.
- **FR-015**: A aplicação MUST oferecer, marcada, a opção de ligar a instância após a criação
  bem-sucedida, registrada como outra operação.

#### Outdated Notice (User Story 4)

- **FR-016**: Quando a lista estiver desatualizada sem um erro conhecido, o aviso MUST explicar que o
  Lima não respondeu recentemente.

#### Preservation (all User Stories)

- **FR-017**: Comportamentos anteriores MUST ser preservados, com a redação de informações sensíveis
  nos diagnósticos e no log.

### Key Entities *(include if feature involves data)*

- **Template**: modelo oficial informado pelo Lima, identificado pelo nome.
- **Creation Request**: dados escolhidos para criar: modelo, nome, CPUs, memória, disco,
  compartilhamento e início.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Um usuário cria uma instância informando apenas o nome, em menos de 30 segundos de
  interação.
- **SC-002**: Em 100% das criações testadas com os padrões, a instância não tem acesso a pastas do
  host.
- **SC-003**: Em 100% das criações testadas, nome, CPUs, memória e disco informados pelo Lima
  correspondem aos escolhidos.
- **SC-004**: Em 100% das entradas inválidas testadas, nada é criado e o motivo é apresentado.
- **SC-005**: Em 100% das falhas testadas, o item da atividade indica erro e oferece o diagnóstico.
- **SC-006**: Criação verificada nas duas versões do Lima suportadas pelos testes.
- **SC-007**: 100% dos cenários das funcionalidades anteriores continuam aprovados.

## Assumptions

- Os valores padrão do modelo são ajustados quando excedem o computador.
- Não há edição de instâncias existentes, clonagem, redes, portas nem pastas além da pessoal.
- A aplicação não baixa imagens: quem o faz é o Lima.
- Linux AMD64 continua sendo a única plataforma validada; textos da interface em inglês.
