# Feature Specification: Instance Manager

**Feature Branch**: `001-instance-manager`

**Created**: 2026-11-29

**Status**: Approved (registro retroativo em 2026-12-10 pela [035-docs-consistency](../035-docs-consistency/spec.md); implementada e publicada na `v0.1.0`)

**Input**: User description: "Primeira versão funcional do Lima Desktop: descoberta do ambiente
Lima com orientação de instalação, inventário de instâncias, gerenciamento do ciclo de vida
(iniciar, desligar, reiniciar, excluir), detalhes da instância, feedback operacional,
interoperabilidade com a CLI do Lima e experiência desktop em Linux AMD64."

## Clarifications

### Session 2026-11-29

- Q: Em qual idioma devem estar os textos da interface? → A: Inglês, somente; tradução (i18n)
  fica para especificação futura.
- Q: Desligar ou reiniciar uma instância em execução deve pedir confirmação antes? → A: Sim, um
  diálogo simples de confirmação antes de desligar e antes de reiniciar.
- Q: Como deve ser a confirmação de exclusão de uma instância? → A: O usuário digita o nome exato
  da instância; a confirmação só é habilitada quando o nome digitado coincide.
- Q: A aplicação deve gravar um registro (log) próprio das suas operações e erros? → A: Sim, um
  arquivo local no diretório de estado do usuário, com tamanho limitado por rotação, sem dados
  sensíveis e sem envio externo.
- Q: O que deve acontecer se o usuário abrir o Lima Desktop uma segunda vez enquanto ele já está
  aberto? → A: Apenas uma cópia por usuário; a segunda abertura não inicia outra cópia e solicita
  que a janela existente venha para frente, informando que a aplicação já está aberta quando o
  ambiente gráfico não permitir.

- Q: Qual é a versão mínima suportada do Lima e contra quais versões a aplicação é testada? → A:
  Mínima 2.0.0; os testes MUST sempre cobrir a mínima (2.0.0) e a mais recente validada (2.3.0).

### Session 2026-11-30

- Q: Como a aplicação deve informar o sistema operacional de cada instância? → A: O tipo reportado
  pelo Lima (por exemplo, `Linux`) sempre; para instâncias Linux em execução, a distribuição e a
  versão informadas pelo próprio sistema convidado, sem iniciar nenhuma instância para obtê-las.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Environment Discovery and Instance Inventory (Priority: P1)

Ao abrir o Lima Desktop, o usuário descobre se o ambiente está pronto para usar o Lima: se o
Lima está instalado, acessível e compatível, qual versão está instalada, qual o sistema
operacional e a arquitetura do host e qual diretório de dados do Lima está em uso. Quando algum
pré-requisito falta, o usuário recebe uma orientação de instalação baseada na documentação
oficial e pode repetir a descoberta sem reiniciar a aplicação. Com o ambiente pronto, o usuário
visualiza todas as instâncias existentes, com nome, estado, recursos alocados, arquitetura e
driver de virtualização.

**Why this priority**: Sem descoberta do ambiente e sem inventário, nenhuma outra
funcionalidade tem utilidade. Esta história, sozinha, já entrega valor: uma visão gráfica
confiável das instâncias existentes e um diagnóstico claro do ambiente.

**Independent Test**: Pode ser testada integralmente em um host com instâncias criadas pela CLI
do Lima e em um host sem o Lima, verificando que o ambiente é diagnosticado corretamente e que o
inventário apresentado corresponde exatamente ao que o Lima reporta.

**Acceptance Scenarios**:

1. **Given** um host com uma versão compatível do Lima e instâncias existentes, **When** o
   usuário abre a aplicação, **Then** a aplicação apresenta a versão do Lima, o sistema
   operacional, a arquitetura do host, o diretório de dados do Lima em uso e a lista de todas as
   instâncias com nome e estado.
2. **Given** um host sem o Lima instalado, **When** o usuário abre a aplicação, **Then** a
   aplicação identifica cada pré-requisito ausente individualmente e apresenta, para cada um,
   uma orientação de instalação baseada na documentação oficial, sem executar nenhuma
   instalação.
3. **Given** a aplicação exibindo pré-requisitos ausentes, **When** o usuário instala os
   pré-requisitos externamente e aciona a nova descoberta, **Then** a aplicação reconhece o
   ambiente pronto e exibe o inventário sem precisar ser reiniciada.
4. **Given** um host com o Lima compatível e nenhuma instância, **When** o usuário abre a
   aplicação, **Then** a aplicação apresenta um estado vazio informativo, e não uma condição de
   erro.
