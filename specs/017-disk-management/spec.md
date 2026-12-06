# Feature Specification: Disk Management

**Feature Branch**: `017-disk-management`

**Created**: 2026-12-02

**Status**: Approved (2026-12-02)

**Input**: Gerenciar discos do Lima (`limactl disk`: listar, criar, redimensionar, excluir e destravar)
em um diálogo modal acessível por um novo ícone na barra superior, e permitir anexar e desanexar
discos adicionais no diálogo **Edit** de instâncias desligadas, estendendo o painel **Activity** com
as colunas `Time | Type | Name | Action | Status | Duration`.

## Clarifications

### Session 2026-12-02

- Q: Onde o gerenciamento de discos deve viver na interface? → A: Novo ícone **Disks** na barra
  superior à direita (antes de **Refresh**), abrindo um diálogo modal mestre-detalhe no mesmo padrão
  de **Settings**; formulários de criação e redimensionamento abrem no painel direito do próprio
  modal (sem empilhar um segundo modal de formulário), confirmações destrutivas abrem em um único
  overlay e, ao confirmar qualquer operação de disco, o modal fecha para acompanhamento na
  **Activity**.
- Q: (revisão na validação, 2026-12-03) O ícone da barra superior ficou claro? → A: Não. O ícone
  **Disks** MUST representar um disco (disco rígido, desenho original do projeto) e MUST ser separado
  de **Refresh** por uma divisória.
- Q: Qual o escopo desta entrega em relação a `import` e a anexar discos em VMs? → A: Ciclo ponta a
  ponta com `list`, `create`, `resize`, `delete` e `unlock` no **Disk Manager**, mais anexar e
  desanexar discos adicionais somente no diálogo **Edit** de instâncias desligadas (e visualização
  nos detalhes/informações da VM). `limactl disk import` e seleção de discos em **New instance**
  ficam para especificações futuras.
- Q: Oferecer seletor de formato (`qcow2`/`raw`) e qual unidade usar para tamanho? → A: Sem seletor
  de formato na criação (usar o padrão do Lima e exibir o formato real retornado pela listagem);
  tamanhos em **GiB inteiros** (`1 GiB` mínimo na criação; estritamente crescente no
  redimensionamento), com aviso de espaço livre no diretório do Lima.
- Q: Como tratar a exclusão de disco referenciado por instância desligada e como exibir operações de
  disco na **Activity**? → A: **Bloquear** `Delete` enquanto qualquer instância (mesmo `Stopped`)
  referenciar o disco em `additionalDisks`, orientando a desanexar antes em **Edit**; leitura de
  discos sob demanda (ao abrir **Disks** ou **Edit**, sem polling contínuo); estender a **Activity**
  para as colunas `Time | Type | Name | Action | Status | Duration` (substituindo o FR-002 da
  [003](../003-activity-panel/spec.md) sem reescrevê-la).

## Background

No Lima, discos adicionais (`limactl disk`) são recursos independentes das instâncias: sobrevivem à
exclusão de uma VM, podem ser reaproveitados entre instâncias desligadas e são montados por padrão em
`/mnt/lima-<nome>` quando referenciados em `additionalDisks`. Hoje o gerenciamento desses discos exige
usar a CLI do Lima diretamente.

Testes diretos no Lima **2.0.0** e **2.3.0** mostraram comportamentos que a especificação precisa
tratar explicitamente:

- `limactl disk list --json` retorna um objeto JSON por linha com `name`, `size`, `format`, `dir`,
  `instance`, `instanceDir` e `mountPoint`, com contrato idêntico nas duas versões;
- nomes de disco seguem exatamente a mesma regra de identificador das instâncias;
- `--size` exige unidade (`GiB`, `MiB`); números sem unidade são interpretados em bytes e `--size 0`
  termina com sucesso mas cria um arquivo inválido que quebra a listagem e a exclusão seguintes;
- no ambiente Linux com `qemu-img`, `limactl disk create --format raw` ainda gera um disco `qcow2`;
  sem `qemu-img`, o fallback nativo gera `raw` — portanto somente a listagem informa o formato real;
- `limactl disk resize` aceita apenas crescimento, porém **não verifica** se o disco está travado por
  uma instância (`in_use_by`), podendo alterar uma imagem em uso;
