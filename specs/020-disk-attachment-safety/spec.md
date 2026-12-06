# Feature Specification: Disk Attachment Safety

**Feature Branch**: `020-disk-attachment-safety`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Input**: Corrigir regras da [017](../017-disk-management/spec.md) que permitem perder dados ou criar
configurações que falham: um disco anexado a mais de uma instância, cópias de instância que
compartilham os discos da original e discos de nome longo, que versões anteriores ao Lima 2.3.0
formatam a cada inicialização.

## Clarifications

### Session 2026-12-03

- Q: Um disco pode ser anexado a mais de uma instância? → A: Não. Um disco, uma instância.
- Q: O que o **Clone** faz com uma instância que tem discos adicionais? → A: A cópia deve ser igual
  à original, inclusive os discos com os dados. Isso fica para a especificação 021 (Lima 2.3.0 ou
  posterior). Até lá, o **Clone** fica bloqueado para essas instâncias: uma cópia diferente da
  original ou que compartilhe discos não é aceita.

## Background

Na validação da [019](../019-instance-tabs/validation.md), o responsável anexou o mesmo disco a duas
instâncias desligadas. A 017 permitia isso, porque o Lima aceita a configuração e trava o disco
enquanto uma delas está ligada.

Na mesma análise, foram verificados dois problemas:

- `limactl clone`, no Lima 2.0.0 e 2.3.0, copia `additionalDisks` sem copiar os discos: a cópia
  passa a compartilhá-los com a original.
- Antes do Lima 2.3.0, o convidado identifica um disco pelo rótulo `lima-<nome>` do sistema de
  arquivos, que o ext4 corta em 16 caracteres. Com um nome de mais de 11 caracteres, o rótulo nunca
  confere e o disco é formatado de novo a cada inicialização. Reproduzido com o Lima 2.0.0 e um
  convidado Debian 13: o arquivo gravado em `longdiskname1` sumiu no segundo boot, enquanto o de
  `short1` foi preservado. No Lima 2.3.0, os dois foram preservados.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Never Lose a Disk on Boot (Priority: P1)

Com Lima anterior à 2.3.0, o usuário não consegue criar nem anexar um disco cujo nome levaria o
convidado a formatá-lo em toda inicialização.

**Why this priority**: É perda de dados silenciosa.

**Independent Test**: Com o Lima 2.0.0, tentar criar um disco de 12 caracteres e anexar a uma
instância um disco de nome longo criado pela linha de comando.

**Acceptance Scenarios**:

1. **Given** Lima anterior à 2.3.0, **When** o usuário digita em **New disk** um nome com mais de 11
   caracteres, **Then** o motivo aparece abaixo do campo e **Create** fica desabilitado.
2. **Given** Lima anterior à 2.3.0 e um disco de nome longo criado fora da aplicação, **When** o
   usuário abre **Edit** de uma instância, **Then** o disco aparece desabilitado com a explicação,
   e pode ser desmarcado se já estiver anexado.
3. **Given** Lima 2.3.0 ou posterior, **When** o usuário usa nomes longos, **Then** nada muda em
   relação à 017.
4. **Given** Lima anterior à 2.3.0 e uma instância que já anexa um disco de nome longo, **When** o
   usuário a seleciona, **Then** **Instance information** avisa que esse disco é formatado a cada
   inicialização.

---

### User Story 2 - One Disk, One Instance (Priority: P1)

O usuário não consegue anexar a uma instância um disco que outra instância já anexa.

**Why this priority**: É o problema relatado.

**Independent Test**: Anexar um disco à `lab-1`, abrir **Edit** da `lab-2` e confirmar que o disco
está desabilitado com o nome da `lab-1`.

**Acceptance Scenarios**:

1. **Given** um disco anexado à `lab-1`, **When** o usuário abre **Edit** da `lab-2`, **Then** o disco
   aparece desabilitado como `<disco> (attached to lab-1)`.
2. **Given** um disco anexado a duas instâncias, criado antes desta correção ou pela linha de
   comando, **When** o usuário abre **Edit** de qualquer uma delas, **Then** o disco aparece marcado
   e pode ser desmarcado, com o aviso de que outra instância também o anexa.
3. **Given** a mesma situação, **When** o usuário seleciona a instância, **Then** **Instance
   information** avisa que o disco está anexado também a outra instância, nomeando-a.
4. **Given** um disco livre ao abrir **Edit** e anexado a outra instância antes de **Save**, **When**
   o usuário salva, **Then** a operação é descartada com o motivo, sem alterar a instância.

