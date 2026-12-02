# Feature Specification: Settings Dialog

**Feature Branch**: `016-settings-window`

**Created**: 2026-12-02

**Status**: Approved (2026-12-02), validated

**Input**: Trocar o ícone de chave inglesa da barra superior por uma engrenagem e fazer esse botão
abrir uma área de configurações do Lima e do Lima Desktop, organizada em seções, tendo o
**Troubleshoot** como primeiro item, para facilitar a inclusão de outras configurações depois.

## Clarifications

### Session 2026-12-01

- Q: A mudança altera a spec [010](../010-top-bar-and-help/spec.md)? → A: Não. A 010 está aprovada,
  implementada e validada; esta funcionalidade substitui o FR-003 da 010 sem reescrevê-la.
- Q: Qual configuração entra depois do **Troubleshoot**? → A: O local onde ficam as instâncias
  (`LIMA_HOME`). Fica fora do escopo desta funcionalidade e será especificada à parte.
- Q: A área **Settings** pode nascer só com o **Troubleshoot**, mesmo o Princípio II vetando
  flexibilidade para requisitos hipotéticos? → A: Sim. O responsável aprovou; o desvio MUST ser
  registrado no Complexity Tracking do `plan.md`, citando o local das instâncias como a próxima
  seção prevista.

### Session 2026-12-02

- Q: A área **Settings** é um diálogo modal ou uma janela própria do sistema? → A: Diálogo modal
  sobre a janela principal, no mesmo padrão de **Help**, **CLI** e **Edit** (opção A, aprovada a
  partir de um mockup).

## Background

Na [010](../010-top-bar-and-help/spec.md), o botão **Troubleshoot** da barra superior recebeu um
ícone de chave inglesa (FR-003) e abre direto o diálogo com o arquivo de log, a última falha, os
avisos do ambiente e **Check environment again** ([001](../001-instance-manager/spec.md), FR-042 e
FR-043c).

O responsável pretende reunir nesse botão as configurações do Lima e do Lima Desktop. A primeira
configuração prevista, o local das instâncias, muda a relação com a CLI do Lima e com as instâncias
existentes, e por isso terá especificação própria. Esta funcionalidade entrega somente a estrutura:
o ícone de engrenagem e a área **Settings** organizada em seções, com o **Troubleshoot** como
primeira seção e sem mudança no seu conteúdo.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Open Settings and Reach Troubleshoot (Priority: P1)

O usuário clica no ícone de engrenagem da barra superior, abre a área **Settings** e encontra o
**Troubleshoot**, já selecionado, com as mesmas informações e ações de antes.

**Why this priority**: É a mudança pedida e não pode piorar o acesso ao diagnóstico, que é usado
justamente quando algo falhou.

**Independent Test**: Provocar uma falha numa instância de teste, abrir **Settings** pela
engrenagem e conferir log, última falha, avisos e **Check environment again**, comparando com o
comportamento anterior.

**Acceptance Scenarios**:

1. **Given** a janela aberta, **When** o usuário observa a barra superior, **Then** vê, no grupo de
   utilitários, **Refresh**, **Settings** com ícone de engrenagem e **Help** (`?`), e nenhum ícone de
   chave inglesa.
2. **Given** a barra superior, **When** o usuário aciona **Settings**, **Then** abre a área
   **Settings** com a lista de seções, a seção **Troubleshoot** selecionada e o seu conteúdo
   visível.
3. **Given** a seção **Troubleshoot** aberta, **Then** ela mostra o arquivo de log com **Open logs
   folder**, a última falha (ou `No recent failures`), os avisos do ambiente quando houver e **Check
   environment again**, com os mesmos textos e comportamentos de antes.
4. **Given** a seção **Troubleshoot** aberta, **When** o usuário aciona **Check environment
   again**, **Then** a área **Settings** fecha e o ambiente é verificado de novo, como antes.
5. **Given** a área **Settings** aberta, **When** o usuário pressiona `Esc` ou aciona **Close**,
   **Then** ela fecha e o foco volta ao botão **Settings**.

---

### User Story 2 - Updated Icon Legend (Priority: P2)

O usuário consulta o diálogo **Help** e encontra o novo ícone de engrenagem descrito na legenda da
barra superior.

**Why this priority**: Sem tooltips, o **Help** é a referência dos ícones; uma legenda desatualizada
confundiria o usuário.

**Independent Test**: Abrir **Help** e conferir a linha da barra superior.

**Acceptance Scenarios**:

1. **Given** o diálogo **Help** aberto, **When** o usuário lê a legenda da barra superior, **Then**
   ela descreve **Settings** com o ícone de engrenagem e informa que o **Troubleshoot** fica dentro
   dele, sem mencionar a chave inglesa.