- `limactl disk unlock` remove a trava **sem verificar** se a instância associada ainda está em
  execução; destravar um disco em uso ativo permite montagem simultânea por outra VM e corrupção de
  dados;
- `limactl disk delete` sem `--force` recusa discos travados, mas permite excluir discos
  referenciados em `additionalDisks` de instâncias `Stopped` (que falharão ao iniciar depois) e
  retorna sucesso com aviso para nomes inexistentes;
- `limactl list --json` informa `additionalDisks` em ambas as versões (normalizando inclusive a forma
  curta `- "nome"` do YAML), e `limactl edit --set` / `limactl rename --set` permitem anexar e
  desanexar entradas específicas preservando intactos outros discos e suas opções avançadas
  (`format`, `fsType`, `mount`, `mountPoint`).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Open Disk Manager and Create Disks (Priority: P1)

O usuário abre o **Disk Manager** pelo novo ícone **Disks** na barra superior, consulta os discos
existentes com seus detalhes (tamanho virtual, formato real, ponto de montagem, trava e instâncias
que o referenciam) e cria um novo disco escolhendo nome e tamanho em GiB.

**Why this priority**: Listar e criar discos é a base de todo o gerenciamento de armazenamento; sem
isso não há discos para anexar, redimensionar ou administrar.

**Independent Test**: Abrir **Disks** pela barra superior, conferir a lista vazia ou populada, criar
um disco de teste e confirmar que a operação é acompanhada na **Activity** e que o disco aparece ao
reabrir **Disks** e em `limactl disk list`.

**Acceptance Scenarios**:

1. **Given** o ambiente Lima pronto (`Ready`), **When** o usuário observa a barra superior, **Then**
   vê o ícone **Disks** no grupo de utilitários à direita, imediatamente antes de **Refresh**; quando
   o ambiente não está pronto (setup ou carregamento), o ícone fica desabilitado.
2. **Given** o ícone **Disks** acionado, **When** o diálogo modal abre, **Then** carrega a lista de
   discos sob demanda (mostrando carregamento, estado vazio ou falha com opção de tentar de novo),
   exibe a lista à esquerda e os detalhes do disco selecionado à direita (tamanho virtual, formato
   real informado pelo Lima, ponto de montagem padrão, trava atual, instâncias que o referenciam e
   diretório com a pasta pessoal redigida como `~`), além do botão **Refresh** e **CLI**.
3. **Given** o diálogo **Disks** aberto, **When** o usuário aciona **New disk**, **Then** o painel
   direito do próprio modal exibe o formulário com nome, tamanho em GiB (mínimo `1`), aviso quando o
   tamanho ultrapassa o espaço livre em `LIMA_HOME` e o comando equivalente pronto para copiar.
4. **Given** um nome inválido, vazio ou já usado por outro disco, ou um tamanho inválido (`< 1 GiB`
   ou fora do limite), **When** o usuário edita o formulário, **Then** o motivo aparece abaixo do
   campo e **Create** fica desabilitado.
5. **Given** dados válidos no formulário **New disk**, **When** o usuário aciona **Create**, **Then**
   o modal fecha, a operação é revalidada, executada e acompanhada na **Activity** (`Type: Disk`,
   `Action: Create`) e só termina como concluída depois que uma nova listagem do Lima confirma o
   disco.
6. **Given** o diálogo **Disks** aberto (nos detalhes ou em um formulário), **When** o usuário
   pressiona `Esc` ou aciona **Close**, **Then** nada é alterado, o diálogo fecha e o foco volta ao
   ícone **Disks**.

---

### User Story 2 - Attach and Detach Additional Disks in Stopped Instances (Priority: P1)

O usuário abre **Edit** em uma instância desligada, anexa ou desanexa discos adicionais do Lima e vê
os discos anexados refletidos nos detalhes da instância, sem perder opções avançadas configuradas
fora da aplicação.

**Why this priority**: Criar um disco sem poder conectá-lo a uma VM pela aplicação não entrega o
fluxo completo ao usuário.

**Independent Test**: Com um disco criado e uma instância desligada, anexar o disco em **Edit**,
confirmar na **Activity** e em `limactl list --json` que o disco foi anexado (e aparece nos detalhes
da VM); em seguida desanexá-lo em **Edit** e confirmar que configurações personalizadas de outro
disco pré-existente no YAML foram preservadas.

