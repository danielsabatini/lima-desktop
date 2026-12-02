# Feature Specification: Instance Snapshots

**Feature Branch**: `013-instance-snapshot`

**Created**: 2026-12-01

**Status**: Approved (2026-12-01), incluindo a revisão **Snapshot indicator**

**Input**: Gerenciar snapshots de instâncias desligadas usando `limactl snapshot`.

## Clarifications

### Session 2026-12-01

- Q: Snapshots somente com a instância desligada nesta primeira versão? → A: Sim. Com a instância
  ligada, o Lima encerra com sucesso comandos que não fizeram nada e a conexão com o convidado fica
  presa depois de aplicar um snapshot.
- Q: Bloquear **Apply** e **Delete** de snapshot em instâncias protegidas contra exclusão? → A: Sim.
  **Create** continua permitido.

### Session 2026-12-01 (revisão: indicador de snapshots)

- Q: Como indicar que a instância tem snapshots sem abrir o diálogo? → A: Um campo **Snapshots** na
  grade de detalhes (opção A) e o botão **Snapshots** com outra cor quando houver snapshots; a lista
  de instâncias não muda nesta revisão.

## Background

Antes de uma mudança arriscada, o usuário quer guardar o estado do disco de uma instância e voltar a
ele depois. Hoje isso exige usar `limactl snapshot` no terminal, recurso que o próprio Lima marca
como **experimental**. Testes diretos no Lima **2.0.0** e **2.3.0** mostraram que:

- com a instância desligada, criar, aplicar, excluir e listar levam menos de um segundo e uma tag
  inexistente termina com erro;
- com a instância ligada, há comandos que terminam com sucesso sem fazer nada (por exemplo, com uma
  pasta compartilhada), o snapshot grava também a memória e, depois de aplicá-lo, a conexão do Lima
  com o convidado fica presa até reiniciar;
- o Lima **aceita tags repetidas**: no 2.3.0 passa a recusar aplicar ou excluir a tag repetida, e no
  2.0.0 age em silêncio sobre a primeira;
- o Lima não impede **Apply** nem **Delete** em instâncias protegidas contra exclusão;
- no 2.3.0, instâncias com disco `raw` não aceitam snapshots;
- no 2.0.0, um nome formado só por dígitos é confundido com o número interno de outro snapshot
  (aplicar `1` age sobre o primeiro snapshot), e a listagem corta nomes no primeiro espaço;
- o Lima não informa qual snapshot foi aplicado por último.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See and Create Snapshots (Priority: P1)

O usuário abre os snapshots de uma instância desligada, vê os existentes e cria um novo com um nome
escolhido, acompanhando o resultado na área **Activity**.

**Why this priority**: Sem listar e criar não há ponto de retorno; é o menor incremento útil.

**Independent Test**: Numa instância de teste desligada, abrir os snapshots, criar um e confirmar na
lista do diálogo e em `limactl snapshot list` que ele existe.

**Acceptance Scenarios**:

1. **Given** uma instância desligada, sem operação em andamento, **When** o usuário abre
   **Snapshots**, **Then** vê o nome da instância, a lista de snapshots (ou que não há nenhum), o
   aviso de que o recurso é experimental no Lima e o comando equivalente pronto para copiar.
2. **Given** um nome novo válido, **When** o usuário escolhe **Create**, **Then** a operação aparece
   na **Activity** como em andamento e só termina como concluída depois que uma nova listagem mostra
   o snapshot.
3. **Given** um nome vazio, inválido ou já usado por um snapshot da instância, **When** o usuário o
   digita, **Then** o motivo aparece abaixo do campo e **Create** fica desabilitado.
4. **Given** o diálogo aberto, **When** o usuário pressiona `Esc` ou fecha, **Then** nada é alterado.

---

### User Story 2 - Apply a Snapshot (Priority: P2)

O usuário volta o disco da instância ao estado de um snapshot, ciente de que o que mudou depois será
descartado.

