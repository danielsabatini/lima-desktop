# Feature Specification: Network Management

**Feature Branch**: `018-network-management`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Input**: Gerenciar redes nomeadas do Lima (`limactl network`: listar, criar redes `user-v2` e excluir) em um diálogo
modal acessível por um novo ícone na barra superior, permitir conectar e desconectar redes Lima no
diálogo **Edit** de instâncias desligadas, exibir as redes configuradas na aba **Network** do painel de
detalhes da instância e acompanhar operações de rede na área **Activity** com `Type: Network`.

## Clarifications

### Session 2026-12-03

- Q: Qual o escopo desta entrega em relação ao vínculo com instâncias? → A: Ciclo ponta a ponta como
  em `017-disk-management`: **Network Manager** (`list`, `create`, `delete`) + conectar e desconectar
  redes Lima (`lima: <nome>`) no diálogo **Edit** de instâncias desligadas + exibir as redes
  configuradas na aba **Network** do painel de detalhes da instância (conforme previsto na
  [019](../019-instance-tabs/spec.md)) e avisos em **Instance information**. Seleção de redes em
  **New instance** e gerenciamento de *port forwarding* / `limactl tunnel` ficam para especificações
  futuras.
- Q: Quais modos de rede (`--mode`) devem ser suportados na criação? → A: *(Substituída na revisão de
  escopo abaixo: somente `user-v2`.)* Os 4 modos do Lima
  (`user-v2` selecionado por padrão, `shared`, `host` e `bridged`), alternando o campo entre
  **Gateway (CIDR)** (para `user-v2`, `shared` e `host`) e **Host interface** (para `bridged`), com
  explicação clara do comportamento de cada modo e avisos sobre os requisitos privilegiados
  (`limactl sudoers`, suporte experimental no Linux a partir do Lima 2.3.0 e *bridge* pré-existente no
  modo `bridged`).
- Q: Quais redes podem ser excluídas em **Delete**? → A: Bloquear **Delete** para qualquer rede
  referenciada por instâncias (`Running`, `Stopped` ou `Broken`, orientando a desconectar antes em
  **Edit**) **e** bloquear também a exclusão das 4 redes padrão do Lima (`user-v2`, `shared`, `host`,
  `bridged`), exigindo digitação exata do nome para excluir redes personalizadas sem uso.
- Q: Onde o gerenciamento de redes deve viver na interface? → A: Novo botão somente ícone **Networks**
  na barra superior (junto de **Disks**, antes de **Refresh**), abrindo um diálogo modal
  mestre-detalhe no mesmo padrão de **Disks**, com acompanhamento na **Activity** (`Type: Network`) e
  legenda atualizada no diálogo **Help**.
- Q: Como tratar a validação de gateway CIDR e a sobreposição de sub-redes na criação? → A: Validar
  CIDR IPv4 (ex.: `192.168.42.1/24`, exigindo que o IP seja um endereço de host válido dentro da
  sub-rede, diferente do endereço de rede e do broadcast) e **bloquear** a criação quando a sub-rede
  se sobrepuser à sub-rede de qualquer outra rede já listada no Lima.

### Session 2026-12-03 (validation)

Na avaliação da aba **Network** e do **Edit**, o responsável notou que a rede ativa
(`Default user-mode (192.168.5.0/24)`) não aparecia no **Edit** e não podia ser trocada, e que o disco
raiz não aparecia entre os discos. Verificado no código-fonte do Lima 2.0.0 e 2.3.0
([research.md](research.md), R10):

- Q: A rede ativa pode ser trocada, por exemplo `user-v2` por `bridged`? → A: Sim, mas a `eth0` do
  convidado nunca é `bridged`: ela é sempre a rede *user-mode* padrão ou a primeira `user-v2`, e o Lima
  a usa para SSH e encaminhamento de portas. As demais redes entram como interfaces adicionais com
  métrica 100, contra 200 da `eth0`, e por isso levam a rota padrão. O **Edit** passa a ter a escolha
  única **Lima connection (eth0)** e a lista **Additional networks**.
- Q: O disco raiz deve aparecer? → A: Sim, no **Edit** (fixo, marcado e desabilitado) e na aba
  **Storage**. Ele não pode ser desanexado; o tamanho continua no campo **Disk GiB**.
- Q: Onde registrar? → A: Nesta especificação, que ainda não foi integrada.
- Q: Os títulos das abas devem mostrar no mínimo (1)? → A: Sim: **Storage** conta o disco raiz e
  **Network** a `eth0`, que toda instância tem.

### Session 2026-12-03 (scope review)

Na validação, a `lab-1` com uma rede `bridged` conectada não ligou: o Lima exigia o helper
`lima-privileged-net` pertencendo ao root, um `/etc/sudoers.d/lima` e uma *bridge* `br0` no
computador. A análise está em [research.md](research.md), R11.

