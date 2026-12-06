# Feature Specification: Top Bar Refinement and Help Dialog

**Feature Branch**: `010-top-bar-and-help`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: Reorganizar a barra superior com identidade do aplicativo, seletor de tema em 3 ícones, ícones distintos e separados para Refresh, Troubleshoot (chave inglesa) e Help (`?`), movendo o resumo técnico do ambiente (`Lima vX.Y.Z | <os>/<arch> | <LIMA_HOME>`) para o canto direito da barra da Activity e deixando os valores do quadro de detalhes em negrito (12 pt).

## Clarifications

### Session 2026-11-30

- Q: Onde exibir `Lima vX.Y.Z | <os>/<arch> | ~/.lima`? → A: No canto direito do cabeçalho da
  barra da **Activity** (tanto recolhida quanto expandida), usando ` | ` como separador.
- Q: Incluir botão **Help (`?`)**? → A: Sim, com legenda dos ícones, atalhos de teclado, nota
  sobre encerramento seguro e link oficial do Lima.
- Q: Destacar os valores dos detalhes? → A: Sim, em negrito (`12 pt`), acompanhando a hierarquia
  dos cartões de recursos acima.

## Background

Com as melhorias visuais das funcionalidades 008 e 009 (botões somente ícone com cores semânticas
e ícones de estado em formato de VM), a barra superior ficou visualmente destoante: exibe texto
corrido do ambiente à esquerda, um seletor dropdown de tema e o ícone `?` no botão
**Troubleshoot** (que parece ajuda em vez de diagnóstico). Além disso, o usuário ainda não possui
um diálogo **Help** dentro da aplicação para consultar a legenda dos ícones, atalhos de teclado e
documentação oficial.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Redesigned Top Bar with Icon Controls (Priority: P1)

O usuário vê no topo da janela uma barra limpa com o ícone e o nome **Lima Desktop** à esquerda e
dois grupos de botões compactos somente ícone à direita, separados por divisória vertical: tema
(**System**, **Light**, **Dark**) e utilitários (**Refresh**, **Troubleshoot**, **Help**).

**Why this priority**: Padroniza a linguagem visual da janela inteira e elimina a confusão do
ícone `?` usado em **Troubleshoot**.

**Independent Test**: Abrir a aplicação em 1024 × 768 e 800 × 600 nos três modos de tema,
alternar entre **System**, **Light** e **Dark** pelos ícones e verificar persistência nas
preferências e destaque visual do tema ativo.

**Acceptance Scenarios**:

1. **Given** a janela aberta, **When** o usuário observa a barra superior, **Then** vê o ícone e
   o título **Lima Desktop** à esquerda, e à direita os 3 ícones de tema (`System`, `Light`,
   `Dark`), uma divisória vertical e os 3 ícones utilitários (`Refresh`, `Troubleshoot` com chave
   inglesa, `Help` com `?`).
2. **Given** qualquer tema ativo, **When** o usuário clica em outro ícone de tema, **Then** o
   tema muda imediatamente, a preferência é salva (como na 002) e apenas o botão do tema ativo
   fica destacado com preenchimento.
3. **Given** o botão **Troubleshoot** (chave inglesa) ou **Refresh**, **When** o usuário o aciona,
   **Then** mantém exatamente o comportamento existente de diagnóstico e atualização.

---

### User Story 2 - Subtle Environment Summary in the Activity Footer (Priority: P2)

O usuário consulta a versão do Lima, a plataforma do host e o diretório `LIMA_HOME` (com `~` para
a pasta pessoal) de forma discreta no canto direito da barra da **Activity**, tanto recolhida
quanto expandida, sem ocupar altura extra na janela.

**Why this priority**: Tira o ruído técnico do topo da janela mantendo a informação sempre
acessível e preservando o espaço vertical em 800 × 600.

**Independent Test**: Verificar o resumo do ambiente no canto direito da barra da **Activity**
nos estados recolhido e expandido em 800 × 600 e 1024 × 768, e confirmar que avisos de ambiente
continuam aparecendo quando houver algum problema.

**Acceptance Scenarios**:

1. **Given** o ambiente descoberto com Lima disponível, **When** a barra da **Activity** está
   recolhida ou expandida, **Then** o canto direito da barra mostra discretamente
   `Lima <versão> | <os>/<arch> | <LIMA_HOME>` (encurtando a pasta pessoal com `~`).
2. **Given** o Lima indisponível (tela de setup), **When** o ambiente falha, **Then** o rodapé
   informa `Lima is not available | <os>/<arch>` e a tela de setup continua exibindo as orientações
   completas.
3. **Given** um aviso de ambiente (ex.: QEMU antigo, log indisponível ou Lima 2.0.0), **When** o
   ambiente é carregado, **Then** o aviso continua visível na faixa de alertas abaixo da barra
   superior.

---

### User Story 3 - Help Dialog with Icons Legend, Shortcuts and Links (Priority: P3)

O usuário clica no ícone **Help (`?`)** para abrir um diálogo conciso com a legenda dos ícones de
ação e estado (essencial agora que a barra superior e as ações usam somente ícones), os atalhos de
teclado e o link para a documentação oficial do Lima.