---

### Edge Cases

- **Lima indisponível (tela de setup)**: **Settings** e a seção **Troubleshoot** continuam acessíveis
  pela barra superior, como o **Troubleshoot** era antes.
- **Verificação em andamento**: na seção **Troubleshoot**, **Check environment again** aparece
  desabilitado com o texto de verificação em andamento, como antes.
- **Sem falha recente ou sem arquivo de log**: a seção mostra `No recent failures` ou `Log file
  unavailable`, como antes.
- **Pasta de log que não abre**: a seção mostra o aviso para copiar o caminho, como antes.
- **Janela pequena**: em 800 × 600, a lista de seções e o conteúdo do **Troubleshoot** cabem sem
  cortar controles; o conteúdo rola quando não couber na altura.
- **Abertura repetida**: acionar **Settings** com a área já aberta não abre uma segunda cópia.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O botão da barra superior que hoje abre o **Troubleshoot** MUST passar a se chamar
  **Settings** e usar um ícone de engrenagem, mantendo a posição entre **Refresh** e **Help**. Este
  requisito substitui o FR-003 da [010](../010-top-bar-and-help/spec.md).
- **FR-002**: Acionar **Settings** MUST abrir a área **Settings**, com a lista de seções e o conteúdo
  da seção selecionada. A área MUST ser um diálogo modal sobre a janela principal, no mesmo padrão
  de **Help**, **CLI** e **Edit**.
- **FR-003**: A área **Settings** MUST ter uma única seção, **Troubleshoot**, que MUST vir
  selecionada ao abrir. A lista de seções MUST permanecer visível mesmo com uma seção só, para que
  novas seções entrem sem mudar a forma de navegação.
- **FR-004**: A seção **Troubleshoot** MUST manter o conteúdo, os textos e os comportamentos do
  **Troubleshoot** atual: arquivo de log e **Open logs folder** (FR-043c da 001), última falha com o
  diagnóstico (FR-042 da 001), avisos do ambiente e **Check environment again**, que fecha a área e
  verifica o ambiente de novo.
- **FR-005**: A área **Settings** MUST fechar por `Esc` e por **Close**, devolvendo o foco ao botão
  **Settings**, e MUST ser navegável por teclado, incluindo a lista de seções.
- **FR-006**: A área **Settings** MUST estar disponível em todos os estados em que o
  **Troubleshoot** está disponível hoje, inclusive na tela de setup.
- **FR-007**: A legenda da barra superior no diálogo **Help** MUST descrever **Settings** com o ícone
  de engrenagem e indicar que o **Troubleshoot** fica dentro dele.
- **FR-008**: A barra superior e a área **Settings** MUST caber em **800 × 600** e
  **1024 × 768**, nos temas claro e escuro, sem cortar controles.
- **FR-009**: Esta funcionalidade MUST NOT adicionar configurações; o local das instâncias e outras
  configurações ficam para especificações próprias.

### Key Entities

- **Settings Section**: seção da área **Settings**, com nome exibido na lista e conteúdo próprio.
  Nesta funcionalidade, existe somente **Troubleshoot**.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A partir da janela principal, o usuário chega ao conteúdo do **Troubleshoot** com um
  único clique, como antes.
- **SC-002**: Em 100% das verificações, a seção **Troubleshoot** mostra as mesmas informações e
  executa as mesmas ações que o **Troubleshoot** anterior, nos casos com e sem falha, com e sem
  arquivo de log e com e sem avisos.
- **SC-003**: A área **Settings** cabe em 800 × 600 e 1024 × 768 nos temas claro e escuro, e fecha
  devolvendo o foco ao botão **Settings** em 100% das vezes.
- **SC-004**: Nenhum ícone de chave inglesa permanece na interface nem na legenda do **Help**.
- **SC-005**: 100% dos quality gates (`make verify`) continuam aprovados.

## Assumptions

- O ícone de engrenagem segue a regra de ícones da 010: original do projeto ou fornecido pelo
  toolkit gráfico já adotado, sem reproduzir material de terceiros (Princípio VII).
- Os textos da interface continuam em inglês, e o nome da área e do botão é **Settings**.
- O conteúdo da seção **Troubleshoot** é o retrato do momento em que a área é aberta, como o diálogo
  atual; ele não se atualiza enquanto a área está aberta.
- A spec 010 não é editada; ela permanece como registro do que foi entregue, e esta funcionalidade
  declara o que substitui.
- A referência à "área Troubleshoot" no FR-019 da [003](../003-activity-panel/spec.md) continua
  atendida, porque o **Troubleshoot** é preservado como seção da área **Settings**.
- A documentação do produto (`README.md`) é atualizada para citar **Settings** quando a
  funcionalidade for implementada.