- Q: Vale manter os modos `shared`, `host` e `bridged`? → A: Não (opção A). Eles dependem de passos
  com root fora da aplicação, que a constituição não permite executar, e são experimentais no Linux. A
  aplicação **cria e conecta somente redes `user-v2`**. Redes dos outros modos, criadas pela CLI do
  Lima, continuam listadas, detalhadas, excluíveis quando sem uso e, no **Edit**, podem ser apenas
  desconectadas. Esta decisão substitui a resposta sobre os modos da primeira sessão e a lista
  **Additional networks** da sessão de validação.
- Q: O gateway pode ser escolhido? → A: Não: numa rede `user-v2` o Lima usa só a sub-rede e o
  gateway é sempre o 2º endereço. O formulário pede a sub-rede (`10.0.0.0/24`) e mostra o gateway
  preenchido, sem edição; o comando usa a própria sub-rede (research R13).
- Q: A aba **Network** deve mostrar o IP da instância e a sub-rede da rede? → A: Sim. O Lima não
  informa o IP (o campo `network` de `limactl list --json` repete a configuração); ele é lido do
  convidado com `ip -4 addr`, como o nome do sistema (research R15).
- Q: Redes de outros modos devem aparecer no **Networks**? → A: Não: nenhuma ação vale para elas. A
  lista mostra só `user-v2`, com uma nota apontando para a CLI; as ocultas continuam contando na
  validação de nome e sub-rede, e as conectadas a uma instância continuam na aba **Network** e no
  **Edit**.

## Background

No Lima, redes nomeadas (`limactl network`, definidas em `$LIMA_HOME/_config/networks.yaml`) são
recursos globais independentes das instâncias: sobrevivem à exclusão de uma máquina virtual e podem ser
compartilhadas entre múltiplas instâncias simultaneamente (inclusive para comunicação VM-a-VM).

Verificações diretas nos binários oficiais do Lima **2.0.0** e **2.3.0** revelaram comportamentos que
esta especificação trata explicitamente:

- `limactl network` possui apenas três subcomandos (`list`, `create` e `delete`); não existe comando de
  edição de rede no Lima;
- no **Lima 2.3.0**, `limactl network list --json` retorna um objeto JSON por linha com `name`, `mode`,
  `gateway`, `dhcpEnd`, `netmask` e `interface`; porém, no **Lima 2.0.0**, `limactl network list --json`
  **omite o campo `name`** de todas as linhas (e `--format` não existe), enquanto `limactl network list`
  (tabela) informa `NAME`, `MODE`, `GATEWAY` (em CIDR) e `INTERFACE` na mesma ordem;
- `limactl network create` interpola internamente o nome da rede em uma expressão `yq`: nomes com
  espaços ou aspas quebram o parser, nomes iniciados por `-` são interpretados como flags e nomes com
  `:` (como `lima:foo`) são aceitos sem validação. Além disso, o Lima aceita valores arbitrários em
  `--mode` quando `--gateway` é passado e **não verifica** sobreposição de sub-redes entre redes;
- o modo **`user-v2`** (padrão) executa inteiramente em espaço de usuário (*user-space*), sem `sudo`,
  permite comunicação VM-a-VM (`lima-<instância>.internal.`) e substitui a rede *user-mode* padrão da
  instância (`192.168.5.0/24`);
- os modos **`shared`**, **`host`** e **`bridged`** exigem configuração privilegiada via
  `limactl sudoers` (`/etc/sudoers.d/lima`). No Linux, esses três modos só são suportados pelo Lima a
  partir da versão **2.3.0** (recurso experimental, apenas QEMU, via `lima-privileged-net` + `dnsmasq`);
  no **Lima 2.0.0** em Linux, anexar `shared`, `host` ou `bridged` torna o YAML da instância inválido
  (`field networks[i].lima is only supported on macOS right now`);
- no modo **`bridged`** em Linux, `--interface` precisa apontar para uma *bridge* já existente no host
  (ex.: `br0`), criada pelo administrador do sistema, e expõe a instância diretamente à LAN;
- `limactl network delete` **sempre exige `--force`** nas versões 2.0.0 e 2.3.0 (`currently always
  requires --force`) e, por isso, exclui sem erro redes padrão do Lima, redes referenciadas por
  instâncias em execução ou desligadas e nomes inexistentes;
- quando uma rede referenciada em `networks` de uma instância é excluída fora da aplicação, o Lima
  passa a emitir erro ao carregar a instância e omite o objeto `config` em `limactl list --json`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Open Network Manager and Create Networks (Priority: P1)

O usuário abre o **Network Manager** pelo novo ícone **Networks** na barra superior, consulta as redes
existentes do Lima com seus detalhes (modo, tipo padrão ou personalizada, gateway/sub-rede/DHCP ou
interface do host, instâncias que a utilizam e requisitos operacionais do modo) e cria uma nova rede
escolhendo nome, modo e gateway CIDR ou interface.

