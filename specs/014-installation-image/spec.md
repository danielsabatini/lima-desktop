# Feature Specification: Installation Image

**Feature Branch**: `014-installation-image`

**Created**: 2026-12-01

**Status**: Approved (2026-12-01)

**Input**: Na criação de instâncias, permitir selecionar a imagem de instalação quando o modelo do Lima
exige um arquivo local (como o ISO do Windows 11), em vez de falhar porque o arquivo não está no
caminho fixo do modelo.

## Clarifications

### Session 2026-12-01

- Q: O campo **Installation image** aparece para todo convidado Windows ou só para modelos com
  imagem local? → A: Só para modelos cuja imagem da arquitetura do computador é um arquivo local.
- Q: O caminho escolhido é guardado entre usos do diálogo? → A: Não.
- Q: A aplicação verifica o conteúdo do ISO (sistema, idioma, arquitetura)? → A: Não; a falha do
  Lima ou da instalação é apresentada como nas demais criações.
- Q: Trocar a imagem depois da criação ou usar um ISO local em modelos que baixam a imagem? → A:
  Fora do escopo.
- Q: Como passar o caminho ao Lima com segurança? → A: Decidido no planejamento (`research.md`).

## Background

Na [004](../004-instance-creation/spec.md), a criação usa os modelos oficiais do Lima sem alterá-los.
Quase todos os modelos baixam a imagem de um endereço, mas alguns apontam para um **arquivo local**
que o usuário precisa obter antes. No Lima **2.3.0**, são os modelos `windows-11` e `windows` (o
mesmo conteúdo), que esperam:

| Arquitetura | Arquivo esperado pelo modelo |
|---|---|
| x86_64 | `~/Downloads/Win11_25H2_English_x64_v2.iso` |
| aarch64 | `~/Downloads/Win11_25H2_English_Arm64_v2.iso` |

Observado em 2026-12-01 no host de referência (Linux AMD64, Lima 2.3.0):

- Sem o arquivo nesse caminho exato, `limactl create` falha (`failed to download
  ~/Downloads/Win11_25H2_English_x64_v2.iso … no such file or directory`), e a instância fica
  listada como `Stopped`, sem disco, até ser excluída.
- O modelo não pode baixar o ISO: a Microsoft não oferece um endereço fixo, e o modelo avisa que o
  idioma precisa ser **English (United States)**, senão a instalação para no meio.
- O Lima copia o arquivo local para o diretório da instância durante a criação; o arquivo original
  não é alterado e não entra no cache de downloads.
- `limactl template copy --fill`, que a aplicação já usa para ler os modelos, informa a localização
  e a arquitetura de cada imagem.
- O modelo `windows-2025` baixa o ISO de um endereço e não é afetado.

Hoje, para usar esses modelos, o usuário precisa descobrir o nome esperado, renomear o ISO e
salvá-lo em `~/Downloads`, ou editar o modelo pela CLI.

Esta funcionalidade não contraria o FR-003 da 004: o modelo continua sendo um modelo oficial
escolhido na lista; só a **localização da imagem** da arquitetura do computador passa a ser
informada pelo usuário, e somente quando o próprio modelo já espera um arquivo local.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Choose the Installation Image (Priority: P1)

O usuário escolhe um modelo que exige um arquivo local, seleciona o ISO que já tem no computador,
em qualquer pasta e com qualquer nome, e cria a instância.

**Why this priority**: Sem isso, a criação desses modelos falha e deixa uma instância incompleta.

**Independent Test**: Com um ISO de teste fora de `~/Downloads` e com outro nome, criar uma
instância do modelo `windows-11`, confirmar na **Activity** que a criação usou o arquivo escolhido e,
pela CLI do Lima, que a configuração da instância aponta para ele.

**Acceptance Scenarios**:

1. **Given** o diálogo **New instance**, **When** o usuário escolhe um modelo que exige um arquivo
   local, **Then** aparece o campo **Installation image**, com o caminho, um botão para escolher o
   arquivo e o nome do arquivo esperado pelo modelo.
2. **Given** um modelo que baixa a imagem de um endereço, **When** é escolhido, **Then** o campo não
   aparece e o diálogo é o mesmo da 004.