**Acceptance Scenarios**:

1. **Given** uma instância `Stopped`, **When** o usuário abre **Edit**, **Then** vê a seção
   **Additional disks** listando os discos existentes no Lima (lidos sob demanda), com os já anexados
   à instância marcados, além de uma nota informando que o Lima formata discos vazios em `ext4` e os
   monta em `/mnt/lima-<nome>` por padrão.
2. **Given** uma instância desligada cujo YAML referencia um disco que não existe mais no Lima,
   **When** o usuário abre **Edit**, **Then** esse disco aparece marcado com indicação de ausente
   (`Missing`) para que o usuário possa desmarcá-lo e desanexá-lo.
3. **Given** discos marcados ou desmarcados em **Edit** (isoladamente ou junto com mudanças de nome,
   CPUs, memória, disco raiz, compartilhamento ou tela gráfica), **When** o usuário revisa o
   formulário, **Then** o comando equivalente mostra as alterações necessárias e **Save** fica
   habilitado somente quando há mudança válida.
4. **Given** a confirmação de **Save**, **When** o Lima conclui a edição, **Then** somente os discos
   marcados/desmarcados são adicionados ou removidos em `additionalDisks`, preservando intactos os
   demais discos e quaisquer opções configuradas fora da aplicação (`format`, `fsType`, `mount`,
   `mountPoint`), e a operação só termina como concluída quando uma nova listagem confirma a lista de
   discos da instância.
5. **Given** uma instância selecionada na janela principal que possui discos adicionais configurados,
   **When** o usuário observa o painel de detalhes / **Instance information**, **Then** vê quais
   discos adicionais estão configurados nela e seus pontos de montagem.

---

### User Story 3 - Resize an Unused Disk (Priority: P2)

O usuário aumenta o tamanho virtual de um disco que não está em uso, acompanhando a confirmação na
**Activity**.

**Why this priority**: Permite expandir armazenamento de dados sem recriar o disco, complementando o
fluxo principal de P1.

**Independent Test**: Selecionar um disco destravado de `1 GiB` no **Disk Manager**, redimensioná-lo
para `2 GiB` e confirmar na **Activity**, ao reabrir **Disks** e em `limactl disk list --json` que o
tamanho passou a `2 GiB`.

**Acceptance Scenarios**:

1. **Given** um disco destravado (`instance == ""`) sem operação ativa nele, **When** o usuário aciona
   **Resize**, **Then** o painel direito do modal exibe o tamanho atual, o campo de novo tamanho em
   GiB (exigindo valor estritamente maior que o tamanho atual arredondado para cima em GiB), aviso de
   espaço livre quando aplicável, nota de que apenas o disco virtual cresce e o comando equivalente
   pronto para copiar.
2. **Given** um valor menor ou igual ao tamanho atual, inválido ou fora do limite, **When** o usuário
   digita no campo, **Then** o motivo aparece abaixo do campo e **Resize** fica desabilitado.
3. **Given** um disco travado por uma instância (`instance != ""`), **When** o usuário seleciona esse
   disco no **Disk Manager**, **Then** **Resize** fica desabilitado e **Disk information** explica
   que o disco precisa estar destravado / sem uso antes de redimensionar.
4. **Given** um tamanho válido confirmado em **Resize**, **When** a operação executa, **Then** o
   modal fecha, a operação é revalidada antes de rodar, aparece na **Activity** (`Type: Disk`,
   `Action: Resize`) e só termina como concluída depois que uma nova listagem confirma o novo tamanho.

---

### User Story 4 - Delete an Unused and Unreferenced Disk (Priority: P2)

O usuário exclui permanentemente um disco de que não precisa mais, somente quando não está travado
nem referenciado por nenhuma instância, confirmando pela digitação do nome.

**Why this priority**: Permite liberar espaço em disco com proteção contra perda acidental de dados e
contra quebra de instâncias desligadas.

**Independent Test**: Tentar excluir um disco referenciado por uma instância desligada e verificar o
bloqueio com orientação; desanexá-lo em **Edit**, excluí-lo no **Disk Manager** digitando o nome e
confirmar que desaparece da listagem.

**Acceptance Scenarios**:

1. **Given** um disco travado por uma instância, **When** o usuário o seleciona no **Disk Manager**,
   **Then** **Delete** fica desabilitado e **Disk information** informa qual instância o mantém em
   uso.
