# Feature Specification: Clone with Additional Disks

**Feature Branch**: `021-clone-with-disks`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Input**: Permitir clonar uma instância com discos adicionais, com a cópia igual à original: cada
disco é copiado com os dados e anexado à nova instância no mesmo caminho do convidado.

## Clarifications

### Session 2026-12-03

- Q: A cópia de uma instância com discos deve levar os discos? → A: Sim. Uma cópia que não seja
  igual à original não faz sentido para o responsável.
- Q: Como nomear os discos copiados? → A: `<disco>-<nova instância>`, por exemplo `data-lab-3`.
- Q: E com Lima anterior à 2.3.0? → A: **Clone** continua indisponível para instâncias com discos
  adicionais, como na [020](../020-disk-attachment-safety/spec.md), porque o convidado formataria a
  cópia de um disco com outro nome no primeiro boot.

## Background

A [020](../020-disk-attachment-safety/spec.md) bloqueou o **Clone** de instâncias com discos
adicionais, porque `limactl clone` copia as referências e não os discos: a cópia compartilharia os
discos da original.

O Lima não tem comando para copiar um disco, mas `limactl disk import <novo> <arquivo>` cria um disco
copiando um arquivo. Em 2026-12-03, com o Lima 2.3.0 e um convidado Debian 13: dois discos (um com
ponto de montagem personalizado) foram copiados com `disk import`, a instância foi clonada com
`limactl clone --set` apontando para as cópias, e a cópia subiu com os dados nos mesmos caminhos.
Uma alteração feita na cópia não apareceu na original.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Clone an Instance with Its Disks (Priority: P1)

O usuário clona uma instância desligada que tem discos adicionais e recebe uma cópia igual, com os
próprios discos.

**Why this priority**: É o objetivo da funcionalidade.

**Independent Test**: Gravar um arquivo num disco adicional, desligar, clonar, ligar a cópia e ler o
arquivo no mesmo caminho; alterar na cópia e confirmar que a original não mudou.

**Acceptance Scenarios**:

1. **Given** Lima 2.3.0 ou posterior e uma instância desligada com discos adicionais, **When** o
   usuário abre **Clone**, **Then** o diálogo lista cada disco e o nome da cópia
   (`<disco>-<nova instância>`), informa que os dados são copiados e soma o tamanho dos discos ao
   aviso de espaço livre.
2. **Given** o nome da nova instância alterado no diálogo, **When** o usuário digita, **Then** os
   nomes dos discos copiados acompanham.
3. **Given** a confirmação, **When** a operação termina, **Then** a cópia existe, cada disco copiado
   está anexado a ela no mesmo caminho do convidado e com as mesmas opções, e a original continua
   com os seus discos.
4. **Given** a operação em andamento, **When** o usuário olha a **Activity**, **Then** vê uma etapa
   para cada disco copiado e a etapa do clone.

---

### User Story 2 - Recover from a Failed Clone (Priority: P2)

Se a operação falhar no meio, o usuário sabe o que ficou criado e como remover.

**Why this priority**: São vários passos; uma falha não pode deixar sobras sem explicação.

**Independent Test**: Simular falha na cópia do segundo disco e conferir que a mensagem lista o
disco já copiado e como excluí-lo.

**Acceptance Scenarios**:

1. **Given** uma falha ao copiar um disco, **When** a operação termina, **Then** a instância não é
   clonada e a mensagem lista os discos já copiados, que podem ser excluídos em **Disks**.
2. **Given** uma falha no clone depois de copiar os discos, **When** a operação termina, **Then** a
   mensagem lista os discos copiados e, se a cópia incompleta existir, como removê-la, como na
   [012](../012-instance-clone/spec.md).

---

### Edge Cases

- **Nome de disco ocupado**: se `<disco>-<nova instância>` já existir, a aplicação usa
  `<disco>-<nova instância>-2`, `-3` e assim por diante.