**Why this priority**: Listar e criar redes é a base do gerenciamento de redes do Lima; sem isso o
usuário precisa recorrer ao terminal para criar redes isoladas ou compartilhadas entre VMs.

**Independent Test**: Abrir **Networks** pela barra superior, inspecionar as 4 redes padrão do Lima,
criar uma nova rede `user-v2` com gateway `192.168.42.1/24`, acompanhar na **Activity**
(`Type: Network`, `Action: Create`) e confirmar que a rede aparece ao reabrir **Networks** e em
`limactl network list`.

**Acceptance Scenarios**:

1. **Given** o ambiente Lima pronto (`Ready`), **When** o usuário observa a barra superior, **Then** vê
   o ícone **Networks** no grupo de utilitários à direita, ao lado de **Disks** e antes de **Refresh**;
   quando o ambiente não está pronto (setup ou carregamento), o ícone fica desabilitado.
2. **Given** o ícone **Networks** acionado, **When** o diálogo modal abre, **Then** carrega a lista de
   redes sob demanda (funcionando tanto no Lima 2.0.0 quanto no 2.3.0), exibe a lista à esquerda e os
   detalhes da rede selecionada à direita (modo, classificação `Default` ou `Custom`, gateway/máscara/
   faixa DHCP ou interface, instâncias que a referenciam, botão **CLI** e notas de **Network
   information**), além do botão **Refresh**.
3. **Given** o diálogo **Networks** aberto, **When** o usuário aciona **New network**, **Then** o painel
   direito do próprio modal exibe o formulário de uma rede `user-v2`, com nome, **Gateway (CIDR)**, a
   explicação do modo e da limitação aos modos que não exigem root, e o comando equivalente pronto para
   copiar.
4. **Given** um nome inválido, vazio ou já existente, um CIDR IPv4 inválido (ou endereço de rede/
   broadcast em vez de um endereço de host da sub-rede) ou uma sub-rede que se sobrepõe a outra rede já
   existente no Lima, **When** o usuário edita o formulário, **Then** o motivo aparece abaixo do campo e
   **Create** fica desabilitado.
5. **Given** dados válidos no formulário **New network**, **When** o usuário aciona **Create**, **Then**
   o modal fecha, a operação é revalidada antes de rodar, aparece na **Activity** (`Type: Network`,
   `Action: Create`) e só termina como concluída depois que uma nova listagem do Lima confirma a rede.
6. **Given** o diálogo **Networks** aberto (nos detalhes ou no formulário), **When** o usuário
   pressiona `Esc` ou aciona **Close**, **Then** nada é alterado, o diálogo fecha e o foco volta ao
   ícone **Networks**.

---

### User Story 2 - Attach and Detach Lima Networks on Stopped Instances and View Network Tab (Priority: P1)

O usuário abre **Edit** em uma instância desligada, conecta ou desconecta redes do Lima (podendo
compartilhar a mesma rede entre várias VMs) sem perder opções avançadas do YAML, e consulta as redes
da instância na nova aba **Network** do painel de detalhes.

**Why this priority**: Conectar VMs às redes do Lima e visualizar a conectividade de cada instância
entrega o fluxo completo de rede sem exigir edição manual de `lima.yaml`.

**Independent Test**: Em uma instância desligada, abrir **Edit**, conectar uma rede `user-v2`, salvar e
confirmar na **Activity**, em `limactl list --json` e na aba **Network** do painel de detalhes que a
rede, a interface no convidado e o MAC aparecem; em seguida desconectá-la preservando outra entrada de
rede com opções personalizadas.

**Acceptance Scenarios**:

1. **Given** uma instância selecionada na janela principal, **When** o usuário observa o quadro de abas
   do painel de detalhes, **Then** vê a aba **Network** ao lado de **Overview** e **Storage** (com a
   contagem no título quando houver redes configuradas, como **Network (1)**), exibindo o acesso SSH
   no host e cada rede configurada na instância (nome/tipo, interface no convidado e endereço MAC).
2. **Given** uma instância `Stopped`, **When** o usuário abre **Edit**, **Then** vê na seção
   **Networks** a escolha **Lima connection (eth0)**, com a rede *user-mode* padrão e as redes
   `user-v2` do Lima (lidas sob demanda), e a atual selecionada; uma rede usada por outra instância
   continua disponível (redes conectam várias VMs).
3. **Given** uma instância com uma rede `shared`, `host` ou `bridged` conectada pela CLI, **When** o
   usuário abre **Edit**, **Then** a rede aparece marcada em **Other networks (connected with the Lima
   CLI)**, somente para ser desconectada, por exemplo quando impede a instância de ligar.
