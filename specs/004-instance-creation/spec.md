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
- Q: Como proteger a máquina contra exclusão? → A: Uma caixa na criação, desmarcada, e os botões
  "Protect" e "Unprotect" ao lado de "Delete"; remover a proteção pede confirmação. A janela de
  criação também informa que o disco cresce conforme o uso.
- Q: O cadeado aberto no botão "Unprotect" parece indicar que a máquina já está desprotegida. O que
  mostrar? → A: O cadeado mostra o estado atual (fechado quando protegida), o texto mostra a ação, e
  o motivo da exclusão indisponível indica usar "Unprotect".
- Q: Os motivos acima dos recursos mudam de uma para duas linhas e empurram o painel. Onde
  mostrá-los? → A: Em uma área abaixo dos detalhes, que ocupa o espaço livre. Na janela
  mínima com a atividade aberta, ela pode exigir rolagem (ampliado depois: quando o conteúdo não
  couber, somente ela rola).
- Q: O que fica nessa área? → A: Informações da instância selecionada que podem causar dúvidas no
  uso: os motivos das ações indisponíveis, os problemas informados para ela e os avisos sobre o
  disco, os recursos alocados e os convidados Windows e FreeBSD. O título é "Instance information".
- Q: E quando houver diferença entre versões? → A: O aviso informa a versão, como "(since version
  2.2.0)".
- Q: A área se limita a esses avisos? → A: Não; o que for relevante e puder causar dúvida fica nela,
  sem repetir informações que outras telas já dão. Ela não
  registra atividades: operações, andamento, erros e alertas ficam na área "Activity", e avisos sobre
  a plataforma Lima ficam onde estão.
- Q: Quando ler a lista de modelos? → A: Em segundo plano, ao abrir a aplicação.
- Q: Onde fica o botão "New instance"? → A: Acima da lista de instâncias. A janela de criação foi
  aprovada a partir de imagens.
- Q: É possível escolher onde a máquina fica? → A: O Lima mantém cada instância no seu diretório e
  não permite escolher outro por instância. A janela mostra o local; não há como alterá-lo.
- Q: A criação parece parada durante os downloads. O que a atividade deve mostrar? → A: O que está
  acontecendo, uma linha completa da atividade por etapa, com a sua duração, a mais nova no topo, na criação
  e no início. Após o sucesso, as etapas são recolhidas e podem ser exibidas de novo.
- Q: Quais modelos a lista deve oferecer? → A: Todos os que podem ser executados no computador.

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

1. **Given** o ambiente pronto, **When** o usuário aciona "New instance", **Then** vê os modelos que
   o computador pode executar, um campo de nome e a opção de criar ou cancelar.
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

### User Story 5 - See What Is Happening (Priority: P2)

Durante uma operação demorada, o usuário vê a etapa em andamento e as já concluídas.

**Why this priority**: Sem isso, o primeiro uso de um modelo parece travado.

**Independent Test**: Criar e ligar uma instância cujo modelo ainda não está em cache e acompanhar
as etapas.

**Acceptance Scenarios**:

1. **Given** uma imagem ainda não baixada, **When** a criação a baixa, **Then** a atividade mostra a
   etapa de download, informando que ela não estava em cache, com o tempo decorrido.
2. **Given** uma imagem já baixada, **When** a criação a usa, **Then** a etapa informa o uso do
   arquivo em cache.
3. **Given** um início em andamento, **When** o Lima informa cada fase do boot, **Then** ela aparece
   como etapa, com a numeração informada pelo Lima.
4. **Given** uma operação bem-sucedida, **When** termina, **Then** as etapas são recolhidas, e
   "Show steps" as exibe.
5. **Given** uma operação com erro ou aviso, **When** o usuário a vê, **Then** as etapas continuam
   visíveis, com a que falhou indicada.

---

### User Story 6 - Protect Against Deletion (Priority: P3)

O usuário protege uma instância, na criação ou depois, e remove a proteção quando quiser excluí-la.

**Why this priority**: Evita perdas; uma instância protegida não é excluída nem de forma forçada.

**Independent Test**: Criar com a proteção, conferir que a exclusão fica indisponível, remover a
proteção e excluir.

**Acceptance Scenarios**:

1. **Given** o diálogo de criação, **When** é exibido, **Then** a proteção está desmarcada.
2. **Given** a proteção marcada, **When** a criação termina com sucesso, **Then** "Protect" aparece
   como outra operação e, depois dela, o início, se pedido.
3. **Given** uma instância sem proteção, **When** o usuário aciona "Protect", **Then** a exclusão
   fica indisponível, com o motivo.
4. **Given** uma instância protegida, **When** o usuário aciona "Unprotect", **Then** confirma antes,
   e só então a exclusão fica disponível.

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
- **Lima 2.0.0 oficial, sem arquivos dos modelos**: a falha é informada, com a ação sugerida de
  atualizar o Lima para 2.0.1 ou posterior.
- **Modelo oferecido que o Lima recusa ao criar**: é apresentada a recusa do Lima.

## Requirements *(mandatory)*

### Functional Requirements

#### Creation (User Story 1)

- **FR-001**: A aplicação MUST oferecer a ação "New instance" quando o ambiente estiver pronto,
  inclusive sem nenhuma instância.