2. **Given** um disco destravado mas ainda referenciado em `additionalDisks` de uma ou mais
   instâncias (mesmo `Stopped`), **When** o usuário o seleciona no **Disk Manager**, **Then**
   **Delete** fica desabilitado e **Disk information** lista essas instâncias orientando a desanexar
   o disco em **Edit** antes de excluir.
3. **Given** um disco destravado e sem referência em nenhuma instância, **When** o usuário aciona
   **Delete**, **Then** abre uma confirmação exigindo a digitação exata do nome do disco, avisando
   que os dados serão perdidos permanentemente, exibindo o comando equivalente (nunca `--force`) e
   com **Cancel** como escolha padrão.
4. **Given** a confirmação concluída com o nome exato do disco, **When** a operação executa, **Then**
   a confirmação e o **Disk Manager** fecham, a elegibilidade é revalidada antes da execução, a
   operação aparece na **Activity** (`Type: Disk`, `Action: Delete`) e só termina como concluída
   depois que uma nova listagem não exibe mais o disco.

---

### User Story 5 - Recover an Orphaned Disk Lock with Unlock (Priority: P3)

O usuário recupera um disco que ficou travado após o encerramento anormal ou parada forçada de uma
instância, sem nunca destravar um disco que esteja em uso por uma instância em execução.

**Why this priority**: É uma ação de recuperação de emergência, menos frequente que criar, anexar,
redimensionar ou excluir, mas essencial para o usuário não ficar preso ao terminal após falhas.

**Independent Test**: Simular uma trava órfã em um disco (associado a uma instância `Stopped` ou
inexistente) e confirmar que **Unlock** fica habilitado, pede confirmação e remove a trava; confirmar
também que, quando a instância associada está `Running`, **Unlock** permanece desabilitado com
explicação.

**Acceptance Scenarios**:

1. **Given** um disco travado cuja instância associada está `Running` ou com operação ativa na
   aplicação, **When** o usuário o seleciona no **Disk Manager**, **Then** **Unlock** fica
   desabilitado e **Disk information** explica que o disco está em uso ativo e não pode ser
   destravado com segurança.
2. **Given** um disco travado cuja instância associada está `Stopped`, `Broken` ou não existe mais no
   inventário observado, **When** o usuário o seleciona no **Disk Manager**, **Then** o disco exibe
   indicação clara de trava órfã e **Unlock** fica habilitado.
3. **Given** **Unlock** acionado em um disco com trava órfã, **When** o diálogo de confirmação abre,
   **Then** explica que a operação é recuperação de emergência para travas deixadas por parada
   forçada, mostra o comando equivalente pronto para copiar e mantém **Cancel** como escolha padrão.
4. **Given** a confirmação aceita, **When** a operação executa, **Then** os diálogos fecham, o estado
   do disco e da instância é revalidado antes de executar, a operação aparece na **Activity**
   (`Type: Disk`, `Action: Unlock`) e só termina como concluída depois que uma nova listagem confirma
   que o disco não está mais travado.

---

### User Story 6 - Unified Activity Columns and Updated Help (Priority: P2)

O usuário acompanha operações de instâncias e de discos em uma única área **Activity** com as colunas
`Time | Type | Name | Action | Status | Duration` e encontra o ícone **Disks** documentado no diálogo
**Help**.

**Why this priority**: Garante legibilidade e previsibilidade quando coexistem operações sobre
recursos diferentes, inclusive com o mesmo nome, e mantém a referência dos ícones da barra superior
completa (já que não há tooltips).

**Independent Test**: Executar uma operação em uma instância e uma operação em um disco com o mesmo
nome, conferir a coluna **Type** (`Instance` vs `Disk`) e **Name** na **Activity** em `800 × 600` e
`1024 × 768`, e abrir **Help** para conferir a legenda do ícone **Disks**.

**Acceptance Scenarios**:

1. **Given** a área **Activity** expandida, **When** o usuário observa os cabeçalhos e linhas,
   **Then** vê as colunas `Time`, `Type`, `Name`, `Action`, `Status` e `Duration` (mais o botão de
   detalhes/etapas quando aplicável), exibindo `Instance` para operações de instância e `Disk` para
   operações de disco.