---

### User Story 3 - Clone Only Identical Copies (Priority: P2)

O usuário não consegue clonar uma instância com discos adicionais enquanto a cópia não puder levar
os discos.

**Why this priority**: Evita uma cópia que compartilha discos ou difere da original.

**Independent Test**: Selecionar uma instância desligada com um disco anexado e conferir **Clone**
desabilitado com o motivo.

**Acceptance Scenarios**:

1. **Given** uma instância desligada com discos adicionais, **When** o usuário a seleciona, **Then**
   **Clone** fica desabilitado e **Instance information** explica que a cópia ainda não leva os
   discos e que é preciso desanexá-los no **Edit** para clonar.
2. **Given** uma instância desligada sem discos adicionais, **When** o usuário usa **Clone**, **Then**
   o comportamento é o da [012](../012-instance-clone/spec.md).
3. **Given** um disco anexado à origem depois de abrir o diálogo **Clone**, **When** o usuário
   confirma, **Then** a operação é descartada com o motivo, sem criar a cópia.

---

### Edge Cases

- **Configuração não informada pelo Lima**: sem saber os discos de uma instância, a aplicação não
  sabe se ela anexa um disco. **Edit** de outra instância trata o disco como possivelmente anexado
  e o desabilita com explicação; **Clone** fica desabilitado para a própria instância.
- **Falha ao listar as instâncias**: **Edit** não oferece anexar nenhum disco.
- **Versão do Lima desconhecida**: aplicam-se as regras das versões anteriores à 2.3.0.
- **Disco de nome longo já anexado (Lima anterior à 2.3.0)**: a aplicação nunca o remove por conta
  própria; o usuário decide.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Com Lima anterior à 2.3.0 ou de versão desconhecida, o nome de um disco novo MUST ter
  no máximo 11 caracteres; caso contrário, o motivo MUST aparecer abaixo do campo e **Create** MUST
  ficar desabilitado.
- **FR-002**: Com Lima anterior à 2.3.0 ou de versão desconhecida, **Edit** MUST NOT permitir anexar
  um disco de nome com mais de 11 caracteres, e MUST permitir desanexá-lo.
- **FR-003**: Com Lima anterior à 2.3.0 ou de versão desconhecida, **Instance information** MUST
  avisar quando a instância anexa um disco de nome com mais de 11 caracteres.
- **FR-004**: **Edit** MUST NOT permitir anexar um disco que outra instância anexa, ou que pode
  estar anexado a uma instância cuja configuração não foi informada. O motivo MUST nomear a
  instância quando conhecida.
- **FR-005**: Um disco já anexado à instância e também a outra MUST continuar marcado e desmarcável,
  e **Instance information** MUST avisar do compartilhamento, nomeando as outras instâncias.
- **FR-006**: Antes de executar **Save** com discos a anexar, a aplicação MUST revalidar, em nova
  listagem de instâncias, que nenhum deles está anexado a outra instância.
- **FR-007**: **Clone** MUST ficar indisponível para instâncias com discos adicionais, ou cuja
  configuração de discos não foi informada, com o motivo em **Instance information**. A revalidação
  antes de executar MUST aplicar a mesma regra. Este requisito complementa o FR-001 da
  [012](../012-instance-clone/spec.md).
- **FR-008**: Esta correção MUST NOT alterar a configuração de nenhuma instância nem disco por conta
  própria.

### Key Entities

Nenhuma entidade nova.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Com o Lima 2.0.0, em 100% dos testes, nenhum disco de nome com mais de 11 caracteres é
  criado ou anexado pela aplicação.
- **SC-002**: Em 100% dos testes, nenhum disco termina anexado a duas instâncias pela aplicação, e
  nenhuma cópia é criada a partir de uma instância com discos adicionais.
- **SC-003**: 100% dos quality gates (`make verify`) permanecem aprovados.

## Assumptions

- O limite de 11 caracteres vem do rótulo `lima-<nome>` com 16 caracteres no ext4. Outros sistemas
  de arquivos têm limites diferentes, mas o ext4 é o padrão e o mais restritivo dos casos comuns.
- A versão 2.3.0 é a primeira com a correção do Lima, conforme o código-fonte de
  `05-lima-disks.sh` nas versões 2.0.0 a 2.3.0.
- O compartilhamento já existente (por exemplo, `lab-1` e `lab-2`) é resolvido pelo usuário no
  **Edit**.
- A cópia de instâncias com discos fica para a especificação 021.