5. **Given** uma instância cujo tamanho de disco não é reportado pelo Lima, **When** o usuário
   visualiza o inventário, **Then** o campo aparece como indisponível, e nunca como zero.
6. **Given** o inventário exibido, **When** o usuário aciona a atualização manual, **Then** o
   inventário passa a refletir o estado atual reportado pelo Lima.
7. **Given** uma versão do Lima abaixo da versão mínima suportada, **When** o usuário abre a
   aplicação, **Then** a aplicação informa a incompatibilidade, a versão instalada, a versão
   mínima exigida e como atualizar, e não oferece ações de ciclo de vida.

---

### User Story 2 - Instance Lifecycle Management (Priority: P2)

O usuário inicia uma instância desligada, desliga normalmente uma instância em execução e
reinicia uma instância em execução. A aplicação oferece apenas as ações válidas para o estado
atual de cada instância, mostra o progresso enquanto a operação acontece, impede operações
conflitantes na mesma instância e só apresenta o novo estado depois que o Lima o confirma.

**Why this priority**: Iniciar e desligar instâncias são as operações mais frequentes na
administração do Lima e o principal motivo para usar uma interface gráfica no lugar da CLI.
Depende do inventário (P1) para que o usuário escolha a instância.

**Independent Test**: Pode ser testada com uma instância existente desligada, iniciando-a,
reiniciando-a e desligando-a pela aplicação, e conferindo pela CLI do Lima que cada estado final
corresponde ao estado exibido.

**Acceptance Scenarios**:

1. **Given** uma instância desligada, **When** o usuário solicita o início, **Then** a
   aplicação indica a operação em andamento e, ao final, exibe a instância como em execução
   somente depois que o Lima reporta esse estado.
2. **Given** uma instância em execução, **When** o usuário solicita o desligamento e confirma
   no diálogo, **Then** a aplicação realiza um desligamento normal (não forçado) e exibe a
   instância como desligada somente depois que o Lima reporta esse estado.
3. **Given** uma instância em execução, **When** o usuário solicita a reinicialização e confirma
   no diálogo, **Then** a aplicação indica a operação em andamento e, ao final, exibe o estado
   reportado pelo Lima.
4. **Given** o diálogo de confirmação de desligamento ou de reinicialização, **When** o usuário
   cancela, **Then** nenhuma operação é executada e a instância continua em execução.
5. **Given** uma instância desligada, **When** o usuário visualiza as ações disponíveis,
   **Then** a ação de reiniciar não está disponível, porque o Lima só reinicia instâncias em
   execução.
6. **Given** uma operação em andamento sobre uma instância, **When** o usuário tenta outra
   operação sobre a mesma instância, **Then** a aplicação impede a nova operação e informa o
   motivo.
7. **Given** uma operação em andamento, **When** o usuário seleciona outra instância ou atualiza
   o inventário, **Then** a interface responde normalmente.
8. **Given** uma instância selecionada, **When** o usuário solicita o comando equivalente de uma
   ação, **Then** a aplicação exibe o comando da CLI do Lima para aquela ação e instância e permite
   copiá-lo, sem executar a ação.
9. **Given** uma operação que falha, **When** o Lima reporta o erro, **Then** a aplicação
   informa a falha, o motivo disponível e uma ação sugerida quando houver, e exibe o estado
   observado da instância após a falha.

---

### User Story 3 - Instance Details and Safe Deletion (Priority: P3)

O usuário seleciona uma instância para inspecionar seus detalhes: nome, estado, CPU, memória e
disco alocados, arquitetura do sistema convidado, driver de virtualização e diretório da
instância. O usuário também exclui uma instância elegível após confirmar explicitamente,
sabendo antes que a exclusão é irreversível.

**Why this priority**: Os detalhes complementam o inventário, e a exclusão é a operação de maior
risco da funcionalidade. Por isso ela vem depois das operações não destrutivas e exige
salvaguardas próprias.

**Independent Test**: Pode ser testada selecionando uma instância e comparando os detalhes
exibidos com os reportados pelo Lima; e excluindo uma instância descartável, confirmando que a
exclusão só ocorre após a confirmação e que o cancelamento a preserva.

**Acceptance Scenarios**:

1. **Given** uma instância no inventário, **When** o usuário a seleciona, **Then** a aplicação
   exibe os detalhes disponíveis e identifica como "alocados" os valores de CPU, memória e
   disco, sem apresentá-los como utilização efetiva.