2. **Given** uma instância e um disco com o mesmo nome, **When** uma operação está ativa no disco,
   **Then** ela não bloqueia nem colide com operações da instância de mesmo nome (exceto pelas regras
   de trava/referência reais do Lima), e o resumo da barra **Activity** recolhida identifica o recurso
   sem ambiguidade.
3. **Given** o diálogo **Help** aberto, **When** o usuário consulta a legenda da barra superior,
   **Then** encontra o ícone **Disks** descrito ao lado de **Refresh**, **Settings** e **Help**.

---

### Edge Cases

- **Disco criado ou alterado fora da aplicação**: aparece ao abrir **Disks** ou **Edit**, ao acionar
  **Refresh** dentro do **Disk Manager** e na revalidação antes de qualquer ação.
- **Mudança de estado entre abrir o modal e confirmar**: se um disco passar a existir (ao criar), for
  removido (ao redimensionar/excluir/destravar), ficar travado ou passar a ser referenciado por uma
  instância (ao excluir), ou se a instância que o trava voltar a ficar `Running` (ao destravar), a
  revalidação descarta a operação com o motivo explícito na **Activity** e nenhum comando destrutivo
  é executado.
- **Falha na listagem de discos**: nunca é interpretada como "nenhum disco existe". No **Disk
  Manager**, exibe o erro estruturado com botão para tentar de novo e desabilita criação e ações até
  uma listagem bem-sucedida; no **Edit** da instância, informa que os discos não puderam ser lidos e
  mantém os anexos atuais intocados (não permite sobrescrever o que não foi lido).
- **Falha na listagem de instâncias ao avaliar `Delete` ou `Unlock`**: se o inventário de instâncias
  estiver indisponível ou desatualizado na revalidação, `Delete` e `Unlock` são bloqueados/descartados
  por segurança (fail-safe), porque não é possível provar que o disco não está em uso nem referenciado.
- **Disco com tamanho não inteiro em GiB criado pela CLI** (por exemplo `512 MiB` ou `1500 MiB`):
  exibido com unidade legível (ex.: `512 MiB` ou `1.5 GiB`); o mínimo para **Resize** é o próximo
  inteiro em GiB estritamente maior (`1 GiB` para `512 MiB`, `2 GiB` para `1500 MiB`).
- **Disco com nome inválido criado fora da aplicação**: exibido na listagem, mas todas as ações de
  alteração e a cópia de comando CLI ficam desabilitadas com explicação, nunca passando o nome ao
  `limactl`.
- **Disco corrompido em `_disks/`** (ex.: criado pela CLI com `--size 0`): se o Lima omitir o disco
  com erro no `stderr` e sair com código `0`, a listagem ainda exibe os demais discos válidos sem
  travar a interface.
- **Instância `Edit` aberta sem discos no Lima**: a seção **Additional disks** informa que ainda não
  há discos criados e orienta a criá-los em **Disks** (exceto se a instância já tiver referências no
  YAML, que continuam listadas para permitir desanexar).
- **Múltiplas instâncias desligadas referenciando o mesmo disco**: permitido pelo Lima (somente uma
  pode iniciar por vez); o **Disk Manager** lista todas as instâncias que o referenciam e só libera
  **Delete** quando nenhuma delas o referenciar.
- **Operação ativa sobre o mesmo disco**: enquanto uma operação estiver ativa em um disco, as demais
  ações sobre esse disco ficam indisponíveis.
- **Enter nos campos de criação, redimensionamento ou exclusão**: não dispara a ação acidentalmente;
  o usuário aciona o botão de confirmação explicitamente. `Esc` fecha o diálogo superior (ou cancela
  a confirmação mantendo o **Disk Manager**, e outro `Esc` fecha o **Disk Manager**).
- **Abertura repetida de **Disks****: acionar o ícone com o modal já aberto não abre uma segunda
  cópia.
- **Mudança de ambiente**: se o ambiente for redescoberto enquanto **Disks** estiver aberto, o modal
  é fechado com segurança (mesmo comportamento de `Create`, `Edit`, `Clone` e `Snapshots`).
- **Janela mínima (`800 × 600`) e padrão (`1024 × 768`)**: o modal **Disks**, o diálogo **Edit** com
  **Additional disks** e a barra **Activity** com 6 colunas de dados cabem sem cortar controles nos
  temas claro e escuro.

## Requirements *(mandatory)*

### Functional Requirements