4. **Given** mudanças em **Networks** (isoladamente ou combinadas com outras mudanças), **When** o
   usuário confirma **Save**, **Then** somente as redes escolhidas/desmarcadas são adicionadas
   ou removidas em `.networks`, preservando intactas outras entradas e opções configuradas fora da
   aplicação (`macAddress`, `interface`, `metric`, `vzNAT`, `socket`, `vnl`), e a operação só termina
   como concluída quando uma nova listagem confirma as redes da instância.
5. **Given** uma instância que utiliza uma rede `user-v2` ou uma rede privilegiada (`shared`, `host`,
   `bridged`), **When** o usuário a seleciona, **Then** **Instance information** informa os pontos de
   atenção relevantes (como resolução `lima-<nome>.internal.` no `user-v2`, ou que um modo privilegiado
   exige preparação com root fora da aplicação e pode ser desconectado em **Edit**).

---

### User Story 3 - Safely Delete an Unused Custom Network (Priority: P2)

O usuário exclui uma rede personalizada de que não precisa mais, somente quando ela não é uma das
redes padrão do Lima e não está referenciada por nenhuma instância, confirmando pela digitação do nome.

**Why this priority**: Como `limactl network delete` exige `--force` e não protege redes padrão nem
redes em uso por VMs, a aplicação precisa garantir que a exclusão nunca quebre o ambiente nem as
instâncias existentes.

**Independent Test**: Selecionar a rede padrão `user-v2` e uma rede personalizada conectada a uma VM
desligada, verificando que **Delete** fica desabilitado em ambos os casos com explicação; desconectar a
rede personalizada em **Edit**, excluí-la no **Network Manager** digitando o nome e confirmar sua
remoção na **Activity** e na listagem.

**Acceptance Scenarios**:

1. **Given** uma das 4 redes padrão do Lima (`user-v2`, `shared`, `host`, `bridged`), **When** o
   usuário a seleciona no **Network Manager**, **Then** **Delete** fica desabilitado e **Network
   information** explica que redes padrão do Lima não podem ser excluídas.
2. **Given** uma rede personalizada referenciada em `networks` de uma ou mais instâncias (em qualquer
   estado, inclusive `Stopped`), **When** o usuário a seleciona no **Network Manager**, **Then**
   **Delete** fica desabilitado e **Network information** lista essas instâncias orientando a
   desconectar a rede em **Edit** antes de excluir.
3. **Given** uma rede personalizada sem referência em nenhuma instância observada, **When** o usuário
   aciona **Delete**, **Then** abre uma confirmação exigindo a digitação exata do nome da rede,
   exibindo o comando equivalente (`limactl network delete --force <nome>`, com nota de que o Lima
   exige `--force` nesse comando) e mantendo **Cancel** como escolha padrão.
4. **Given** a confirmação concluída com o nome exato da rede, **When** a operação executa, **Then**
   a confirmação e o **Network Manager** fecham, a elegibilidade é revalidada em novas listagens de
   redes e de instâncias antes da execução, a operação aparece na **Activity** (`Type: Network`,
   `Action: Delete`) e só termina como concluída quando uma nova listagem confirma que a rede não
   existe mais.

---

### User Story 4 - Track Network Operations in Activity and Update Help (Priority: P2)

O usuário acompanha operações de rede na área **Activity** com `Type: Network` (isoladas de instâncias
e discos de mesmo nome) e encontra o ícone **Networks** documentado no diálogo **Help**.

**Why this priority**: Mantém consistência visual e operacional com `Instance` e `Disk` na **Activity**
e preserva a documentação da barra superior sem tooltips.

**Independent Test**: Executar uma operação em uma rede com o mesmo nome de uma instância ou disco,
conferir `Type: Network` e o resumo da **Activity** em `800 × 600` e `1024 × 768`, e abrir **Help**
para verificar a legenda do ícone **Networks**.

**Acceptance Scenarios**:

1. **Given** uma operação de criação ou exclusão de rede, **When** o usuário observa a **Activity**,
   **Then** a coluna `Type` exibe `Network`, `Name` exibe o nome da rede e `Action` exibe `Create` ou
   `Delete`, e o resumo recolhido prefixa `Network <nome>`.
2. **Given** uma instância, um disco e uma rede com o mesmo nome, **When** uma operação está ativa na
   rede, **Then** ela não bloqueia nem sobrescreve o histórico da instância ou do disco de mesmo nome.
3. **Given** o diálogo **Help** aberto, **When** o usuário consulta a legenda da barra superior,
   **Then** encontra o ícone **Networks** documentado ao lado de **Disks**, **Refresh**, **Settings** e
   **Help**.

---

### Edge Cases

- **Lima 2.0.0 sem campo `name` em `limactl network list --json`**: a aplicação obtém os nomes de
  forma confiável combinando com a saída tabular de `limactl network list` quando `name` vier vazio no
  JSON; se as duas saídas divergirem ou falharem, a leitura falha de forma explícita (nunca retorna
  lista parcial nem inventa nomes).
