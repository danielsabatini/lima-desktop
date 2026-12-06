# Feature Specification: Instance Details Tabs

**Feature Branch**: `019-instance-tabs`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Input**: Organizar o quadro de configuração do painel de detalhes da instância em abas, para que os
discos anexados e as demais configurações da máquina virtual fiquem visíveis e agrupados, em vez de
perdidos entre os avisos de **Instance information**.

## Clarifications

### Session 2026-12-03

- Q: Onde os discos anexados devem aparecer? → A: Junto da configuração da máquina virtual, no
  quadro do painel de detalhes, e não em **Good to know**.
- Q: Qual layout? → A: Abas no quadro do meio (opção C dos rascunhos), mantendo fora das abas o
  cabeçalho, as ações, os cartões de recursos e os botões **Shell**, **Console**, **Display** e
  **CLI**.
- Q: A rede entra nesta funcionalidade? → A: Não. A especificação **018** trata a rede e acrescenta
  a aba **Network**. Esta entrega tem as abas **Overview** e **Storage**.

### Planning Corrections (2026-12-03)

Ajustes feitos no planejamento, depois da aprovação, a partir do [research.md](research.md):

- Antes do Lima **2.3.0** não existe ponto de montagem personalizado: o caminho padrão é o correto,
  e o aviso de limitação no Lima 2.0.0 foi retirado.
- A partir do 2.3.0 um disco pode estar anexado sem ser montado (`mount: false`): a aba informa
  `Not mounted`.
- O FR-008 passa a exigir o mesmo encaixe já vigente: o que está acima de **Instance information**
  cabe sem rolagem; a própria área de informações pode rolar, como hoje.

### Implementation Session (2026-12-03)

- Q: Em 800 × 600 com a **Activity** aberta, o quadro com abas passa 19 px da área visível. Aceitar a
  rolagem ou mudar para abas na vertical? → A: Aceitar a rolagem somente nesse caso. Esta decisão
  relaxa, para ele, a garantia da [004](../004-instance-creation/spec.md) (FR-028).
- Q: (validação) A primeira linha ficou muito perto das abas. → A: Aumentar o espaço em 8 px; o
  limite da rolagem aceita passa de 24 px para 32 px.

## Background

Na [017](../017-disk-management/spec.md), os discos anexados aparecem como uma frase em
**Instance information** (FR-017), no meio de avisos e explicações. Na validação, o responsável
informou que essa configuração precisa ser mais visível e ficar com as demais configurações da
máquina.

O quadro do meio do painel de detalhes mistura hoje, em três linhas fixas, sistema, acesso,
diretório e snapshots, sem espaço para novas informações de hardware virtual. A
[002](../002-visual-identity/spec.md) exige que o painel caiba sem rolagem vertical (FR-019), e a
[009](../009-instance-access/spec.md) mantém essa exigência em 800 × 600 (FR-004).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See the Storage of an Instance (Priority: P1)

O usuário seleciona uma instância, abre a aba **Storage** e vê o que ela usa de armazenamento: os
snapshots, os discos adicionais e as pastas do computador compartilhadas com ela.

**Why this priority**: É o problema relatado.

**Independent Test**: Anexar um disco a uma instância desligada, selecioná-la, abrir **Storage** e
conferir o disco, o ponto de montagem e as pastas compartilhadas.

**Acceptance Scenarios**:

1. **Given** uma instância com discos adicionais, **When** o usuário abre **Storage**, **Then** vê
   cada disco com o nome e o caminho em que é montado no convidado.
2. **Given** uma instância sem discos adicionais, **When** o usuário abre **Storage**, **Then** a
   seção de discos mostra `None`.
3. **Given** uma instância com discos anexados e a aba **Overview** aberta, **When** o usuário olha
   as abas, **Then** o título **Storage** informa a quantidade, como **Storage (2)**.
4. **Given** uma instância com pastas compartilhadas, **When** o usuário abre **Storage**, **Then**
   vê cada pasta, com a pasta pessoal redigida como `~`, e se o acesso é somente leitura ou de
   leitura e escrita.

---

### User Story 2 - Keep the Overview Familiar (Priority: P1)

O usuário encontra na aba **Overview**, aberta por padrão, as informações de sistema e acesso que já
conhecia, e continua usando os botões de acesso em qualquer aba.

**Why this priority**: A reorganização não pode piorar o que já funciona.

**Independent Test**: Selecionar instâncias em estados diferentes e comparar os campos de
**Overview** e as ações com o comportamento anterior.

**Acceptance Scenarios**:

1. **Given** a aplicação recém-aberta, **When** o usuário seleciona uma instância, **Then** a aba
   **Overview** está selecionada e mostra **Guest OS**, **Architecture**, **Virtualization driver**,
   **Guest user**, **SSH**, **Deletion protection**, **Directory** e **Display**.