#### Entry Point and Disk Manager Dialog

- **FR-001**: A barra superior MUST incluir o botão somente ícone **Disks** no grupo de utilitários à
  direita, imediatamente antes de **Refresh** e separado dele por uma divisória, com ícone original
  em SVG de um disco rígido (sem reproduzir material de terceiros). O botão MUST ficar desabilitado enquanto o ambiente
  Lima não estiver `Ready` e MUST ser documentado na legenda da barra superior no diálogo **Help**.
- **FR-002**: Acionar **Disks** MUST abrir o diálogo modal **Disks** sobre a janela principal, no
  padrão mestre-detalhe (lista de discos à esquerda e detalhes/ações à direita), com botão **Refresh**
  para recarregar a listagem sob demanda, botão **Close** e suporte completo a teclado (`Esc` fecha e
  devolve o foco ao botão **Disks**). Acionar **Disks** com o diálogo já aberto MUST NOT abrir uma
  segunda cópia.
- **FR-003**: A listagem de discos MUST ser lida sob demanda via `limactl disk list --json` fora da
  goroutine da interface (nunca no polling automático de instâncias), distinguindo carregamento,
  lista vazia, discos presentes e falha de observação (com botão para tentar de novo). Uma falha de
  leitura MUST NOT ser interpretada como ausência de discos.
- **FR-004**: Para o disco selecionado, o **Disk Manager** MUST exibir nome, tamanho virtual legível,
  formato real reportado pelo Lima, ponto de montagem padrão (`mountPoint`), estado de trava (`Locked
  by` com o estado observado da instância associada, quando travado), lista de instâncias que o
  referenciam em `additionalDisks`, diretório com a pasta pessoal redigida (`~`), ações disponíveis,
  comando **CLI** equivalente copiável e quadro **Disk information** explicando os motivos de ações
  indisponíveis.

#### Disk Lifecycle Operations (`create`, `resize`, `delete`, `unlock`)

- **FR-005**: Os formulários **New disk** e **Resize** MUST ser exibidos no painel direito do próprio
  modal **Disks** (sem abrir um segundo modal de formulário sobre ele), com botão **Cancel** para
  voltar aos detalhes do disco selecionado e pré-visualização do comando `limactl disk` equivalente
  pronto para copiar.
- **FR-006**: Na criação de disco (**New disk**), a aplicação MUST validar o nome com a mesma regra
  de identificadores do Lima (não vazio, caracteres permitidos, sem colisão com disco existente),
  exigir tamanho em **GiB inteiros** com mínimo de `1 GiB` e teto seguro igual ao usado em instâncias,
  avisar quando o tamanho exceder o espaço livre em `LIMA_HOME` e executar `limactl disk create` sem
  seletor de formato (`--format` omitido, adotando o padrão do Lima).
- **FR-007**: **Resize** MUST ficar disponível somente para discos com nome válido, sem trava
  (`instance == ""`) e sem operação ativa no disco. O novo tamanho MUST ser um número inteiro em GiB
  estritamente maior que o tamanho atual do disco arredondado para cima em GiB, com aviso quando
  exceder o espaço livre em `LIMA_HOME` e nota explícita de que o redimensionamento aumenta apenas o
  disco virtual.
- **FR-008**: **Delete** MUST ficar disponível somente para discos com nome válido, sem trava
  (`instance == ""`), sem referência em `additionalDisks` de nenhuma instância observada (inclusive
  `Stopped`) e sem operação ativa no disco. Quando bloqueado por trava ou referência, **Disk
  information** MUST listar as instâncias envolvidas e orientar a desanexar em **Edit** (ou parar a
  instância) antes de excluir.
- **FR-009**: **Delete** MUST exigir confirmação em diálogo próprio mediante digitação exata do nome
  do disco, informando perda permanente dos dados, exibindo o comando `limactl disk delete`
  equivalente (MUST NOT usar `--force`) e mantendo **Cancel** como escolha padrão.
- **FR-010**: **Unlock** MUST ficar disponível somente quando o disco tem nome válido, está travado
  (`instance != ""`), não tem operação ativa nele **e** a instância associada está `Stopped`,
  `Broken` ou ausente no inventário válido mais recente (trava órfã). Se a instância associada estiver
  `Running` ou com operação ativa, **Unlock** MUST ficar desabilitado com explicação explícita do
  risco.