- **Sobreposição de sub-rede com tamanhos de prefixo diferentes** (ex.: `192.168.42.1/24` vs
  `192.168.0.1/16`, ou colisão com `192.168.104.0/24`, `192.168.105.0/24`, `192.168.106.0/24` e com a
  rede *user-mode* padrão `192.168.5.0/24`): bloqueada antes da execução, informando qual rede ou faixa
  conflita.
- **Gateway CIDR com IP igual ao endereço de rede ou broadcast** (ex.: `192.168.42.0/24` ou
  `192.168.42.255/24`) ou prefixo inválido (`< /8` ou `> /30`) ou IPv6: recusado inline no formulário
  com explicação clara.
- **Mudança de estado entre abrir o modal e confirmar**: se a rede passar a existir ou sua sub-rede
  passar a conflitar (ao criar), ou se a rede deixar de existir ou passar a ser referenciada por uma
  instância (ao excluir), a revalidação descarta a operação (`Discarded`) na **Activity** sem executar
  o comando.
- **Falha na listagem de redes**: nunca é interpretada como "nenhuma rede existe". No **Network
  Manager**, exibe o erro estruturado com botão **Try again** e desabilita criação e ações; no **Edit**
  da instância, informa que as redes não puderam ser lidas e mantém as redes atuais da instância
  inalteradas.
- **Falha na listagem de instâncias ou instância com configuração desconhecida ao avaliar `Delete`**:
  se o inventário de instâncias não estiver disponível na abertura ou na revalidação, ou se alguma
  instância estiver com `NetworksKnown == false` (por exemplo, `Broken` ou YAML inválido que pode ainda
  referenciar a rede), `Delete` é bloqueado/descartado por segurança (fail-safe).
- **Rede referenciada no YAML da instância e excluída fora da aplicação**: quando o Lima ainda reportar
  `config.networks` (ou se a rede ausente estiver listada), **Edit** mostra `<nome> (missing)` marcada
  para permitir desmarcá-la; se o Lima omitir `config` inteiro por erro de validação, **Edit** informa
  que as redes da instância são desconhecidas e não podem ser alteradas ali.
- **Instância com redes não gerenciadas por `limactl network`** (ex.: `vzNAT: true`, `socket`, `vnl`
  configuradas manualmente no YAML): aparecem na aba **Network** do painel de detalhes e são
  preservadas intactas quando o usuário conecta ou desconecta redes `lima:<nome>` em **Edit**.
- **Duas edições concorrentes ou operação de exclusão de rede enquanto uma edição anexa a mesma rede**:
  se uma edição ativa estiver anexando uma rede (`RequireNetworks`), `Delete` dessa rede fica bloqueado
  até a edição terminar, e a revalidação do **Edit** confirma que toda rede em `AttachNetworks` ainda
  existe em `limactl network list`.
- **Rede com nome inválido criada fora da aplicação** (ex.: `lima:bad` no YAML): exibida na listagem,
  mas ações e comando CLI ficam desabilitados com explicação, nunca passando o nome ao `limactl`.
- **Janela mínima (`800 × 600`) e padrão (`1024 × 768`)**: a barra superior com **Disks** e
  **Networks**, o modal **Networks**, o diálogo **Edit** com **Additional disks** e **Networks**, o
  quadro de detalhes com 3 abas (**Overview**, **Storage**, **Network**) e a **Activity** cabem sem
  cortar controles nos temas claro e escuro.

## Requirements *(mandatory)*

### Functional Requirements

#### Entry Point and Network Manager Dialog

- **FR-001**: A barra superior MUST incluir o botão somente ícone **Networks** no grupo de recursos
  globais à direita, ao lado de **Disks** e antes de **Refresh** (`[Disks] [Networks] | [Refresh] ...`),
  com ícone original em SVG de nós de rede conectados (sem reproduzir material de terceiros). O botão
  MUST ficar desabilitado enquanto o ambiente Lima não estiver `Ready` e MUST ser documentado na
  legenda da barra superior no diálogo **Help**.
- **FR-002**: Acionar **Networks** MUST abrir o diálogo modal **Networks** sobre a janela principal, no
  padrão mestre-detalhe (lista de redes à esquerda e detalhes/formulário à direita), com botão
  **Refresh**, botão **Close** e suporte completo a teclado (`Esc` fecha e devolve o foco ao botão
  **Networks**). Acionar **Networks** com o diálogo já aberto MUST NOT abrir uma segunda cópia, e
  mudanças de ambiente MUST fechar o diálogo com segurança.