**Why this priority**: Compensa a ausência de tooltips (decisão mantida do projeto) oferecendo
referência clara sob demanda.

**Independent Test**: Abrir **Help (`?`)**, conferir as seções, acionar `Esc` ou **Close** e
confirmar o retorno do foco ao botão **Help**.

**Acceptance Scenarios**:

1. **Given** a janela aberta, **When** o usuário aciona **Help (`?`)**, **Then** abre o diálogo
   `Help` contendo: legenda dos ícones das ações e estados de VM, atalhos de teclado (incluindo
   `Ctrl+R` e `Ctrl+]` no console serial), lembrete de que fechar o app não interrompe VMs nem
   sessões abertas e link clicável para a documentação oficial do Lima (`https://lima-vm.io/docs/`).
2. **Given** o diálogo `Help` aberto, **When** o usuário pressiona `Esc` ou clica em **Close**,
   **Then** o diálogo fecha e o foco volta para o botão **Help**.
3. **Given** o diálogo `Help` aberto em **800 × 600** e **1024 × 768**, **Then** o diálogo cabe
   na janela sem cortar controles.

---

### Edge Cases

- **Preferência de tema desconhecida**: mantém o comportamento da 002 (segue `System` por padrão
  sem erro).
- **Caminho `LIMA_HOME` longo**: o texto do rodapé trunca com reticências se necessário para
  nunca invadir o resumo da **Activity** em 800 × 600.
- **Estado `busy` durante descoberta/refresh**: o botão **Refresh** (ícone) continua sendo
  desabilitado enquanto a atualização está em andamento, exatamente como antes.
- **Abertura múltipla de **Help****: o diálogo segue o mesmo padrão modal de `Troubleshoot` e
  `CLI commands`.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A barra superior MUST exibir à esquerda o ícone do aplicativo e o título
  **Lima Desktop** em negrito, e à direita dois grupos de botões compactos somente ícone
  separados por uma divisória vertical: tema (**System**, **Light**, **Dark**) e utilitários
  (**Refresh**, **Troubleshoot**, **Help**).
- **FR-002**: O seletor de tema MUST substituir o dropdown por 3 botões de ícone originais em SVG
  (meio-círculo para `System`, sol para `Light`, lua para `Dark`), destacando apenas o tema ativo
  e preservando a preferência `theme` da spec 002.
- **FR-003**: **Troubleshoot** MUST usar um ícone original de chave inglesa (em vez de `HelpIcon`),
  reservando o ícone `?` exclusivamente para **Help**.
- **FR-004**: O resumo técnico do ambiente (`Lima <versão> | <os>/<arch> | <LIMA_HOME>`, com `~`
  no lugar da pasta pessoal) MUST ser exibido de forma discreta no canto direito do cabeçalho da
  barra da **Activity** (tanto recolhida quanto expandida), mantendo a faixa de avisos de ambiente
  na barra superior quando houver alertas.
- **FR-005**: O botão **Help (`?`)** MUST abrir um diálogo modal `Help` com legenda dos ícones de
  ação e estado, atalhos de teclado, nota sobre encerramento seguro e link oficial da documentação
  do Lima (`https://lima-vm.io/docs/`), fechando com `Esc` ou **Close** e devolvendo o foco.
- **FR-006**: Os valores dos campos do quadro de detalhes (`Guest OS`, `Architecture`,
  `Virtualization driver`, `Guest user`, `SSH`, `Deletion protection` e `Directory`) MUST ser
  exibidos em negrito (12 pt), acompanhando a hierarquia dos cartões de recursos acima.
- **FR-007**: A barra superior, o rodapé com resumo do ambiente e o diálogo **Help** MUST caber
  nas duas dimensões suportadas (**800 × 600** e **1024 × 768**) nos temas claro e escuro,
  preservando todos os testes das funcionalidades anteriores.

### Key Entities *(include if feature involves data)*

Nenhuma entidade de domínio nova; reutiliza `environment.Environment` e `themeChoice`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% das trocas de tema pelos 3 ícones, o tema aplicado e a preferência salva
  correspondem à escolha, com destaque exclusivo no botão ativo.
- **SC-002**: O resumo do ambiente permanece visível e legível no rodapé tanto com a **Activity**
  recolhida quanto expandida em 800 × 600 e 1024 × 768, sem aumentar a altura mínima da janela nem
  quebrar o encaixe dos detalhes.
- **SC-003**: O diálogo **Help** exibe todas as seções previstas, cabe em 800 × 600 e 1024 × 768
  e fecha devolvendo o foco.
- **SC-004**: 100% dos quality gates (`make verify`) continuam aprovados.

## Assumptions

- Nenhuma dependência externa nova; ícones do tema e de **Troubleshoot** são desenhos SVG
  originais do projeto (conforme Princípio VII).
- Textos da interface continuam em inglês; documentação e artefatos do Spec Kit em pt-BR com
  títulos em inglês.
- A ausência de tooltips permanece mantida; o diálogo **Help** serve como referência visual dos
  ícones.