2. **Given** uma instância elegível para exclusão, **When** o usuário solicita a exclusão,
   **Then** a aplicação exibe um diálogo de confirmação que identifica a instância pelo nome,
   informa que a operação é irreversível e exige que o usuário digite o nome da instância.
3. **Given** o diálogo de confirmação de exclusão, **When** o usuário cancela, **Then** a
   instância permanece intacta.
4. **Given** o diálogo de confirmação de exclusão, **When** o nome digitado não coincide com o
   nome da instância, **Then** a confirmação permanece desabilitada.
5. **Given** o diálogo de confirmação de exclusão com o nome digitado corretamente, **When** o
   usuário confirma, **Then** a
   aplicação realiza uma exclusão normal (não forçada) e remove a instância do inventário
   somente depois que o Lima deixa de reportá-la.
6. **Given** uma instância protegida contra exclusão, **When** o usuário visualiza as ações ou
   solicita a exclusão, **Then** a aplicação informa que a instância está protegida e não a
   exclui.
7. **Given** uma instância em execução, **When** o usuário visualiza as ações disponíveis,
   **Then** a exclusão não está disponível até que a instância seja desligada.
8. **Given** uma instância Linux desligada, **When** o usuário a visualiza, **Then** a aplicação
   informa o tipo do sistema operacional convidado, sem iniciar a instância.
9. **Given** uma instância Linux em execução e pronta, **When** o usuário a visualiza, **Then** a
   aplicação informa a distribuição e a versão reportadas pelo próprio sistema convidado.

---

### User Story 4 - External Changes and Failure Recovery (Priority: P4)

O usuário continua usando a CLI do Lima em paralelo, e a aplicação reflete essas alterações sem
reinicialização e sem atualização manual. Ao fechar e reabrir a aplicação, ou após uma falha da
própria aplicação, o usuário reencontra o inventário e os estados atuais, e nenhuma máquina
virtual é interrompida pelo encerramento da aplicação.

**Why this priority**: A coexistência com a CLI e a recuperação após falhas garantem que a
aplicação nunca mostre um estado falso. Depende das histórias anteriores para ter o que
sincronizar e recuperar.

**Independent Test**: Pode ser testada alterando instâncias pela CLI com a aplicação aberta,
encerrando a aplicação com instâncias em execução e com uma operação em andamento, e verificando
o estado exibido após reabrir.

**Acceptance Scenarios**:

1. **Given** a aplicação aberta, **When** o usuário inicia, desliga, cria ou exclui uma
   instância pela CLI do Lima, **Then** o inventário reflete a alteração sem reinicialização e
   sem atualização manual.
2. **Given** uma instância selecionada, **When** ela é excluída externamente, **Then** a
   aplicação informa que a instância deixou de existir, remove-a do inventário e limpa a
   seleção.
3. **Given** instâncias em execução, **When** o usuário encerra a aplicação, **Then** as
   instâncias continuam em execução.
4. **Given** uma operação em andamento, **When** o usuário tenta encerrar a aplicação, **Then**
   a aplicação avisa que há operação em andamento e permite encerrar; o encerramento não
   interrompe a máquina virtual.
5. **Given** a aplicação encerrada durante uma operação, **When** o usuário a reabre, **Then**
   a aplicação exibe o estado atual da instância reportado pelo Lima, sem presumir o resultado
   da operação interrompida.
6. **Given** que a aplicação não consegue obter o inventário, **When** a falha ocorre, **Then**
   a aplicação informa o problema, não apresenta um inventário vazio como se fosse real e
   permite tentar novamente.

---

### Edge Cases

- **Lima não instalado**: cada pré-requisito ausente é identificado individualmente, com
  orientação oficial de instalação; nenhuma ação de ciclo de vida é oferecida.
- **Lima instalado, mas inacessível** (por exemplo, sem permissão de execução ou fora do caminho
  de busca de executáveis): a aplicação distingue essa condição da ausência do Lima e informa
  como corrigi-la.
- **Versão do Lima incompatível**: a aplicação informa a versão instalada e a versão mínima
  exigida e não oferece ações de ciclo de vida.
- **Driver de virtualização padrão ausente ou abaixo da versão recomendada**: a ausência é
  tratada como pré-requisito ausente; uma versão abaixo da recomendada pela documentação
  oficial do Lima gera um aviso, sem bloqueio.
- **Nenhuma instância existe**: é exibido um estado vazio informativo, não um erro.
- **Instância muda de estado externamente**: o inventário e os detalhes refletem o novo estado.
- **Instância excluída externamente enquanto está selecionada**: o usuário é informado, a
  instância sai do inventário e a seleção é limpa.