**Why this priority**: É o que dá valor ao snapshot, mas é destrutivo e depende de P1.

**Independent Test**: Criar um snapshot, ligar a instância, alterar um arquivo, desligar, aplicar o
snapshot, ligar e confirmar que o arquivo voltou ao estado anterior.

**Acceptance Scenarios**:

1. **Given** um snapshot listado, **When** o usuário escolhe **Apply**, **Then** uma confirmação
   informa o nome do snapshot e que as mudanças posteriores no disco serão perdidas, com
   **Cancel** como escolha padrão.
2. **Given** a confirmação aceita, **When** o Lima termina sem erro, **Then** a **Activity** mostra a
   operação concluída.
3. **Given** uma instância protegida contra exclusão, **When** o usuário abre **Snapshots**, **Then**
   **Apply** fica desabilitado com a orientação de usar **Unprotect** antes.
4. **Given** a confirmação cancelada, **When** o diálogo fecha, **Then** nada é alterado.

---

### User Story 3 - Delete a Snapshot (Priority: P3)

O usuário exclui um snapshot de que não precisa mais, liberando espaço.

**Why this priority**: Manutenção; as duas primeiras histórias funcionam sem ela.

**Independent Test**: Excluir um snapshot de teste e confirmar que ele some da lista e que os demais
permanecem.

**Acceptance Scenarios**:

1. **Given** um snapshot listado, **When** o usuário escolhe **Delete**, **Then** uma confirmação
   informa o nome do snapshot e que a exclusão não pode ser desfeita, com **Cancel** como escolha
   padrão.
2. **Given** a confirmação aceita, **When** uma nova listagem não mostra mais o snapshot, **Then** a
   operação termina como concluída.
3. **Given** uma instância protegida contra exclusão, **When** o usuário abre **Snapshots**, **Then**
   **Delete** fica desabilitado com a mesma orientação de **Apply**.

---

### User Story 4 - See That an Instance Has Snapshots (Priority: P2)

O usuário vê, nos detalhes da instância selecionada, quantos snapshots ela tem, e o botão
**Snapshots** destaca quando há algum, sem abrir o diálogo.

**Why this priority**: Evita abrir o diálogo só para saber, e avisa antes de apagar ou clonar uma
instância que guarda pontos de retorno.

**Independent Test**: Selecionar uma instância desligada sem snapshots, criar um e ver o campo e o
botão mudarem sem abrir o diálogo; excluí-lo e ver voltarem ao estado inicial.

**Acceptance Scenarios**:

1. **Given** uma instância desligada, **When** ela é selecionada, **Then** o campo **Snapshots** mostra
   `Reading…` e depois `None` ou o número de snapshots, e o botão só é destacado se houver algum.
2. **Given** uma operação de snapshot concluída (ou não confirmada ou com falha) na instância,
   **When** a **Activity** a mostra, **Then** o campo e o botão refletem a nova leitura.
3. **Given** uma instância ligada, em início ou em desligamento, **When** ela é selecionada, **Then**
   o campo mostra `Shown when stopped` e o botão não é destacado.
4. **Given** o Lima não conseguir listar (por exemplo, disco `raw`), **When** a leitura termina,
   **Then** o campo mostra `Unavailable` e o botão não é destacado.
5. **Given** a atualização manual, **When** o usuário a aciona, **Then** a instância selecionada e
   desligada é lida de novo.

---

### Edge Cases

- **Snapshot criado fora da aplicação**: aparece na próxima leitura (nova seleção, mudança de estado,
  operação de snapshot ou atualização manual), não a cada atualização automática da lista.
- **Leitura que termina depois de a seleção mudar**: o resultado é guardado para a instância lida e
  não altera o que está na tela para outra instância.
- **Instância renomeada, excluída ou recriada com o mesmo nome**: a leitura anterior é descartada.
- **Instância ligada, quebrada ou ocupada**: **Snapshots** fica indisponível e **Instance
  information** explica o motivo.