- **FR-002**: A aplicação MUST listar todos os modelos oficiais informados pelo Lima instalado que o
  computador pode executar, isto é, cujo virtualizador exigido o Lima informa como disponível, sem os
  internos e os experimentais, com o modelo padrão do Lima pré-selecionado. Modelos que o Lima não
  consegue carregar MUST NOT ser oferecidos; se nenhum puder, a falha informada MUST ser apresentada.
  A lista MUST ser lida em segundo plano quando o ambiente estiver pronto, sem bloquear a interface;
  uma falha MUST ser apresentada somente na janela de criação, com nova tentativa.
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

- **FR-018**: A aplicação MUST mostrar, antes de criar, o diretório em que o Lima manterá a
  instância, sem oferecer a sua alteração.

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

#### Progress (User Story 5)

- **FR-019**: Na criação, no início e no reinício, a área de atividade MUST mostrar as etapas que o
  Lima informar, cada uma em uma linha completa, com a sua duração e a atual destacada, a mais
  nova no topo.
- **FR-020**: As etapas MUST vir somente do que o Lima informa na execução do comando. A aplicação
  MUST NOT estimar porcentagem ou tempo restante.
- **FR-021**: Uma mensagem não reconhecida MUST NOT afetar a operação nem o seu resultado.
- **FR-022**: Textos vindos do Lima MUST passar pela redação, sem caracteres de controle e com
  tamanho limitado.
- **FR-023**: Etapas de operações bem-sucedidas MUST ficar recolhidas, com opção de exibir; com erro
  ou aviso, visíveis. O resumo da área MUST mostrar a etapa atual quando houver uma única operação
  em andamento. A altura inicial da área MUST mostrar três linhas quando isso não fizer o painel de detalhes
  rolar, e duas nos demais casos; as outras linhas são vistas pela rolagem ou ajustando a
  divisória.

#### Protection (User Story 6)

- **FR-024**: A aplicação MUST oferecer na criação, desmarcada, a proteção contra exclusão, aplicada
  como outra operação após a criação bem-sucedida; uma falha na proteção MUST NOT impedir o início
  pedido.
- **FR-025**: A aplicação MUST oferecer, para a instância selecionada, "Protect" ou "Unprotect",
  conforme o que o Lima informa, com o sucesso confirmado pelo Lima. Onde as ações não couberem, o
  botão MAY mostrar somente o ícone, mantendo a janela mínima.
- **FR-026**: Remover a proteção MUST exigir confirmação. A aplicação MUST NOT removê-la como parte
  de outra ação.
- **FR-027**: A janela de criação MUST informar que o disco cresce conforme o uso, e o comando
  equivalente MUST incluir o da proteção quando marcada.

#### Instance Information

- **FR-028**: A aplicação MUST mostrar, em uma área "Instance information" abaixo dos detalhes,
  informações relevantes sobre a instância selecionada que podem causar dúvidas no uso: os motivos
  das ações indisponíveis, os problemas informados para ela e avisos curtos, baseados em
  comportamento verificado do Lima, como as pastas do computador que ela alcança. A área MUST NOT
  repetir o que outra tela já informa no momento certo, como as confirmações de exclusão e de saída.
  Quando o que um aviso afirma variar entre versões suportadas do Lima, ele MUST informar a versão,
  como em "(since version 2.2.0)".
  Mudanças nesse conteúdo MUST NOT mover as demais partes. Substitui, para essa área, a exigência de
  não rolar das funcionalidades 002 e 003: quando o conteúdo não couber, somente ela pode exigir
  rolagem, e tudo acima dela MUST continuar visível sem rolagem.
- **FR-029**: "Instance information" e "Activity" MUST ter papéis distintos. A primeira descreve o
  estado atual de uma instância e MUST NOT registrar operações, andamento, resultados nem histórico;
  a segunda registra as operações de todas as instâncias. Avisos sobre o ambiente ou a plataforma
  Lima MUST NOT ficar em nenhuma das duas como informação da instância.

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
- **SC-008**: Em 100% das criações testadas que baixam arquivos, o download aparece como etapa
  enquanto acontece, no Lima 2.0.0 e 2.3.0.
- **SC-009**: Em 100% dos casos testados no Lima 2.0.0 e 2.3.0, uma instância protegida pela
  aplicação não pode ser excluída até que a proteção seja removida.
- **SC-006**: Criação verificada nas duas versões do Lima suportadas pelos testes.
- **SC-007**: 100% dos cenários das funcionalidades anteriores continuam aprovados.

## Assumptions

- Os valores padrão do modelo são ajustados quando excedem o computador.
- Não há edição de instâncias existentes, clonagem, redes, portas nem pastas além da pessoal.
- Tooltips ficam fora do escopo, por decisão do responsável em 2026-11-30.
- Escolher o formato do disco e excluir a instância preservando o disco ficam fora do escopo: o Lima
  não oferece essas opções (decisão do responsável, 2026-11-30).
- Escolher o diretório do Lima (`LIMA_HOME`), que vale para todas as instâncias, fica fora do
  escopo; a aplicação continua respeitando a variável.
- A aplicação não baixa imagens: quem o faz é o Lima.
- Linux AMD64 continua sendo a única plataforma validada; textos da interface em inglês.
