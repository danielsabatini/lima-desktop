# Feature Specification: Instance Editing

**Feature Branch**: `006-instance-editing`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: User description: "Editar máquinas pela aplicação (comando básico edit do Lima)."

## Clarifications

### Session 2026-11-30

- Q: O que poderá ser editado na máquina desligada? → A: CPUs, memória, disco (sem diminuir) e
  compartilhamento da pasta pessoal somente leitura, igual à criação.
- Q: E se a máquina já compartilhar outras pastas configuradas pelo terminal? → A: Só altera
  compartilhamentos se o usuário mudar essa opção; quando houver outras pastas, avisa que a
  mudança as substitui.
- Q: Onde fica o botão Edit? → A: No quadro de detalhes, ao lado de "CLI" (antes "CLI commands").

## Background

Nas funcionalidades [001](../001-instance-manager/spec.md) a
[005](../005-long-operations/spec.md), a aplicação cria e gerencia instâncias, mas alterar os
recursos ou o compartilhamento exige usar `limactl edit` no terminal, como a própria área
"Instance information" ainda orienta.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Edit Resources of a Stopped Instance (Priority: P1)

O usuário altera CPUs, memória e disco de uma instância desligada sem abrir o terminal, e
acompanha a edição na área de atividade.

**Why this priority**: É o caso principal do comando básico `edit` que faltava na interface.

**Independent Test**: Alterar CPUs, memória e disco de uma instância desligada e conferir pela CLI
do Lima que os novos valores foram aplicados.

**Acceptance Scenarios**:

1. **Given** uma instância desligada e sem operação em andamento, **When** o usuário aciona "Edit",
   **Then** vê os campos de CPUs, memória e disco já preenchidos com os valores atuais da instância,
   o comando equivalente da CLI e os botões "Save" (desabilitado enquanto nada mudar) e "Cancel".
2. **Given** uma instância ligada ou com operação em andamento, **When** o usuário a seleciona,
   **Then** o botão "Edit" fica indisponível, com o motivo na área "Instance information".
3. **Given** um valor inválido ou um disco menor que o atual, **When** o usuário o informa,
   **Then** "Save" fica desabilitado, com o limite explicado.
4. **Given** alterações válidas, **When** o usuário confirma em "Save", **Then** a edição aparece na
   área de atividade como em andamento e, ao concluir, os detalhes da instância mostram os valores
   informados pelo Lima.
5. **Given** o diálogo de edição aberto, **When** o usuário cancela, **Then** nada é alterado.

---

### User Story 2 - Change Home Folder Sharing (Priority: P2)

O usuário ativa ou desativa o compartilhamento somente leitura da sua pasta pessoal em uma
instância desligada, preservando pastas configuradas fora da aplicação quando não mexer nisso.

**Why this priority**: Completa a paridade com as opções de criação sem destruir configurações
avançadas feitas pela CLI.

**Independent Test**: Editar apenas CPUs de uma instância com uma pasta extra configurada pela CLI e
conferir que a pasta extra continua lá; depois, alterar o compartilhamento e conferir o aviso e o
resultado.

**Acceptance Scenarios**:

1. **Given** uma instância sem compartilhamentos ou apenas com a pasta pessoal somente leitura,
   **When** o diálogo abre, **Then** a opção "Share my home folder with the instance (read-only)"
   reflete o estado atual.
2. **Given** uma instância com pastas configuradas fora da aplicação (outros diretórios ou escrita),
   **When** o usuário edita apenas CPUs, memória ou disco sem mexer no compartilhamento, **Then** as
   pastas existentes são preservadas.
3. **Given** uma instância com pastas configuradas fora da aplicação, **When** o usuário altera a
   opção de compartilhamento, **Then** vê um aviso claro de que as pastas atuais serão substituídas
   antes de poder salvar.

---

### User Story 3 - Update Instance Information Guidance (Priority: P3)

A área "Instance information" deixa de mandar o usuário usar `limactl edit` no terminal e mantém
apenas informações úteis que a tela ainda não mostra no momento da ação.

**Why this priority**: Evita orientação desatualizada depois que a aplicação passa a editar.

**Independent Test**: Selecionar uma instância e conferir os avisos exibidos.

**Acceptance Scenarios**:

1. **Given** qualquer instância selecionada, **When** o usuário vê "Instance information", **Then**
   não aparece mais a instrução de usar `limactl edit` no terminal para alterar recursos.

---

### Edge Cases

- **Instância ligada antes de confirmar "Save"**: a edição é revalidada antes de rodar e recusada
  com o motivo, sem executar o comando.
- **Pastas alteradas fora da aplicação com o diálogo aberto**: se a edição incluir
  compartilhamentos, a aplicação descarta o pedido e pede para reabrir o diálogo.