- **Operação falha**: a falha é informada com o motivo disponível e o estado observado é
  exibido.
- **Operação excede o tempo esperado**: a aplicação continua indicando a operação em andamento,
  mostra o tempo decorrido e um aviso de demora; a operação não é marcada como falha apenas pelo
  tempo. O resultado final é o reportado pelo Lima, inclusive quando o próprio Lima encerra a
  operação por tempo excedido.
- **Ações conflitantes sobre a mesma instância**: apenas a primeira é executada; as demais são
  impedidas, com o motivo informado.
- **Aplicação encerrada com máquina virtual em execução**: a máquina virtual continua em
  execução.
- **Aplicação encerrada com operação em andamento**: o usuário é avisado e pode encerrar; a
  operação não é interrompida pela aplicação, e o resultado é observado ao reabrir.
- **Informações de instância incompletas ou indisponíveis**: cada campo ausente é exibido como
  indisponível, nunca como zero, e a instância continua no inventário.
- **Falha ao obter o inventário**: a falha é informada, com opção de nova tentativa; o último
  inventário conhecido, se exibido, é identificado como desatualizado.
- **Instância protegida contra exclusão**: a exclusão não é realizada e o motivo é informado.
- **Ação disponível torna-se indisponível antes da execução** (por exemplo, a instância mudou de
  estado externamente entre a exibição e o clique): a aplicação revalida a ação contra o estado
  observado atual antes de executá-la e, se ela não for mais válida, não a executa e informa o
  motivo.
- **Instância em estado anômalo** (estado desconhecido ou quebrado reportado pelo Lima, por
  exemplo após queda de energia): a instância aparece no inventário com o estado anômalo
  identificado; ficam disponíveis apenas as ações que o Lima aceita nesse estado; a aplicação
  não tenta reparar a instância por conta própria.
- **Segunda abertura da aplicação**: nenhuma nova cópia é iniciada; a aplicação solicita que a
  janela existente venha para frente e, se o ambiente gráfico não permitir (por exemplo, por
  proteção contra roubo de foco), informa que a aplicação já está aberta.
- **Operação sobre a mesma instância iniciada pela CLI do Lima ao mesmo tempo**: a aplicação não
  consegue impedi-la; o resultado e o eventual erro são os reportados pelo Lima, e o estado
  exibido segue o estado observado.
- **Instância exige versão do Lima mais nova que a instalada**: a instância aparece no
  inventário com a incompatibilidade identificada, e suas ações de ciclo de vida ficam
  indisponíveis.

## Requirements *(mandatory)*

### Functional Requirements

#### Environment Discovery and Guided Setup (User Story 1)

- **FR-001**: A aplicação MUST detectar se o Lima está instalado, se está acessível e se sua
  versão é compatível, distinguindo essas três condições.
- **FR-002**: A aplicação MUST exibir a versão instalada do Lima, o sistema operacional e a
  arquitetura do host.
- **FR-003**: A aplicação MUST exibir o diretório de dados do Lima em uso e MUST respeitar o
  diretório configurado pelo usuário, sem presumir um caminho fixo.
- **FR-004**: A aplicação MUST declarar a versão mínima suportada do Lima, 2.0.0, e MUST tratar
  versões inferiores como incompatíveis.
- **FR-005**: A aplicação MUST identificar individualmente cada pré-requisito ausente ou
  inacessível: o Lima e o driver de virtualização padrão do host.
- **FR-006**: A aplicação MUST avisar, sem bloquear o uso, quando o driver de virtualização
  estiver abaixo da versão recomendada pela documentação oficial do Lima.
- **FR-007**: Para cada pré-requisito ausente, a aplicação MUST apresentar uma orientação de
  instalação baseada exclusivamente em documentação oficial, com um link para essa
  documentação.
- **FR-008**: Quando a orientação incluir comandos, a aplicação MUST permitir copiá-los.
- **FR-009**: A aplicação MUST NOT executar instalações, atualizações, elevação de privilégio ou
  alterações de configuração do sistema operacional.
- **FR-010**: A aplicação MUST permitir repetir a descoberta do ambiente sem reiniciar.
- **FR-011**: Enquanto o ambiente não estiver pronto, a aplicação MUST NOT oferecer ações de
  ciclo de vida.

#### Instance Inventory (User Story 1)

- **FR-012**: A aplicação MUST listar todas as instâncias reportadas pelo Lima no diretório de
  dados em uso.