3. **Given** o arquivo esperado pelo modelo existe no caminho do modelo, **When** o modelo é
   escolhido, **Then** o campo vem preenchido com esse caminho e a criação fica disponível.
4. **Given** o campo vazio ou com um arquivo inválido, **When** o diálogo é exibido, **Then** **Create**
   fica desabilitado e o motivo aparece abaixo do campo.
5. **Given** um arquivo válido escolhido, **When** o usuário confirma, **Then** a criação usa esse
   arquivo, o comando equivalente copiável no diálogo inclui a escolha, e o arquivo original não
   é alterado.
6. **Given** o seletor de arquivos aberto, **When** o usuário cancela, **Then** o campo mantém o valor
   anterior.

---

### User Story 2 - Know What the Template Requires (Priority: P2)

Antes de escolher o arquivo, o usuário entende qual imagem o modelo exige e onde obtê-la.

**Why this priority**: Um ISO de idioma ou arquitetura errados só falha no meio da instalação.

**Independent Test**: Escolher o modelo `windows-11` sem o arquivo e conferir as orientações
exibidas.

**Acceptance Scenarios**:

1. **Given** um modelo que exige um arquivo local, **When** é escolhido, **Then** o diálogo mostra a
   arquitetura exigida e o nome do arquivo esperado pelo modelo, como referência.
2. **Given** um modelo de convidado Windows que exige um arquivo local (no Lima 2.3.0, `windows-11`
   e `windows`), **When** é escolhido, **Then** o diálogo informa
   que o ISO deve ser **English (United States)**, da arquitetura do computador, e indica a página
   oficial de download da Microsoft.
3. **Given** um arquivo escolhido, **When** o diálogo calcula o espaço necessário, **Then** considera
   que o Lima copia o arquivo para o diretório da instância e avisa, sem bloquear, quando o espaço
   livre não for suficiente.

---

### Edge Cases

- **Arquivo removido ou alterado depois de escolhido**: a validade é verificada de novo ao confirmar;
  se o arquivo deixar de ser válido, nada é executado e o motivo é informado.
- **Arquivo inválido**: pasta, link quebrado, arquivo vazio ou sem permissão de leitura é recusado,
  com o motivo.
- **Caminho que não pode ser passado ao Lima com segurança** (por exemplo, com quebra de linha ou
  caracteres que alterariam a configuração enviada): é recusado, com o motivo, sem executar nada.
- **Endereço em vez de arquivo** (`http://`, `https://`, `file://`): o campo aceita somente caminhos
  de arquivos locais.
- **Conteúdo do arquivo**: a aplicação não verifica se o ISO é do Windows, do idioma ou da
  arquitetura certos; a falha do Lima ou da instalação é apresentada como nas demais criações.
- **Troca de modelo no diálogo**: ao trocar para um modelo que baixa a imagem, a escolha anterior é
  descartada; ao voltar para um que exige arquivo local, o campo é recalculado.
- **Modelo com imagens de várias arquiteturas**: somente as imagens da arquitetura do computador
  são substituídas; as entradas das demais arquiteturas permanecem como estão. Se o modelo tiver mais
  de uma entrada para a arquitetura do computador (variantes), todas passam a usar o arquivo
  escolhido.
- **Versão do Lima sem modelos com arquivo local** (por exemplo, 2.0.0): o campo nunca aparece.
- **Pasta pessoal no caminho**: comandos, diagnósticos e logs mostram o caminho redigido (`~`), como
  nas demais operações.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Para o modelo escolhido, a aplicação MUST identificar se a imagem da arquitetura do
  computador é um arquivo local, a partir do modelo resolvido informado pelo Lima.
- **FR-002**: Somente para esses modelos, o diálogo **New instance** MUST mostrar o campo
  **Installation image**, com o caminho escolhido, um botão para abrir o seletor de arquivos e o
  nome do arquivo esperado pelo modelo.
- **FR-003**: Quando o arquivo esperado existir no caminho do modelo e for válido pelo FR-004, o
  campo MUST vir preenchido
  com ele; caso contrário, MUST vir vazio, e o seletor MUST abrir na pasta do caminho do modelo,
  quando ela existir.
- **FR-004**: O campo MUST aceitar somente um arquivo regular, legível e não vazio, informado por
  caminho local; endereços MUST NOT ser aceitos.