- **Nome longo demais**: se o nome passar do limite do Lima (76 caracteres), a parte do disco é
  encurtada para caber, mantendo `-<nova instância>`; se ainda assim não couber, o motivo aparece e
  **Clone** fica desabilitado.
- **Disco ausente**: se a origem anexa um disco que não existe mais, **Clone** fica desabilitado
  com o motivo e a orientação de desanexá-lo no **Edit**.
- **Disco compartilhado com outra instância**: **Clone** fica desabilitado até o compartilhamento
  ser desfeito, como orienta a 020.
- **Disco com `mount: false` ou opções de formatação**: as opções são mantidas na cópia.
- **Imagem dependente de outro arquivo**: a operação é recusada antes de copiar qualquer disco,
  pois a cópia da imagem continuaria dependendo do arquivo original.
- **Espaço insuficiente**: o aviso não impede a operação, como na 012; a falha do Lima é exibida.
- **Mudança antes de executar**: se a origem deixar de estar desligada, mudar de discos, ou um nome
  de cópia passar a existir, a operação é descartada sem criar nada.
- **Aplicação fechada durante a operação**: o passo em andamento continua no Lima; os passos
  seguintes não ocorrem, e o usuário vê os discos já copiados em **Disks**.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Com Lima 2.3.0 ou posterior, **Clone** MUST ficar disponível para instâncias com
  discos adicionais, desde que todos existam e nenhum esteja anexado a outra instância. Com versões
  anteriores ou desconhecidas, a regra da 020 MUST continuar valendo.
- **FR-002**: O diálogo **Clone** MUST listar cada disco a copiar e o nome da cópia, MUST informar
  que os dados são copiados e MUST somar o tamanho dos discos ao aviso de espaço livre.
- **FR-003**: O nome de cada cópia MUST ser `<disco>-<nova instância>`, com sufixo `-2`, `-3`… se
  ocupado e encurtamento da parte do disco se passar de 76 caracteres.
- **FR-004**: A operação MUST copiar cada disco com `limactl disk import` e depois clonar a instância
  com `limactl clone`, substituindo em `additionalDisks` cada disco pela cópia e preservando o
  caminho no convidado (o configurado, ou o padrão `/mnt/lima-<disco original>`) e as demais
  opções.
- **FR-005**: Antes de executar, a aplicação MUST revalidar a origem, os discos e os nomes das cópias
  em novas listagens.
- **FR-006**: A **Activity** MUST mostrar uma etapa para cada disco copiado e a do clone, e o
  resultado MUST ser confirmado como na 012, verificando também que a cópia anexa as cópias dos
  discos.
- **FR-007**: Em falha, a aplicação MUST NOT apagar nada por conta própria e MUST listar o que foi
  criado e como remover.
- **FR-008**: O comando equivalente mostrado em **CLI** MUST reproduzir os passos.
- **FR-009**: O diálogo e a **Activity** MUST caber em 800 × 600 e 1024 × 768, nos temas claro e
  escuro.

### Key Entities

- **Disk Copy**: disco da origem, nome da cópia e caminho no convidado.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes de integração no Lima 2.3.0, a cópia sobe com os dados dos discos
  nos mesmos caminhos, e alterá-la não muda a original.
- **SC-002**: Em 100% dos testes, nenhum disco termina anexado à original e à cópia ao mesmo tempo.
- **SC-003**: Em 100% das falhas simuladas, a mensagem lista tudo o que foi criado.
- **SC-004**: 100% dos quality gates (`make verify`) permanecem aprovados.

## Assumptions

- A cópia lê o arquivo interno do disco no diretório do Lima (`_disks/<disco>/datadisk`), porque o
  Lima não oferece comando de cópia. O uso de arquivo interno será justificado no `research.md`,
  como exige o Princípio IV da constituição.
- A cópia ocupa o espaço real do disco, que pode ser grande, e pode demorar.
- Os snapshots da instância seguem a regra da 012 (vão com a cópia); discos adicionais não têm
  snapshots próprios no Lima.