- **Mudança de estado antes de executar**: se a instância for iniciada, protegida ou removida, ou se
  o snapshot passar a existir (ao criar) ou deixar de existir (ao aplicar ou excluir) entre a escolha
  e a confirmação, a operação é descartada com o motivo e nenhum comando que altere o disco é
  executado.
- **Outras operações durante um snapshot**: enquanto a operação está ativa, as demais ações da
  instância (inclusive **Start**) ficam indisponíveis.
- **Tags repetidas criadas fora da aplicação**: os snapshots repetidos aparecem na lista com
  **Apply** e **Delete** desabilitados e a explicação de que o Lima não consegue identificá-los com
  segurança.
- **Nomes criados fora da aplicação** (com outros caracteres): são exibidos como o Lima os informa e
  podem ser aplicados ou excluídos; o nome nunca é interpretado como opção ou comando. No 2.0.0 um
  nome com espaços aparece cortado, e a ação sobre ele falha na revalidação ou no Lima, ou termina
  como não confirmada.
- **Nome só com dígitos criado fora da aplicação**: aparece com **Apply** e **Delete** desabilitados.
- **Snapshot criado com a instância ligada** (pela linha de comando): aparece na lista; aplicá-lo com
  a instância desligada volta somente o disco, o que a confirmação informa de forma geral.
- **Disco sem suporte**: se o Lima não conseguir listar os snapshots, o diálogo mostra a causa
  redigida, oferece tentar de novo e não oferece **Create**, **Apply** nem **Delete**.
- **Comando que termina sem erro e sem efeito**: ao criar ou excluir, se a nova listagem não mostrar o
  resultado esperado, a operação termina como não confirmada, nunca como sucesso.
- **Aplicação fechada durante a operação**: o Lima continua o comando, como nas demais ações.
- **Enter no campo do nome**: não cria o snapshot acidentalmente; `Esc` fecha.
- **Espaço em disco**: snapshots ocupam mais espaço à medida que o disco muda; a falta de espaço
  aparece como erro redigido do Lima.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST oferecer uma ação **Snapshots** para a instância selecionada,
  disponível somente com ambiente pronto, nome válido, versão do Lima compatível, instância
  `Stopped` e nenhuma operação ativa nela; caso contrário, a ação fica desabilitada e **Instance
  information** explica o motivo.
- **FR-002**: O diálogo **Snapshots** MUST listar os snapshots informados pelo Lima no momento em que
  é aberto, MUST indicar o carregamento, a lista vazia e a falha (com nova tentativa), e MUST avisar
  que o recurso é experimental no Lima.
- **FR-003**: Um nome de snapshot criado pela aplicação MUST começar e terminar com letra ou número,
  usar somente letras, números e ponto, hífen ou sublinhado simples entre eles, ter no máximo 64
  caracteres, conter ao menos uma letra e MUST NOT repetir um snapshot existente; caso contrário, o motivo MUST aparecer abaixo
  do campo e **Create** MUST ficar desabilitado.
- **FR-004**: O diálogo MUST mostrar o comando equivalente do Lima, pronto para copiar, da ação que o
  usuário está preparando ou confirmando.
- **FR-005**: **Apply** e **Delete** MUST pedir confirmação que identifique a instância e o snapshot e
  explique a consequência, com **Cancel** como escolha padrão.
- **FR-006**: **Apply** e **Delete** MUST ficar indisponíveis em instâncias protegidas contra
  exclusão, com a orientação de usar **Unprotect** antes; **Create** MUST continuar disponível.
- **FR-007**: Antes de executar qualquer uma das três ações, a aplicação MUST revalidar, em novas
  listagens do Lima, a elegibilidade da instância e a existência (ou ausência) do snapshot.
- **FR-008**: Cada ação MUST ser executada com argumentos separados, sem shell, e acompanhada na
  **Activity** com a instância e o nome do snapshot; as demais ações da instância ficam indisponíveis
  enquanto durar.