2. **Given** qualquer aba selecionada, **When** o usuário vê o painel, **Then** o nome, o estado, as
   ações, os cartões de recursos e os botões **Shell**, **Console**, **Display** e **CLI** continuam
   no mesmo lugar e com o mesmo comportamento.
3. **Given** a aba **Storage** selecionada, **When** o usuário seleciona outra instância, **Then**
   **Storage** continua selecionada, com os dados da nova instância.
4. **Given** a navegação por teclado, **When** o usuário alcança as abas, **Then** consegue trocar de
   aba sem o mouse.

---

### Edge Cases

- **Muitos discos ou pastas**: a rolagem fica dentro da aba; o restante do painel não se move.
- **Configuração não informada pelo Lima** (por exemplo, instância `Broken`): discos e pastas
  mostram `Not available`, nunca `None`, e o título da aba não mostra quantidade.
- **Disco anexado sem montagem** (Lima 2.3.0 ou posterior): a aba mostra `Not mounted` no lugar do
  caminho.
- **Nomes e caminhos longos**: são exibidos sem alargar a janela.
- **Instância ligada**: o campo **Snapshots** continua mostrando `Shown when stopped`.
- **Sem instância selecionada**: o painel mostra a mesma mensagem de hoje, sem abas.
- **Atualização automática**: não troca a aba selecionada, não move o foco e não apaga um texto
  selecionado que não mudou.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O quadro do meio do painel de detalhes MUST apresentar as abas **Overview** e
  **Storage**. Cabeçalho, ações, cartões de recursos, botões **Shell**, **Console**, **Display** e
  **CLI** e **Instance information** MUST ficar fora das abas.
- **FR-002**: **Overview** MUST mostrar **Guest OS**, **Architecture**, **Virtualization driver**,
  **Guest user**, **SSH**, **Deletion protection**, **Directory** e **Display** (a tela configurada:
  `VNC`, `None` ou o valor informado pelo Lima).
- **FR-003**: **Storage** MUST mostrar **Snapshots** (com os mesmos valores e leituras da
  [013](../013-instance-snapshot/spec.md)), os discos adicionais com nome e caminho de montagem no
  convidado e as pastas compartilhadas com o tipo de acesso.
- **FR-004**: O título da aba **Storage** MUST informar a quantidade de discos adicionais quando
  houver algum.
- **FR-005**: A aba selecionada MUST ser mantida ao trocar de instância durante a sessão e MUST
  começar em **Overview** quando a aplicação abre.
- **FR-006**: As abas MUST ser selecionáveis por teclado e a aba atual MUST ser identificável sem
  depender somente de cor.
- **FR-007**: A frase de discos adicionais MUST sair de **Instance information**. Este requisito
  substitui o FR-017 da [017](../017-disk-management/spec.md). O aviso de pastas compartilhadas MUST
  permanecer em **Instance information**, por ser um alerta de segurança que não pode depender de
  abrir uma aba.
- **FR-008**: Tudo o que fica acima de **Instance information** MUST caber sem rolagem em
  **800 × 600** e **1024 × 768**, nos temas claro e escuro, em qualquer aba. Listas longas MUST
  rolar dentro da aba. A altura do quadro MUST NOT mudar ao trocar de aba. Exceção aceita: em
  **800 × 600** com a **Activity** aberta, o painel MAY rolar até 32 px, sem nada ficar
  inacessível.
- **FR-009**: Esta funcionalidade MUST ser somente de exibição: MUST NOT adicionar comandos ao Lima,
  leituras periódicas nem edição de configuração.
- **FR-010**: Os demais comportamentos do painel MUST ser preservados, inclusive o destaque do botão
  **Snapshots** quando houver snapshots.

### Key Entities

Nenhuma entidade nova: usa os dados de instância já lidos (discos adicionais, pastas, tela e
snapshots).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: O usuário vê os discos de uma instância selecionada com no máximo um clique, e sabe
  que existem sem clicar, pelo título da aba.
- **SC-002**: Em 100% dos estados testados, tudo acima de **Instance information** cabe sem rolagem
  em 800 × 600 e 1024 × 768 nas duas abas.
- **SC-003**: 100% dos campos exibidos antes continuam disponíveis, em uma das abas.
- **SC-004**: 100% dos quality gates (`make verify`) permanecem aprovados.

## Assumptions

- A aba **Network** e a configuração de rede ficam na especificação 018, que ainda será escrita.
- O tamanho e o formato dos discos adicionais continuam somente no diálogo **Disks**: mostrá-los
  aqui exigiria uma leitura a mais por instância.
- O campo **Snapshots** passa para **Storage**. Com **Overview** aberta, o botão **Snapshots**
  continua destacado quando há snapshots, e a quantidade fica a um clique.
- Textos da interface em inglês; documentação conforme o Princípio IX da constituição.
