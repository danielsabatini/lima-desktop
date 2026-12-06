# Feature Specification: Visual Identity

**Feature Branch**: `002-visual-identity`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: User description: "Identidade visual do Lima Desktop: cores próprias nos temas claro e
escuro, com contraste verificado, em uma direção verde-lima sóbria; legibilidade (botões
desabilitados visíveis, hierarquia e espaçamento da lista e dos detalhes); ícone e logotipo
originais."

## Background

A funcionalidade [001-instance-manager](../001-instance-manager/spec.md) usa o tema padrão do
toolkit gráfico. A medição de contraste desse tema, em 2026-11-30, mostrou:

| Element | Light | Dark | Reference |
|---|---|---|---|
| Texto principal sobre o fundo | 7,3:1 | 16,2:1 | 4,5:1 |
| Rótulo de botão desabilitado | 1,2:1 | 1,3:1 | Quase invisível |
| Indicador de sucesso sobre o fundo | 1,5:1 | 12,1:1 | 3:1 |
| Indicador de aviso sobre o fundo | 2,2:1 | 8,3:1 | 3:1 |
| Indicador de foco sobre um botão | 1,3:1 | 1,2:1 | 3:1 |

As referências são os critérios de contraste das
[WCAG 2.1](https://www.w3.org/TR/WCAG21/), nível AA.

## Clarifications

### Session 2026-11-30

- Q: Como o ícone deve aparecer na barra de tarefas em sessões Wayland? → A: Um comando opcional,
  executado pelo usuário, instala o ícone e um atalho de aplicativo oculto no menu, somente para o
  usuário corrente e sem privilégios de administrador.
- Q: Qual paleta e qual ícone foram aprovados, pelas imagens apresentadas (FR-011, FR-012)? → A: A
  paleta A (neutros esverdeados) e o ícone b (letra "L" com um ponto de estado), registrados em
  [contracts/visual.md](contracts/visual.md) e [contracts/icon.svg](contracts/icon.svg).
- Q: Na validação da janela, botões disponíveis e indisponíveis ficaram parecidos. Como resolver? →
  A: Os disponíveis têm fundo; os indisponíveis são apenas texto.
- Q: O usuário pode escolher o tema? → A: Sim, entre System, Light e Dark. O padrão segue o sistema,
  e a escolha é lembrada ao reabrir.
- Q: Como deve ser o painel de detalhes? → A: Recursos alocados em blocos de destaque e demais dados
  em um quadro, sem necessidade de rolagem vertical.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Readable Interface (Priority: P1)

O usuário identifica, sem esforço, quais ações existem, quais estão indisponíveis, onde está o foco
do teclado e qual é o estado de cada instância, nos temas claro e escuro.

**Why this priority**: Corrige problemas que hoje atrapalham o uso: ações indisponíveis quase somem,
o foco do teclado é pouco visível e os indicadores de estado têm baixo contraste no tema claro.

**Independent Test**: Pode ser testada medindo o contraste dos elementos nos dois temas e usando a
janela com uma instância desligada, uma em execução e uma operação em andamento.

**Acceptance Scenarios**:

1. **Given** uma ação indisponível, **When** o usuário olha para ela, **Then** o rótulo é legível e
   a ação é claramente diferente de uma ação disponível.
2. **Given** a navegação por teclado, **When** o foco muda, **Then** o controle com foco é
   identificável nos dois temas.
3. **Given** instâncias em estados diferentes, **When** o usuário olha a lista, **Then** distingue
   os estados pela forma, pelo texto e pela cor.
4. **Given** a lista de instâncias, **When** o usuário a percorre, **Then** reconhece primeiro o
   nome e o estado de cada instância, e depois as demais informações.
5. **Given** a janela no tamanho mínimo, **When** qualquer tela ou diálogo é exibido, **Then**
   nenhum texto ou controle fica cortado ou sobreposto.

---

### User Story 2 - Own Color Palette (Priority: P2)

O usuário reconhece o Lima Desktop por uma aparência própria, sóbria, com o verde-lima nos destaques
sobre fundos neutros, que acompanha o tema claro ou escuro do sistema.

**Why this priority**: Dá identidade ao produto, como exige a constituição, sobre a base legível da
história anterior.

**Independent Test**: Pode ser testada abrindo a aplicação nos temas claro e escuro e comparando as
cores com a paleta aprovada.

**Acceptance Scenarios**:

1. **Given** o sistema em tema claro ou escuro, **When** a aplicação é aberta, **Then** usa a
   variante correspondente da paleta própria.
2. **Given** o destaque verde-lima, **When** aparece junto de um indicador de sucesso, aviso ou
   perigo, **Then** o usuário não confunde o destaque com um estado.
3. **Given** uma ação destrutiva, **When** é apresentada, **Then** mantém a cor de perigo, distinta
   do destaque da marca.

---

### User Story 3 - Application Icon (Priority: P3)

O usuário encontra o Lima Desktop por um ícone próprio.

**Why this priority**: Completa a identidade, mas não afeta o uso das funções.

**Independent Test**: Pode ser testada verificando onde o ícone aparece e a sua legibilidade nos
tamanhos previstos.

**Acceptance Scenarios**:

1. **Given** a aplicação aberta, **When** a lista está vazia ou o ambiente está sendo verificado,
   **Then** o ícone identifica o produto.
2. **Given** o ícone exibido em tamanho pequeno, **When** o usuário o vê, **Then** reconhece a mesma
   forma do tamanho grande.
3. **Given** a integração com o sistema instalada pelo usuário, **When** a aplicação é aberta,
   **Then** a janela e a barra de tarefas exibem o ícone, e nenhum item novo aparece no menu de
   aplicativos.
4. **Given** a integração instalada, **When** o usuário a remove, **Then** todos os arquivos
   instalados são apagados e a aplicação continua funcionando.

---

### User Story 4 - Details at a Glance (Priority: P2)

O usuário vê, sem rolar, quem é a instância selecionada, o que pode fazer com ela, o andamento da
operação, os recursos alocados e os demais dados.

**Why this priority**: O painel atual é uma lista longa, que esconde as ações abaixo da área
visível.

**Independent Test**: Selecionar instâncias em cada estado na janela de 800 × 500 e verificar que
tudo aparece sem rolagem.

**Acceptance Scenarios**:

1. **Given** a janela no tamanho mínimo, **When** o usuário seleciona uma instância sem problemas
   reportados, **Then** identificação, ações, recursos e demais dados aparecem sem rolagem vertical.
2. **Given** uma operação em andamento ou recém-concluída, **When** o usuário vê o painel, **Then** o
   andamento ou o resultado aparece sem rolagem.
3. **Given** uma instância selecionada, **When** o usuário aciona "CLI commands", **Then** vê e
   copia o comando de cada ação, sem que o painel mude de tamanho.

---

### User Story 5 - Theme Choice (Priority: P3)

O usuário escolhe entre seguir o tema do sistema, usar o claro ou usar o escuro.

**Why this priority**: Conveniência; o padrão já acompanha o sistema.

**Independent Test**: Trocar a opção, observar as cores, fechar e reabrir.

**Acceptance Scenarios**:

1. **Given** a primeira abertura, **When** o usuário vê a janela, **Then** o tema segue o sistema.
2. **Given** a janela aberta, **When** o usuário escolhe claro ou escuro, **Then** as cores mudam
   imediatamente.
3. **Given** uma escolha feita, **When** a aplicação é reaberta, **Then** a escolha é mantida.

---

### Edge Cases

- **Troca de tema com a aplicação aberta**: segue o comportamento já definido na funcionalidade
  anterior; nenhuma combinação de cores fica ilegível durante o uso.
- **Escala de exibição alta**: textos, indicadores e ícone permanecem proporcionais.
- **Percepção de cores reduzida**: nenhum estado ou ação depende apenas da cor.
- **Nome de instância muito longo**: continua truncado na lista, sem deslocar o estado e as ações.
- **Várias operações simultâneas**: progresso e indisponibilidade permanecem legíveis em todas as
  linhas.

## Requirements *(mandatory)*

### Functional Requirements

#### Readability (User Story 1)

- **FR-001**: Textos MUST ter contraste de pelo menos 4,5:1 com o fundo, nos dois temas.
- **FR-002**: Rótulos de controles desabilitados MUST ter contraste de pelo menos 3:1 com o fundo do
  controle e MUST ser visualmente distintos dos controles habilitados.
- **FR-003**: Indicadores de estado, ícones que transmitem informação e o indicador de foco MUST ter
  contraste de pelo menos 3:1 com o que os cerca.
- **FR-004**: A linha de cada instância MUST destacar o nome e o estado acima das demais
  informações, mantendo as informações exibidas hoje.
- **FR-005**: A lista MUST exibir ao menos 5 instâncias na janela de 1024 × 640.
- **FR-006**: Telas e diálogos MUST NOT cortar nem sobrepor conteúdo na janela de 800 × 500.
- **FR-007**: A cor MUST NOT ser o único meio de comunicar estado, disponibilidade ou perigo.

#### Color Palette (User Story 2)

- **FR-008**: A aplicação MUST usar uma paleta própria nas variantes clara e escura, escolhida
  conforme FR-022.
- **FR-009**: O verde-lima MUST ser usado apenas em destaques, sobre fundos neutros.
- **FR-010**: As cores de sucesso, aviso e perigo MUST ser distintas entre si e do destaque da
  marca.
- **FR-011**: A paleta MUST ser aprovada pelo responsável, por imagens das duas variantes, antes de
  ser aplicada.

#### Icon (User Story 3)

- **FR-012**: A aplicação MUST ter um ícone original, aprovado pelo responsável antes de ser
  aplicado.
- **FR-013**: O ícone MUST ser reconhecível de 16 × 16 a 512 × 512 pixels, sobre fundo claro e
  escuro.
- **FR-014**: O ícone MUST ser exibido dentro da aplicação, nos estados vazio e de carregamento.
- **FR-015**: O projeto MUST oferecer um comando opcional que instala o ícone e um atalho de
  aplicativo oculto no menu, para que a janela e a barra de tarefas exibam o ícone.
- **FR-015a**: A instalação MUST afetar somente o usuário corrente, MUST NOT exigir privilégios de
  administrador, MUST ser executada apenas por ação explícita do usuário e MUST informar os
  arquivos que grava.
- **FR-015b**: O projeto MUST oferecer a remoção dos arquivos instalados, sem apagar nenhum outro.

#### Details Panel (User Story 4)

- **FR-018**: O painel de detalhes MUST apresentar, nesta ordem: identificação (nome e estado),
  ações com o motivo das indisponíveis, andamento ou resultado da operação, recursos alocados em
  destaque e demais dados.
- **FR-019**: Em janelas a partir de 800 × 500, o painel MUST exibir tudo sem rolagem vertical para
  instâncias sem problemas reportados, inclusive durante uma operação. Quando houver conteúdo
  adicional, como problemas reportados, MAY haver rolagem; nada MUST ficar inacessível.
- **FR-020**: Os comandos equivalentes das quatro ações MUST ser acessíveis por um único controle,
  "CLI commands", sem alterar o tamanho do painel. Substitui o controle por ação definido na
  funcionalidade anterior.
- **FR-021**: Ações disponíveis MUST ter fundo de botão, e ações indisponíveis MUST NOT ter.

#### Theme Choice (User Story 5)

- **FR-022**: O usuário MUST poder escolher entre "System", "Light" e "Dark"; o padrão MUST ser
  "System".
- **FR-023**: A escolha MUST ser aplicada imediatamente e mantida ao reabrir. Ela MUST ser o único
  dado persistido por esta funcionalidade, e um valor desconhecido MUST ser tratado como "System".

#### Preservation (all User Stories)

- **FR-016**: Comportamentos, textos, atalhos e confirmações da funcionalidade anterior MUST ser
  preservados.
- **FR-017**: Cores, ícone e demais elementos visuais MUST ser próprios ou ter licença compatível,
  com a origem registrada, e MUST NOT reproduzir a identidade de outro produto, inclusive a do
  projeto Lima.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das combinações de texto, controle, indicador e foco medidas nos dois temas
  atingem os contrastes de FR-001 a FR-003.
- **SC-002**: O responsável identifica, em cada tema, todas as ações indisponíveis e o controle com
  foco sem aproximar a visão nem usar o ponteiro.
- **SC-003**: Ao menos 5 instâncias ficam visíveis na janela de 1024 × 640.
- **SC-004**: Nenhum corte ou sobreposição em todas as telas e diálogos na janela de 800 × 500.
- **SC-005**: 100% dos cenários de aceitação da funcionalidade anterior continuam aprovados.
- **SC-006**: O responsável aprova a paleta e o ícone pelas imagens apresentadas.
- **SC-007**: Em 100% dos estados testados, o painel de detalhes na janela de 800 × 500 não exige
  rolagem vertical para instâncias sem problemas reportados.
- **SC-008**: Em 100% das reaberturas testadas, o tema escolhido é mantido.

## Assumptions

- O nome do produto continua "Lima Desktop".
- As fontes continuam as atuais; adotar fontes novas não faz parte desta funcionalidade.
- Fora o painel de detalhes e a escolha de tema, não há mudança de funções, fluxos ou telas.
- Leitor de tela e modo de alto contraste continuam fora do escopo.
- Instalar a aplicação, criar pacotes ou itens visíveis no menu do sistema fica fora do escopo; a
  exceção é a integração opcional do ícone (FR-015).
- Linux AMD64 continua sendo a única plataforma validada.