- **FR-013**: Para cada instância, a aplicação MUST exibir o nome e o estado do ciclo de vida.
- **FR-014**: Para cada instância, a aplicação MUST exibir CPU, memória e disco alocados, a
  arquitetura e o driver de virtualização, quando o Lima disponibilizar essas informações.
- **FR-015**: A aplicação MUST distinguir visualmente informação indisponível de informação com
  valor zero.
- **FR-016**: A aplicação MUST exibir um estado vazio informativo quando não houver instâncias.
- **FR-017**: A aplicação MUST permitir a atualização manual do inventário.
- **FR-018**: A aplicação MUST exibir instâncias em estado anômalo ou desconhecido, identificando
  esse estado, sem omiti-las.
- **FR-019**: A aplicação MUST identificar instâncias que exigem uma versão do Lima mais nova que
  a instalada e MUST tornar indisponíveis suas ações de ciclo de vida.
- **FR-020**: Quando não conseguir obter o inventário, a aplicação MUST informar a falha, MUST
  permitir nova tentativa e MUST NOT apresentar um inventário vazio como resultado válido.

#### Instance Lifecycle Management (User Stories 2 and 3)

- **FR-021**: A aplicação MUST permitir iniciar uma instância desligada.
- **FR-022**: A aplicação MUST permitir desligar normalmente uma instância em execução, após
  confirmação do usuário em um diálogo que identifica a instância pelo nome.
- **FR-023**: A aplicação MUST permitir reiniciar uma instância em execução, e somente nesse
  estado, após confirmação do usuário em um diálogo que identifica a instância pelo nome.
- **FR-023a**: O cancelamento do diálogo de desligamento ou de reinicialização MUST NOT executar
  nenhuma operação.
- **FR-024**: A aplicação MUST permitir excluir uma instância desligada após confirmação
  explícita.
- **FR-025**: A aplicação MUST determinar as ações disponíveis a partir do estado observado da
  instância e das capacidades suportadas pela versão instalada do Lima.
- **FR-026**: A aplicação MUST revalidar a ação contra o estado observado atual imediatamente
  antes de executá-la e MUST NOT executá-la se ela tiver deixado de ser válida.
- **FR-027**: A aplicação MUST impedir mais de uma operação simultânea sobre a mesma instância e
  MUST informar o motivo ao usuário.
- **FR-028**: A aplicação MUST permitir operações simultâneas sobre instâncias diferentes.
- **FR-029**: A aplicação MUST NOT apresentar uma instância como iniciada, desligada, reiniciada
  ou excluída apenas porque a operação foi solicitada; o novo estado MUST ser apresentado
  somente após o resultado da operação e a confirmação do estado observado.
- **FR-030**: A aplicação MUST atualizar o estado observado da instância ao final de cada
  operação, com sucesso ou falha.
- **FR-031**: A aplicação MUST NOT oferecer desligamento forçado nem exclusão forçada.

#### Safe Deletion (User Story 3)

- **FR-032**: O diálogo de confirmação de exclusão MUST identificar a instância pelo nome, MUST
  informar que a operação é irreversível e MUST exigir que o usuário digite o nome exato da
  instância; a confirmação MUST permanecer desabilitada enquanto o nome digitado não coincidir. A
  comparação MUST diferenciar maiúsculas de minúsculas e MUST NOT remover espaços. Pressionar
  Enter no campo de nome MUST NOT confirmar a exclusão; a confirmação exige acionar o botão de
  exclusão.
- **FR-033**: O cancelamento do diálogo de exclusão MUST preservar a instância.
- **FR-034**: A aplicação MUST indicar que uma instância está protegida contra exclusão quando
  essa informação estiver disponível por interface suportada pelo Lima; quando não estiver, a
  aplicação MUST apresentar a recusa reportada pelo Lima ao tentar a exclusão.

#### Instance Details (User Story 3)

- **FR-035**: A aplicação MUST exibir, para a instância selecionada: nome, estado, CPU, memória
  e disco alocados, arquitetura do sistema convidado, driver de virtualização e diretório da
  instância, cada um quando disponível por interface suportada pelo Lima.
- **FR-036**: A aplicação MUST identificar os recursos exibidos como alocados, e não como
  utilização efetiva.
- **FR-037**: A aplicação MUST NOT exibir scripts de provisionamento, parâmetros de template,
  variáveis de ambiente, chaves, credenciais, tokens ou caminhos de credenciais nos detalhes, nos
  diagnósticos ou no log.

#### Operational Feedback (User Stories 2 and 4)

- **FR-038**: A aplicação MUST indicar quais operações estão em andamento e sobre quais
  instâncias.