- **FR-003**: A listagem de redes MUST ser lida sob demanda fora da goroutine da interface (nunca no
  polling automático de instâncias), suportando tanto o Lima **2.3.0** (`limactl network list --json`)
  quanto o Lima **2.0.0** (onde `--json` omite `name`, reconciliando com `limactl network list`), e
  distinguindo carregamento, lista vazia, redes presentes e falha de observação (com botão **Try
  again**). Uma falha de leitura MUST NOT ser interpretada como ausência de redes.
- **FR-004**: O **Network Manager** MUST listar somente as redes `user-v2`, as únicas que a aplicação
  cria e conecta, com a nota de que redes de outros modos são gerenciadas pela CLI do Lima quando
  existir alguma. As redes ocultas MUST continuar valendo na validação de nome e de sub-rede. Para a
  rede selecionada, MUST exibir nome, classificação (`Default` ou `Custom`) no título, a sub-rede em
  CIDR, o gateway e DNS reais (2º endereço), instâncias que a referenciam em `networks` (`Configured on`), botão **Delete**,
  botão **CLI** e o quadro **Network information** com a descrição do modo, a orientação de uso no
  **Edit** e os motivos de ações indisponíveis. Campos sem informação útil (modo, máscara, fim da faixa
  DHCP) MUST NOT ser exibidos.

#### Network Lifecycle Operations (`create`, `delete`)

- **FR-005**: O formulário **New network** MUST abrir no painel direito do próprio modal **Networks**
  (sem empilhar outro modal de formulário), com botão **Cancel** para voltar aos detalhes da rede
  selecionada, a explicação do modo `user-v2`, a nota de que os modos `shared`, `host` e `bridged`
  exigem root e são configurados pela CLI do Lima, e a pré-visualização do comando `limactl network
  create` equivalente pronto para copiar. A aplicação MUST criar somente redes `user-v2`.
- **FR-006**: Na criação de rede (**New network**), a aplicação MUST:
  - validar o nome com a mesma regra segura de identificadores do Lima (`ValidateName`: letras e
    números separados por `.`, `_` ou `-`, até 76 caracteres, sem colisão com rede existente);
  - exigir **Subnet (CIDR)** IPv4 com o endereço da rede (ex.: `10.0.0.0/24`) e prefixo entre `/8` e
    `/30`, **sem sobreposição** com a sub-rede de nenhuma rede existente no Lima (inclusive as não
    exibidas) nem com a sub-rede reservada `192.168.5.0/24` da rede *user-mode* padrão do Lima;
  - mostrar **Gateway and DNS (set by Lima)**, preenchido com o 2º endereço da sub-rede e sem edição,
    porque o Lima escolhe o gateway (research R13);
  - passar `--mode=user-v2` explicitamente e a própria sub-rede em `--gateway` ao `limactl`.
- **FR-007**: **Delete** MUST ficar disponível somente para redes com nome válido que **não** sejam uma
  das 4 redes padrão do Lima (`user-v2`, `shared`, `host`, `bridged`), não tenham operação ativa na
  rede, não estejam sendo anexadas por uma edição em andamento e, com o inventário de instâncias lido e
  com `NetworksKnown == true` em todas as instâncias observadas, não sejam referenciadas em `networks`
  de nenhuma instância (inclusive `Stopped`). Quando bloqueado, **Network information** MUST explicar o
  motivo e, se houver instâncias conectadas, listá-las orientando a desconectar em **Edit** antes.
- **FR-008**: **Delete** MUST abrir um diálogo de confirmação exigindo a digitação exata do nome da
  rede, exibindo o comando equivalente (`limactl network delete --force <nome>`) com nota explicando
  que o Lima exige a flag `--force` para excluir redes, e mantendo **Cancel** como escolha padrão.
- **FR-009**: Ao confirmar `Create` ou `Delete` de uma rede, os diálogos de rede MUST fechar para que o
  usuário acompanhe a operação na **Activity**. Antes da execução, a aplicação MUST revalidar a
  elegibilidade em novas listagens de redes (e de instâncias para `Delete`, exigindo também que todas
  as instâncias tenham `NetworksKnown == true`); se alguma condição falhar ou a observação falhar, a
  operação MUST ser descartada (`Discarded`) sem executar o comando.
- **FR-010**: Todo comando `limactl network` MUST ser executado com argumentos explícitos e separados,
  usando `--` antes do nome da rede, sem shell, fora da goroutine da interface e com redação de
  caminhos pessoais em diagnósticos e logs. O sucesso MUST ser confirmado por uma nova listagem de
  redes após o comando terminar (presença da rede com o modo esperado no `Create`; ausência da rede no
  `Delete`); sem confirmação dentro da janela prevista, a operação MUST terminar como `Unconfirmed`,
  nunca como sucesso.

#### Attaching and Detaching Networks on Instances and Details Tab