- **FR-011**: **Unlock** MUST exigir confirmação explícita explicando tratar-se de recuperação de
  emergência para travas deixadas por parada forçada, exibindo o comando `limactl disk unlock`
  equivalente pronto para copiar e mantendo **Cancel** como escolha padrão.
- **FR-012**: Ao confirmar qualquer operação que altera um disco (`Create`, `Resize`, `Delete`,
  `Unlock`), os diálogos de disco MUST fechar para que o usuário acompanhe a operação na **Activity**.
  Antes da execução, a aplicação MUST revalidar a elegibilidade em novas listagens de discos (e de
  instâncias para `Delete` e `Unlock`); se alguma condição falhar ou a observação falhar, a operação
  MUST ser descartada sem alterar o disco.
- **FR-013**: Todo comando `limactl disk` MUST ser executado com argumentos explícitos e separados,
  usando `--` antes dos argumentos posicionais, sem shell, fora da goroutine da interface, com
  redação de caminhos pessoais em comandos, diagnósticos e logs. O sucesso MUST ser confirmado por
  uma nova listagem de discos após o comando terminar (presença do disco no `Create`, novo tamanho no
  `Resize`, ausência no `Delete` e ausência de trava no `Unlock`); sem confirmação dentro da janela
  prevista, a operação MUST terminar como `Unconfirmed`, nunca como sucesso.

#### Attaching and Detaching Disks on Instances

- **FR-014**: A leitura de instâncias (`limactl list --json`) MUST decodificar os discos adicionais
  configurados (`additionalDisks`) de cada instância, preservando a distinção entre instância sem
  discos adicionais e instância cuja configuração não foi informada.
- **FR-015**: O diálogo **Edit** de instâncias `Stopped` MUST incluir a seção **Additional disks**,
  lendo os discos do Lima sob demanda ao abrir e permitindo marcar (anexar) e desmarcar (desanexar)
  discos adicionais, inclusive desmarcar discos referenciados no YAML que não existam mais no Lima
  (sinalizados como `Missing`). Se a listagem de discos falhar ao abrir **Edit**, a seção MUST
  informar a falha e manter os discos atuais da instância inalterados (sem permitir edição dessa
  seção).
- **FR-016**: Ao salvar alterações de **Additional disks** em **Edit** (isoladamente ou combinadas
  com renomeação e demais ajustes), a aplicação MUST aplicar apenas os discos adicionados e removidos
  usando expressões `--set` sobre `.additionalDisks` em `limactl edit` / `limactl rename`, MUST
  preservar intactos os demais discos e suas opções existentes no YAML (`format`, `fsType`, `mount`,
  `mountPoint`, formato curto ou objeto), MUST mostrar o comando equivalente pronto para copiar e
  MUST confirmar a lista resultante de discos na nova listagem de instâncias após o comando.
- **FR-017**: Os detalhes / **Instance information** de uma instância selecionada MUST exibir os
  discos adicionais configurados nela (com seu ponto de montagem informado ou padrão `/mnt/lima-<nome>`),
  quando houver algum.

#### Activity Panel and Quality Constraints

- **FR-018**: O painel **Activity** MUST apresentar as colunas `Time`, `Type`, `Name`, `Action`,
  `Status` e `Duration` (estendendo o FR-002 da [003](../003-activity-panel/spec.md) sem reescrever a
  spec 003), preenchendo `Type` com `Instance` para operações de instância e `Disk` para operações de
  disco, e usando rótulos curtos na coluna `Action` (`Create`, `Resize`, `Delete`, `Unlock` para
  discos).
- **FR-019**: O rastreador de operações MUST isolar concorrência por par `(Type, Name)` de forma que
  uma operação ativa em um disco não bloqueie nem sobrescreva o histórico de uma instância com o
  mesmo nome, e o log estruturado MUST registrar o tipo do recurso (`instance` ou `disk`), o nome e a
  ação.
- **FR-020**: A barra superior com **Disks**, o diálogo modal **Disks**, o diálogo **Edit** com
  **Additional disks** e a área **Activity** com a coluna `Type` MUST caber em **800 × 600** e
  **1024 × 768**, nos temas claro e escuro, sem cortar controles nem quebrar o comportamento das
  funcionalidades existentes.