- **FR-039**: Durante uma operação, a aplicação MUST exibir o tempo decorrido e, quando a
  operação exceder a duração esperada, um aviso de demora; a operação MUST NOT ser marcada como
  falha apenas pelo tempo decorrido.
- **FR-040**: A aplicação MUST informar se cada operação terminou com sucesso ou com falha.
- **FR-041**: Em caso de falha, a aplicação MUST informar o problema e, quando possível, a ação
  sugerida para resolvê-lo.
- **FR-042**: A aplicação MUST disponibilizar informações de diagnóstico da falha obtidas por
  interfaces suportadas pelo Lima, sem expor informações sensíveis (FR-037).
- **FR-043**: A interface MUST permanecer responsiva durante operações demoradas, permitindo
  navegar, selecionar outras instâncias e atualizar o inventário.
- **FR-043a**: A aplicação MUST registrar suas operações e falhas em um arquivo de log local, no
  diretório de estado do usuário, com tamanho total limitado por rotação.
- **FR-043b**: O log MUST NOT conter as informações sensíveis listadas em FR-037 e MUST NOT ser
  transmitido pela aplicação a nenhum serviço de rede. Abrir a pasta do log no gerenciador de
  arquivos local (FR-043c) não constitui transmissão.
- **FR-043c**: A aplicação MUST informar ao usuário a localização do arquivo de log e MUST permitir
  abrir a pasta do log no gerenciador de arquivos do sistema, para uso em diagnóstico e no relato
  de problemas; se a pasta não puder ser aberta, MUST exibir o caminho para cópia.

#### Command-Line Interoperability and Recovery (User Story 4)

- **FR-044**: A aplicação MUST refletir alterações feitas externamente pela CLI do Lima, ou por
  mecanismos do próprio Lima como o início automático, sem reinicialização e sem atualização
  manual.
- **FR-045**: Quando a instância selecionada deixar de existir, a aplicação MUST informar o
  usuário e limpar a seleção.
- **FR-046**: A aplicação MUST NOT alterar a configuração das instâncias nesta funcionalidade,
  de modo que instâncias administradas pela aplicação permaneçam administráveis pela CLI do
  Lima.
- **FR-047**: O encerramento da aplicação MUST NOT desligar, excluir ou modificar máquinas
  virtuais.
- **FR-048**: Ao tentar encerrar a aplicação com operações em andamento, a aplicação MUST avisar
  o usuário e MUST permitir o encerramento.
- **FR-049**: Ao iniciar, a aplicação MUST obter o inventário e os estados atuais a partir do
  Lima, sem depender de estado persistido pela própria aplicação; o log (FR-043a) é apenas
  registro histórico e MUST NOT ser usado como fonte de estado.

#### Desktop Experience (all User Stories)

- **FR-050**: A aplicação MUST disponibilizar uma janela principal com: informações do ambiente,
  inventário de instâncias, detalhes da instância selecionada, ações contextuais de ciclo de vida
  e ação de atualização manual.
- **FR-051**: A aplicação MUST apresentar estados visuais distintos para carregamento,
  inventário vazio, ambiente indisponível e erro.
- **FR-052**: Ações equivalentes MUST apresentar comportamento e padrão visual consistentes.
- **FR-053**: A aplicação MUST suportar temas claro e escuro e MUST adotar, ao iniciar, a variante
  configurada no sistema operacional; a troca de variante no sistema com a aplicação aberta SHOULD
  ser refletida sem reinício.
- **FR-054**: As ações principais (selecionar instância, atualizar, iniciar, desligar, reiniciar,
  excluir e confirmar ou cancelar diálogos) MUST ser acionáveis por teclado.
- **FR-055**: Ações incompatíveis com o ambiente ou com o estado da instância MUST aparecer
  desabilitadas ou identificadas, com o motivo disponível ao usuário.
- **FR-056**: Todos os textos da interface (rótulos, mensagens, diálogos e orientações) MUST estar
  em inglês.
- **FR-057**: A aplicação MUST executar no máximo uma cópia por usuário. Ao ser aberta novamente,
  MUST NOT iniciar outra cópia e MUST solicitar que a janela existente venha para frente; quando
  o ambiente gráfico não permitir, MUST informar ao usuário que a aplicação já está aberta.
- **FR-058**: Para cada ação de ciclo de vida (iniciar, desligar, reiniciar e excluir), a aplicação
  MUST permitir visualizar e copiar o comando equivalente da CLI do Lima para a instância
  selecionada, de modo que o usuário possa executar a mesma operação fora da aplicação.