- **FR-011**: A leitura de instâncias (`limactl list --json`) MUST decodificar as entradas de
  `config.networks` de cada instância (`lima`, `interface`, `macAddress`, `metric`, `vzNAT`, `socket`,
  `vnl`), preservando a distinção entre instância sem redes adicionais e instância cuja configuração
  não foi informada (`NetworksKnown`).
- **FR-012**: O quadro do meio do painel de detalhes da instância MUST incluir a terceira aba
  **Network**, ao lado de **Overview** e **Storage** (conforme previsto na
  [019](../019-instance-tabs/spec.md)), mantendo a navegação por teclado e a altura fixa do quadro. O
  título da aba MUST informar a quantidade de interfaces, sempre ao menos 1 pela `eth0` (ex.:
  **Network (2)** com uma `bridged`); uma `user-v2` que é a `eth0` conta uma vez. Enquanto a
  configuração ou o modo de uma rede for desconhecido, o título MUST NOT mostrar número. O conteúdo MUST exibir cada interface da instância, a `eth0` primeiro (a conexão do Lima: a rede
  *user-mode* padrão ou a primeira `user-v2`), com o nome da rede e a sub-rede, o IPv4 informado pelo
  próprio convidado enquanto a instância está ligada (lido uma vez por seleção e de novo no
  **Refresh**), o gateway quando o Lima o define (2º endereço da sub-rede) e, havendo mais de uma
  interface, qual leva a rota padrão (menor métrica); além do acesso SSH e do *hostname*. MUST NOT
  exibir o MAC e a métrica da configuração, que não informam o que a instância usa (research R10,
  R15).
- **FR-013**: O diálogo **Edit** de instâncias `Stopped` MUST incluir a seção **Networks**, lendo as
  redes do Lima sob demanda ao abrir. A seção MUST oferecer a escolha única **Lima connection (eth0)**,
  com a rede *user-mode* padrão e cada rede `user-v2` com nome válido (a atual selecionada), permitindo
  que várias instâncias compartilhem a mesma rede. As demais redes conectadas à instância (modos
  `shared`, `host` e `bridged`, uma `user-v2` extra ou uma rede ausente, `<nome> (missing)`) MUST
  aparecer marcadas em **Other networks (connected with the Lima CLI)**, somente para serem
  desmarcadas; a aplicação MUST NOT conectar redes desses modos. Trocar a conexão do Lima enquanto uma
  `user-v2` extra estiver marcada MUST ser recusado com explicação, porque o Lima usaria a primeira
  `user-v2`. Se a listagem de redes falhar ao abrir **Edit**, a seção MUST informar a falha e manter as
  redes atuais da instância inalteradas.
- **FR-014**: Ao salvar alterações de **Networks** em **Edit** (isoladamente ou combinadas com outras
  mudanças), a aplicação MUST aplicar apenas as redes adicionadas e removidas usando expressões `--set`
  sobre `.networks` em `limactl edit` / `limactl rename`, MUST preservar intactas as demais entradas de
  `.networks` e suas opções existentes no YAML (`macAddress`, `interface`, `metric`, `vzNAT`, `socket`,
  `vnl`), MUST revalidar antes da execução que as redes a conectar ainda existem no Lima e são `user-v2`, MUST mostrar
  o comando equivalente pronto para copiar e MUST confirmar a lista resultante de redes na nova
  listagem de instâncias após o comando.
- **FR-019**: O disco raiz MUST aparecer no topo da seção **Disks** do **Edit**, marcado e
  desabilitado, com o tamanho alocado e a nota de que o tamanho se altera em **Disk GiB**, e na aba
  **Storage** (**Root disk**). Ele MUST NOT poder ser desanexado. O título **Storage (N)** MUST contar o
  disco raiz junto dos adicionais, sempre ao menos 1, e MUST NOT mostrar número enquanto os discos
  adicionais forem desconhecidos. Este requisito altera o FR-004 da [019](../019-instance-tabs/spec.md).
- **FR-015**: **Instance information** (`Good to know`) MUST exibir notas contextuais quando a
  instância selecionada tiver redes configuradas: informando que redes `user-v2` permitem comunicação
  entre VMs via `lima-<nome>.internal.` (e substituem a rede *user-mode* padrão) e avisando quando a
  instância usa modos privilegiados (`shared`, `host`, `bridged`), que exigem preparação com root fora
  da aplicação (`limactl sudoers`) e podem ser desconectados em **Edit** se a instância não ligar
  (incluindo o aviso de Lima < 2.3.0 no Linux).

#### Activity Panel and Quality Constraints

- **FR-016**: O painel **Activity** e o `Tracker` MUST suportar `TargetNetwork` (`Type: Network`),
  isolando concorrência por par `(Type, Name)` entre `Instance`, `Disk` e `Network`, prefixando
  `Network <nome>` no resumo recolhido e registrando `type: "network"` no log estruturado.