- **FR-021**: A integração com `limactl disk` e `additionalDisks` MUST possuir testes de contrato
  baseados em saídas reais anonimizadas e testes de integração cobrindo o Lima **2.0.0** e o **2.3.0**.

### Key Entities *(include if feature involves data)*

- **Disk**: disco adicional gerenciado pelo Lima, identificado pelo nome, com tamanho virtual em
  bytes, formato real (`qcow2`, `raw`, etc.), diretório (redigido), ponto de montagem padrão
  (`/mnt/lima-<nome>`) e trava opcional (`Instance`, `InstanceDir`).
- **Additional Disk Reference**: referência a um disco adicional na configuração de uma instância
  (`additionalDisks`), contendo nome e, opcionalmente, ponto de montagem e parâmetros definidos fora
  da aplicação.
- **Disk Operation**: solicitação de ação sobre um disco (`Create`, `Resize`, `Delete`, `Unlock`)
  executada via `limactl disk`, revalidada antes da execução, acompanhada na **Activity** e
  confirmada por nova listagem.
- **Operation Target Type**: classificação do alvo de uma operação na **Activity** (`Instance` ou
  `Disk`), usada para exibição na coluna `Type`, resumo e isolamento de concorrência.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes de integração no Lima **2.0.0** e **2.3.0**, criar, listar,
  redimensionar, anexar a uma instância desligada, desanexar (preservando opções personalizadas de
  outro disco), destravar trava órfã e excluir discos funcionam ponta a ponta e confirmam o estado
  observado no Lima.
- **SC-002**: Em 100% dos cenários de segurança — disco travado (`Resize` e `Delete`), disco
  referenciado por instância `Stopped` (`Delete`), disco travado por instância `Running` (`Unlock`),
  nome inválido ou repetido, tamanho `< 1 GiB` ou `<=` tamanho atual, falha de observação na
  revalidação — nenhum comando que altere o disco é executado e o motivo é explicado ao usuário.
- **SC-003**: Nenhuma operação de disco cujo efeito não apareça na listagem seguinte do Lima é
  reportada como sucesso.
- **SC-004**: O usuário conclui a criação de um disco em até 3 interações após abrir **Disks**
  (**New disk**, preencher nome/tamanho, **Create**) e anexa o disco em **Edit** com um clique na
  caixa do disco e **Save**.
- **SC-005**: Operações simultâneas ou sequenciais em uma instância e em um disco com o mesmo nome
  aparecem separadas e sem ambiguidade na **Activity** (`Type: Instance` vs `Type: Disk`), sem
  interferir na disponibilidade um do outro.
- **SC-006**: A barra superior, o modal **Disks**, o diálogo **Edit** com **Additional disks** e a
  **Activity** com 6 colunas cabem em **800 × 600** e **1024 × 768** nos temas claro e escuro, e
  **Disks** fecha devolvendo o foco ao botão da barra superior em 100% das vezes.
- **SC-007**: 100% dos quality gates (`make verify`) permanecem aprovados, com cobertura mínima de
  80% no código novo.

## Assumptions

- `limactl disk import` e a anexação de discos durante **New instance** ficam fora desta
  especificação e serão tratados em especificações futuras.
- A criação de disco não expõe seletor de formato (`--format`) nesta versão porque o Lima 2.0.0–2.3.0
  com `qemu-img` cria `qcow2` mesmo quando `--format raw` é passado; o formato real continua visível
  nos detalhes do disco.
- O redimensionamento (`limactl disk resize`) expande apenas o disco virtual; eventual expansão de
  partição ou sistema de arquivos dentro do sistema convidado depende do convidado e fica fora do
  escopo da aplicação.
- A operação **Edit** continua exigindo instância `Stopped`; anexar ou desanexar discos a quente em
  instâncias em execução não é suportado.
- Os textos da interface continuam em inglês; a documentação e os artefatos do Spec Kit seguem o
  Princípio IX (títulos e identificadores em inglês, conteúdo em português do Brasil).
- A plataforma validada continua sendo Linux AMD64 com QEMU; macOS e Windows continuam considerados
  na arquitetura e validados por `go vet` multiplataforma, sem declaração de suporte até
  especificações próprias.
- A documentação do produto (`README.md`, `CHANGELOG.md`, `docs/architecture.md` e
  `docs/learning/017-disk-management.md`) será atualizada junto com a implementação.