- **FR-009**: **Create** MUST ser confirmado pela presença do snapshot e **Delete** pela ausência dele
  numa nova listagem. **Apply**, que o Lima não permite verificar, MUST ser dado como concluído pelo
  término do comando sem erro.
- **FR-010**: A aplicação MUST NOT oferecer snapshots com a instância ligada, nem iniciar ou desligar
  a instância por causa de um snapshot.
- **FR-011**: Snapshots com nome repetido ou formado só por dígitos MUST ter **Apply** e **Delete**
  desabilitados com explicação.
- **FR-012**: Comportamentos anteriores e a redação de caminhos pessoais em comandos, diagnósticos e
  logs MUST ser preservados, e o log MUST registrar a ação, a instância e o snapshot.

- **FR-013**: O painel de detalhes MUST mostrar o campo **Snapshots** da instância selecionada, com um
  destes valores: `None`, o número de snapshots (repetições contam uma vez cada), `Reading…`,
  `Unavailable` (o Lima não conseguiu listar) ou `Shown when stopped`.
- **FR-014**: O número MUST ser lido somente para a instância selecionada e `Stopped`, fora da
  goroutine da interface, e MUST NOT ser lido a cada atualização automática da lista. Uma nova leitura
  MUST ocorrer quando a seleção muda, quando a instância volta a ficar `Stopped`, quando uma operação
  de snapshot da instância termina (com qualquer desfecho) e na atualização manual.
- **FR-015**: Quando o diálogo **Snapshots** lê a lista com sucesso, o número do campo MUST usar essa
  leitura.
- **FR-016**: O botão **Snapshots** MUST ser destacado com a cor de ação principal quando o número
  for maior que zero, e MUST ter a aparência comum nos demais casos. A cor nunca é a única
  informação: o campo traz o número.

### Key Entities *(include if feature involves data)*

- **Snapshot**: ponto de retorno do disco de uma instância, identificado pelo nome (tag) informado
  pelo Lima.
- **Snapshot Request**: instância, ação (criar, aplicar ou excluir) e nome do snapshot.
- **Operation**: ação de snapshot acompanhada na **Activity**, associada à instância e ao snapshot.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes no Lima **2.0.0** e **2.3.0**, criar, listar, aplicar e excluir
  funcionam numa instância desligada, e aplicar devolve o disco ao conteúdo do momento do snapshot.
- **SC-002**: Em 100% dos casos com instância ligada ou ocupada, nome inválido ou repetido, instância
  protegida (aplicar e excluir) ou mudança surgida antes da execução, nenhum comando que altere o
  disco é executado e o motivo é explicado.
- **SC-003**: Nenhuma operação sem efeito é apresentada como concluída ao criar ou excluir.
- **SC-004**: O usuário cria um snapshot em até 3 interações (abrir, digitar o nome, confirmar).
- **SC-006**: Depois de criar ou excluir um snapshot, o campo e o botão refletem a mudança sem abrir o
  diálogo, em uma leitura, e nenhuma leitura de snapshots ocorre a cada atualização automática.
- **SC-005**: Os diálogos cabem em **800 × 600** e **1024 × 768** nos temas claro e escuro, com
  qualquer quantidade de snapshots, e 100% dos quality gates (`make verify`) continuam aprovados.

## Assumptions

- A lista mostra somente os nomes: é a informação que as duas versões do Lima fornecem de forma
  estruturada. Data e tamanho ficam fora desta versão.
- Os snapshots ficam dentro do disco da instância: são copiados por **Clone** e apagados com a
  exclusão da instância.
- Um snapshot não é uma cópia de segurança: depende do disco da própria instância.
- O indicador não aparece na lista de instâncias; um indicador por linha exigiria ler todas as
  instâncias desligadas e fica para outra revisão.
- Snapshots com a instância ligada, renomear snapshots, exportá-los e agendá-los ficam fora desta
  especificação.
- O suporte validado continua sendo Linux AMD64 com QEMU; instâncias `vz` (macOS) não são validadas.