- **FR-005**: Caminhos que não possam ser passados ao Lima sem alterar o significado da
  configuração MUST ser recusados com o motivo.
- **FR-006**: Enquanto o campo for exigido e não tiver um arquivo válido, **Create** MUST ficar
  desabilitado, com o motivo abaixo do campo.
- **FR-007**: Antes de executar, a aplicação MUST verificar de novo a validade do arquivo, além das
  verificações já feitas na criação.
- **FR-008**: A criação MUST substituir somente a localização das imagens da arquitetura do
  computador; o restante do modelo MUST permanecer como o Lima o fornece.
- **FR-009**: O comando equivalente mostrado em **New instance** MUST incluir a imagem escolhida
  e produzir o mesmo resultado de criação quando executado no terminal, com o caminho da pasta
  pessoal redigido. O botão **CLI** da lista de ações de uma instância existente continua mostrando
  os comandos aplicáveis a essa instância.
- **FR-010**: O diálogo MUST mostrar a arquitetura exigida e, para modelos de convidado Windows que
  exigem arquivo local (no Lima 2.3.0, `windows-11` e `windows`), que o ISO deve ser **English
  (United States)**, com a página oficial de download da Microsoft.
- **FR-011**: O aviso de espaço livre da criação MUST considerar também o tamanho do arquivo
  escolhido, sem bloquear a criação.
- **FR-012**: A aplicação MUST NOT alterar, mover ou copiar o arquivo escolhido; a cópia para a
  instância é feita pelo Lima.
- **FR-013**: O caminho escolhido MUST NOT ser guardado entre usos do diálogo.
- **FR-014**: Comportamentos anteriores da criação, incluindo os modelos que baixam a imagem, MUST
  ser preservados, e o log MUST registrar a criação sem expor o caminho pessoal.

### Key Entities *(include if feature involves data)*

- **Template**: um modelo oficial com o driver exigido, o sistema convidado, a arquitetura do
  computador, a localização da imagem dessa arquitetura e se ela é um arquivo local.
- **Image File**: o resultado da inspeção do arquivo escolhido (tamanho ou motivo da recusa).
- **Create Request**: passa a incluir a imagem de instalação e a sua arquitetura, quando exigidas.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% das tentativas com modelo que exige arquivo local e sem arquivo válido, nenhum
  `limactl create` é executado e nenhuma instância incompleta é deixada.
- **SC-002**: No Lima **2.3.0**, uma instância do modelo `windows-11` é criada a partir de um ISO
  fora de `~/Downloads` e com outro nome, sem renomear ou mover o arquivo, e a configuração da
  instância aponta para ele.
- **SC-003**: No Lima **2.0.0** e **2.3.0**, a criação a partir de modelos que baixam a imagem
  continua igual, com os testes anteriores aprovados.
- **SC-004**: O usuário cria uma instância de um modelo com arquivo local em até 4 interações além
  da criação comum (escolher o modelo, abrir o seletor, escolher o arquivo, confirmar).
- **SC-005**: O diálogo cabe em **800 × 600** e **1024 × 768** nos temas claro e escuro, e 100% dos
  quality gates (`make verify`) continuam aprovados.

## Assumptions

- A imagem é escolhida somente na criação. Alterá-la depois, pelo **Edit**, fica fora do escopo: o
  Lima usa o ISO só na primeira instalação.
- Modelos que baixam a imagem de um endereço não ganham o campo; usar um ISO local no lugar de um
  download (por exemplo, no `windows-2025`) fica fora do escopo.
- A instalação do Windows continua experimental no Lima e não é validada por esta funcionalidade
  além da criação; o início e a instalação seguem as limitações registradas na 004.
- A regra é genérica (modelo com imagem local), não restrita ao Windows; só os textos sobre idioma e
  download são específicos dos convidados Windows (no Lima 2.3.0, `windows-11` e `windows`).
- O mecanismo para informar a imagem ao Lima e a forma segura de passar o caminho são decididos no
  planejamento (`research.md`).
- Instâncias incompletas criadas antes desta funcionalidade continuam sendo excluídas pelo usuário,
  como na 004.
- O suporte validado continua sendo Linux AMD64 com QEMU.