- **FR-059**: A aplicação MUST exibir, no inventário e nos detalhes, o tipo de sistema operacional
  convidado reportado pelo Lima, quando disponível.
- **FR-060**: Para instâncias Linux em execução, a aplicação MUST exibir a distribuição e a versão
  informadas pelo próprio sistema convidado. A aplicação MUST NOT iniciar uma instância para obter
  essa informação; enquanto ela não estiver disponível, MUST exibir o tipo do sistema.
- **FR-061**: Para obter a informação do convidado, a aplicação MUST executar apenas um comando fixo
  de leitura, sem entradas do usuário além do nome validado da instância, MUST NOT alterar o
  convidado e MUST tratar a resposta como entrada externa.

### Key Entities *(include if feature involves data)*

- **Environment**: o host e sua instalação do Lima. Atributos: sistema operacional, arquitetura,
  versão do Lima, diretório de dados do Lima em uso, situação (pronto, ausente, inacessível,
  incompatível) e capacidades detectadas. Contém um conjunto de Prerequisites.
- **Prerequisite**: um componente necessário ao uso do Lima no host (o próprio Lima ou o driver
  de virtualização padrão). Atributos: nome, situação (presente, ausente, inacessível, abaixo da
  versão recomendada), versão detectada e InstallationGuidance associada.
- **InstallationGuidance**: orientação para resolver um Prerequisite. Atributos: descrição,
  comandos sugeridos (opcionais) e link para a documentação oficial.
- **Instance**: uma máquina virtual gerenciada pelo Lima. Atributos: nome (identificador),
  ObservedState, AllocatedResources, arquitetura, driver de virtualização, diretório da instância
  e situação de proteção contra exclusão, quando disponível. A fonte da verdade é sempre o Lima.
- **ObservedState**: o estado do ciclo de vida reportado pelo Lima (por exemplo, em execução,
  desligada, anômala ou desconhecida). Distinto de qualquer Operation em andamento.
- **AllocatedResources**: CPU, memória e disco configurados para a instância. Cada valor pode
  estar indisponível. Não representa utilização efetiva.
- **Operation**: uma ação solicitada pelo usuário sobre uma Instance (iniciar, desligar,
  reiniciar, excluir). Atributos: tipo, instância alvo, momento de início, tempo decorrido e
  situação (em andamento, concluída, falha). É estado transitório da aplicação, nunca fonte da
  verdade sobre a instância. No máximo uma Operation em andamento por Instance.
- **OperationResult**: o desfecho de uma Operation. Atributos: sucesso ou falha, mensagem
  ao usuário, ação sugerida (opcional) e Diagnostic (opcional).
- **Diagnostic**: informação técnica de apoio a uma falha, obtida por interface suportada pelo
  Lima e livre de informações sensíveis.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos cenários de ambiente testados (Lima compatível, ausente,
  inacessível, incompatível e driver de virtualização ausente), a aplicação apresenta o
  diagnóstico correto e, para cada pré-requisito ausente, uma orientação acionável.
- **SC-002**: Em inventários de teste com 0, 1 e ao menos 20 instâncias, 100% das instâncias,
  nomes, estados e recursos alocados exibidos correspondem aos reportados pelo Lima no mesmo
  momento.
- **SC-003**: Em 100% das execuções de iniciar, desligar, reiniciar e excluir, o estado final
  exibido corresponde ao estado reportado pelo Lima, e nenhum estado final é exibido antes da
  confirmação do Lima.
- **SC-004**: Durante 100% das operações demoradas testadas, selecionar outra instância, consultar
  seus detalhes e atualizar o inventário produzem resultado visível sem aguardar o término da
  operação.
- **SC-005**: Zero exclusões ocorrem sem que o usuário digite o nome exato da instância e
  confirme, e 100% dos cancelamentos dos diálogos de exclusão, desligamento e reinicialização
  preservam a instância no estado anterior.
- **SC-006**: Alterações de estado feitas pela CLI do Lima aparecem na aplicação em até 5
  segundos, sem atualização manual, em 100% das execuções de teste em condições normais de
  carga do host.
- **SC-007**: Em 100% dos testes de reabertura, o inventário e os estados exibidos correspondem
  aos reportados pelo Lima, e 100% das máquinas virtuais em execução continuam em execução após
  o encerramento da aplicação.
- **SC-008**: Em 100% das falhas simuladas, a mensagem exibida identifica o problema e, quando
  existir uma solução conhecida, indica a ação sugerida.