- **Disco atual não inteiro ou menor que 5 GiB**: o mínimo aceito é arredondado para cima em GiB
  inteiros (ao menos 5 GiB), para nunca tentar reduzir o disco.
- **Configuração de pastas desconhecida pelo Lima**: a opção de compartilhamento fica desabilitada,
  com explicação, permitindo editar apenas os recursos.
- **Pasta pessoal não compartilhável pelo caminho**: a opção fica desabilitada, como na criação.
- **Disco maior que o espaço livre conhecido**: gera aviso, sem impedir a edição.
- **Falha do `limactl edit`**: a operação termina como erro na área de atividade, com acesso à
  mensagem, à ação sugerida e ao diagnóstico.
- **Comandos equivalentes**: o botão "CLI" mantém o diálogo "CLI commands for <name>" somente com
  as ações que não exigem valores digitados, e o diálogo de edição mostra o comando `limactl edit`
  correspondente ao que foi alterado.

## Requirements *(mandatory)*

### Functional Requirements

#### Availability and Entry Point (User Story 1)

- **FR-001**: A aplicação MUST oferecer o botão "Edit" no quadro de detalhes, imediatamente à
  esquerda de "CLI" e com a mesma largura, visível quando uma instância estiver selecionada.
- **FR-002**: "Edit" MUST ficar disponível somente quando o ambiente estiver pronto, a instância
  estiver `Stopped`, não houver operação em andamento sobre ela, o nome for válido e ela não exigir
  um Lima mais novo; caso contrário, o motivo MUST aparecer em "Instance information".

#### Editing Resources (User Story 1)

- **FR-003**: O diálogo MUST preencher CPUs, memória e disco com os valores atuais informados pelo
  Lima, em números inteiros (disco em GiB arredondado para cima, no mínimo 5 GiB).
- **FR-004**: CPUs e memória MUST respeitar os limites do computador (1 até o total conhecido); o
  disco MUST NOT ser menor que o atual da instância nem exceder o máximo aceito (100000 GiB).
- **FR-005**: Um disco maior que o espaço livre conhecido MUST gerar aviso, sem bloquear a edição.
- **FR-006**: "Save" MUST ficar habilitado somente quando todos os valores forem válidos e ao menos
  um valor (recurso ou compartilhamento) diferir do atual.
- **FR-007**: A aplicação MUST mostrar em tempo real o comando equivalente `limactl edit` com as
  opções alteradas, permitindo copiá-lo antes de salvar.
- **FR-008**: A edição MUST ser revalidada antes de executar e acompanhada na área de atividade como
  uma operação `Edit`, confirmada por uma nova listagem do Lima mostrando os valores esperados.

#### Home Folder Sharing (User Story 2)

- **FR-009**: O diálogo MUST oferecer o compartilhamento somente leitura da pasta pessoal, iniciado
  conforme o que o Lima informa para a instância, e MUST NOT oferecer escrita.
- **FR-010**: Quando o usuário não alterar o compartilhamento, a aplicação MUST NOT enviar opções de
  montagem ao `limactl edit`, preservando qualquer pasta configurada fora dela.
- **FR-011**: Quando a instância tiver pastas configuradas fora da aplicação (qualquer pasta além da
  pessoal somente leitura) e o usuário alterar a opção de compartilhamento, o diálogo MUST avisar
  que as pastas atuais serão substituídas.

#### Guidance and Preservation (User Story 3)

- **FR-012**: A área "Instance information" MUST NOT orientar o usuário a usar `limactl edit` no
  terminal.
- **FR-013**: Comportamentos anteriores MUST ser preservados, com redação de informações sensíveis
  nos comandos, nos diagnósticos e no log.

### Key Entities *(include if feature involves data)*

- **Edit Request**: instância alvo e apenas os campos alterados (CPUs, memória, disco e opção de
  compartilhamento da pasta pessoal).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% das edições testadas nas duas versões do Lima suportadas (2.0.0 e 2.3.0), os
  novos valores informados pelo Lima correspondem aos escolhidos.
- **SC-002**: Em 100% dos casos testados em que apenas recursos são alterados, pastas previamente
  configuradas na instância são preservadas.
- **SC-003**: Em 100% das entradas inválidas, tentativas de reduzir o disco ou edições sem mudança,
  nada é executado e o motivo é explicado.
- **SC-004**: 100% dos cenários das funcionalidades anteriores continuam aprovados.

## Assumptions

- Outras opções de `limactl edit` (edição de arquivo YAML, redes, portas, pastas arbitrárias ou
  escrita) ficam fora do escopo e continuam pela CLI do Lima.
- A edição do disco só aumenta o tamanho, por limitação do próprio Lima.
- Linux AMD64 continua sendo a única plataforma validada; textos da interface em inglês.