- **FR-017**: A barra superior com **Disks** e **Networks**, o diálogo modal **Networks**, o diálogo
  **Edit** com **Disks** e **Networks**, o painel de detalhes com 3 abas (**Overview**,
  **Storage**, **Network**) e a área **Activity** MUST caber em **800 × 600** e **1024 × 768**, nos
  temas claro e escuro, sem cortar controles.
- **FR-018**: A integração com `limactl network` e `config.networks` MUST possuir testes de contrato
  baseados em saídas reais anonimizadas (incluindo a diferença do `list --json` sem `name` no 2.0.0) e
  testes de integração cobrindo o Lima **2.0.0** e o **2.3.0**.

### Key Entities *(include if feature involves data)*

- **Network**: rede gerenciada pelo Lima (`limactl network`), identificada pelo nome, com modo
  (`user-v2`, `shared`, `host`, `bridged`), endereço de gateway IPv4, máscara (`netmask`), fim da faixa
  DHCP (`dhcpEnd`), interface do host (`interface`, para `bridged`) e indicação se é uma rede padrão do
  Lima (`BuiltIn`).
- **Instance Network Attachment**: entrada em `config.networks` de uma instância, identificando uma
  rede nomeada do Lima (`Lima`) ou outro tipo de rede configurada fora da aplicação (`VZNAT`, `Socket`,
  `VNL`), além da interface no convidado (`Interface`) e do endereço MAC (`MACAddress`).
- **Network Operation**: solicitação de ação sobre uma rede (`Create`, `Delete`) executada via
  `limactl network`, revalidada antes da execução, acompanhada na **Activity** (`Type: Network`) e
  confirmada por nova listagem.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes de integração no Lima **2.0.0** e **2.3.0**, listar redes (incluindo o
  fallback de nomes no 2.0.0), criar redes personalizadas, conectar e desconectar redes em uma
  instância desligada (preservando opções avançadas de outras redes) e excluir redes personalizadas
  funcionam ponta a ponta e confirmam o estado observado no Lima.
- **SC-002**: Em 100% dos cenários de segurança — exclusão das 4 redes padrão (`user-v2`, `shared`,
  `host`, `bridged`), exclusão de rede referenciada por instância `Stopped` ou `Running`, exclusão com
  inventário de instâncias indisponível ou com `NetworksKnown == false`, criação com nome inválido ou
  duplicado, criação com gateway CIDR inválido ou sub-rede sobreposta, conexão de rede que não seja
  `user-v2` — nenhum comando que altere a rede ou a instância é executado e o
  motivo é explicado ao usuário.
- **SC-003**: Nenhuma operação de rede cujo efeito não apareça na listagem seguinte do Lima é reportada
  como sucesso.
- **SC-004**: O usuário vê as redes de uma instância selecionada com no máximo um clique na aba
  **Network** (e sabe quantas redes adicionais ela tem pelo título da aba), cria uma nova rede em até 3
  interações após abrir **Networks** e conecta uma rede em **Edit** com um clique na caixa da rede e
  **Save**.
- **SC-005**: Operações simultâneas ou sequenciais em uma instância, um disco e uma rede com o mesmo
  nome aparecem separadas e sem ambiguidade na **Activity** (`Type: Instance`, `Type: Disk`,
  `Type: Network`), sem interferir na disponibilidade uns dos outros.
- **SC-006**: A barra superior, o modal **Networks**, o diálogo **Edit**, o painel de detalhes com 3
  abas e a **Activity** cabem em **800 × 600** e **1024 × 768** nos temas claro e escuro, e
  **Networks** fecha devolvendo o foco ao botão da barra superior em 100% das vezes.
- **SC-007**: 100% dos quality gates (`make verify`) permanecem aprovados, com cobertura mínima de 80%
  no código novo.

## Assumptions

- A seleção de redes durante **New instance** e o gerenciamento de *port forwarding* ou `limactl
  tunnel` ficam fora desta especificação e serão tratados em especificações futuras.
- A aplicação nunca executa `sudo` nem grava `/etc/sudoers.d/lima` (Princípio I da constituição). Os
  modos `shared`, `host` e `bridged` são criados e conectados somente pela CLI do Lima, após a
  preparação com root descrita na documentação do Lima.
- A operação **Edit** continua exigindo instância `Stopped`; conectar ou desconectar redes com a
  instância em execução não é suportado.
- Os textos da interface continuam em inglês; a documentação e os artefatos do Spec Kit seguem o
  Princípio IX (títulos e identificadores em inglês, conteúdo em português do Brasil).
- A plataforma validada continua sendo Linux AMD64 com QEMU; macOS e Windows continuam considerados na
  arquitetura e validados por `go vet` multiplataforma.
- A documentação do produto (`README.md`, `CHANGELOG.md`, `docs/architecture.md` e
  `docs/learning/018-network-management.md`) será atualizada junto com a implementação.