- **SC-009**: Em nenhum caso de teste uma informação indisponível é exibida como valor zero.
- **SC-010**: Em nenhum caso de teste os detalhes, os diagnósticos ou o log exibem scripts de
  provisionamento, parâmetros de template, variáveis de ambiente, chaves ou caminhos de
  credenciais.
- **SC-011**: Em 100% das instâncias Linux de teste em execução e prontas, a distribuição e a versão
  exibidas correspondem às do sistema convidado e aparecem em até 15 segundos, em condições normais
  de carga; nenhuma instância é iniciada para obtê-las.

## Assumptions

- O público-alvo são desenvolvedores, arquitetos de soluções, engenheiros de infraestrutura e
  profissionais de DevOps que administram máquinas virtuais Linux locais.
- O ambiente validado nesta funcionalidade é Linux AMD64. Conforme a constituição, nenhum
  requisito desta especificação pode impedir a execução em macOS e Windows; a validação nessas
  plataformas virá por especificação própria.
- O Lima permanece responsável pela virtualização e é a única fonte de verdade sobre o estado e a
  configuração das instâncias. A aplicação não persiste estado próprio sobre as instâncias.
- A versão mínima suportada do Lima é a 2.0.0. A linha 2.x é a única com suporte ativo segundo o
  ciclo de vida oficial do Lima (a 1.x saiu de suporte em 2026-02-06). A funcionalidade é validada
  na versão mínima (2.0.0) e na mais recente validada (2.3.0).
- No Linux, o driver de virtualização padrão do Lima é o QEMU; a documentação oficial do Lima
  recomenda a versão 6.2.0 ou superior.
- A documentação oficial do Lima não trata do acesso à virtualização por hardware no host. A
  orientação sobre esse tema só será incluída se o planejamento identificar documentação
  oficial adequada (do QEMU ou da distribuição); caso contrário, fica fora desta
  funcionalidade.
- Os comandos de instalação sugeridos podem variar por distribuição. Quando a distribuição não
  puder ser identificada, a orientação apresenta apenas o link para a documentação oficial.
- A aplicação administra apenas as instâncias do diretório de dados do Lima em uso. Instâncias de
  outras ferramentas que usam diretórios próprios do Lima não são exibidas.
- O próprio Lima recupera automaticamente instâncias em estado anômalo após encerramentos
  inesperados ao iniciá-las; a aplicação apenas solicita a operação e exibe o resultado.
- O Lima aplica um tempo máximo próprio à operação de início; quando ele é excedido, o resultado
  reportado pelo Lima é o resultado exibido pela aplicação.
- A proteção contra exclusão é definida pela CLI do Lima. Se o Lima não expuser essa situação por
  interface documentada, a aplicação não lê arquivos internos do Lima e apresenta a recusa
  reportada pelo Lima ao tentar excluir.
- A duração considerada "esperada" para cada operação, a partir da qual o aviso de demora é
  exibido, será definida no planejamento técnico.
- Início automático de instâncias configurado pela CLI do Lima é tratado como alteração externa.
- O limite de tamanho e a quantidade de arquivos de log mantidos pela rotação serão definidos no
  planejamento técnico.

### Dependencies

- Uma instalação do Lima no host, na versão mínima suportada ou superior, com suas interfaces
  documentadas.
- O driver de virtualização padrão do host instalado e acessível ao usuário corrente.
- Documentação oficial do Lima (<https://lima-vm.io/docs/>) como fonte das orientações de
  instalação e das capacidades consideradas nesta especificação.

## Out of Scope

As capacidades abaixo não fazem parte desta funcionalidade e poderão ser introduzidas por
especificações futuras independentes:

- Criação de novas máquinas virtuais.
- Edição de configurações de máquinas virtuais.
- Gerenciamento de templates.
- Terminal integrado.
- Transferência de arquivos.
- Gerenciamento de snapshots.
- Clonagem de instâncias.
- Gerenciamento de discos adicionais.
- Gerenciamento de redes.
- Configuração de port forwarding.
- Configuração de directory mounts.
- Monitoramento de recursos em tempo real.
- Instalação, atualização ou instalação assistida do Lima e de seus pré-requisitos.
- Ativação e desativação da proteção contra exclusão.
- Configuração do início automático de instâncias.
- Cancelamento de operações em andamento.
- Desligamento forçado e exclusão forçada.
- Tradução da interface para outros idiomas (i18n).
- Gerenciamento de hosts remotos.
- Administração multiusuário.
- Integração com ambientes cloud.
- Validação, empacotamento e distribuição em macOS e Windows (a arquitetura deve suportá-los,
  mas a validação nessas plataformas virá por especificação própria).
