# Feature Specification: Dialog System (Flat Editorial)

**Feature Branch**: `033-dialog-system`

**Created**: 2026-12-05

**Status**: Approved (2026-12-05)

**Input**: Revisão visual de todos os diálogos modais do Lima Desktop, a partir de protótipos
interativos em HTML (`.workspace/dialog-proposals/index.html` e `proposta-b.html`), adotando a
**Proposta B (Flat Editorial)** com barra lateral para telas com seções ou listagem lateral, e
definindo os valores iniciais de **New instance** para 1 vCPU, 2 GiB de memória e 10 GiB de disco.

## Clarifications

### Session 2026-12-05

- Q: Qual direção visual adotar entre as três propostas apresentadas (Card Modular, Flat Editorial,
  Unified Sheet)? → A: **Proposta B — Flat Editorial**: superfície única sem caixas aninhadas,
  cabeçalho limpo com botão `×`, faixa de comando/caminho suave sem borda dura, linhas de
  configuração com ação alinhada à direita e rodapé levemente tingido com botões à direita.
- Q: Como organizar diálogos com mais opções (Settings, Edit, New instance, Disks, Networks)? → A:
  Barra lateral à esquerda com fundo levemente tingido indo de cima a baixo (*full-bleed*), no
  mesmo padrão de **Settings**, mantendo o título do diálogo na barra lateral e o título da seção
  no cabeçalho do painel direito.
- Q: Qual o escopo final da `033` após a validação completa? → A: O responsável solicitou aplicar o
  novo padrão a todos os diálogos do aplicativo na mesma entrega: **Confirmações**, **Settings**,
  **Help**, **CLI commands**, **Operation details**, **Edit**, **New instance**, **Clone**,
  **Snapshots**, **Disks**, **Networks**, **Resources** e **Instance monitoring**, além dos novos
  valores padrão de criação (1 vCPU, 2 GiB de memória, 10 GiB de disco).

## Background

Os diálogos atuais usam o `dialog` padrão do Fyne, que impõe título pequeno sem divisória nem botão
de fechar, botões centralizados no rodapé com ícones inconsistentes e margens fixas que não
acompanham a identidade da janela principal. No **Settings**, o caminho do arquivo de log é cortado
por uma barra de rolagem horizontal e os botões ficam empilhados num espaço vazio. Os princípios II
e VII da constituição exigem um padrão único para componentes equivalentes, clareza visual e
consistência entre telas.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read and Act on Confirmations Clearly (Priority: P1)

Ao acionar **Stop**, **Restart**, **Unprotect**, **Delete** ou fechar a janela com operações em
andamento (**Quit**), o usuário vê um diálogo limpo com selo semântico de alerta ou perigo, texto
de explicação bem separado do comando equivalente em faixa suave com botão **Copy**, botão `×` no
topo e ações alinhadas à direita no rodapé tingido, sem ícones redundantes nos botões de texto.

**Why this priority**: São os diálogos mais frequentes e de maior risco operacional (interromper ou
apagar uma VM).

**Independent Test**: Abrir confirmações de **Stop** (ligada e iniciando), **Restart**,
**Unprotect**, **Delete** e **Quit** nos temas claro e escuro, em `800 × 600` e `1024 × 768`,
conferindo hierarquia, cores semânticas, tecla `Esc`, `Enter` e retorno de foco.

**Acceptance Scenarios**:

1. **Given** uma instância em execução ou iniciando, **When** o usuário aciona **Stop**, **Then** o
   diálogo exibe selo de alerta, título `Stop instance <nome>?`, descrição do efeito, faixa suave
   com o comando equivalente e botão **Copy**, botão `×` no topo e rodapé tingido com **Cancel** e
   **Stop** (em cor de alerta) alinhados à direita.
2. **Given** uma instância parada e desprotegida, **When** o usuário aciona **Delete**, **Then** o
   diálogo exibe selo de perigo, instrução e campo para digitar o nome, faixa suave com o comando
   equivalente, e rodapé com **Cancel** e **Delete** (em cor de perigo, desabilitado até o nome
   coincidir) alinhados à direita.
3. **Given** uma operação em andamento, **When** o usuário tenta fechar a janela, **Then** o
   diálogo **Quit Lima Desktop?** segue o mesmo formato de confirmação com rodapé alinhado à
   direita.
4. **Given** qualquer confirmação aberta, **When** o usuário pressiona `Esc` ou clica em `×` ou
   **Cancel**, **Then** o diálogo fecha sem executar a ação e devolve o foco ao controle que o
   abriu.

---

### User Story 2 - Navigate Settings Without Overflow or Clutter (Priority: P2)

Ao abrir **Settings**, o usuário vê uma barra lateral esquerda de altura total com fundo tingido
(título **Settings** + **Troubleshoot** e **Monitoring**), o painel direito com título e subtítulo
da seção, o caminho completo do arquivo de log quebrado em linhas dentro de uma faixa suave (sem
barra de rolagem horizontal), linhas de configuração com ação alinhada à direita e rodapé tingido
com **Close** à direita.

**Why this priority**: **Settings** é a referência visual dos diálogos com submenus laterais que a
`034` e a `035` vão reutilizar.

**Independent Test**: Abrir **Settings** com e sem falhas recentes, navegar entre **Troubleshoot**
e **Monitoring** pelo mouse e pelo teclado (`Tab`, setas, `Esc`), testar **Open logs folder**,
**Copy**, **Check environment again** e o intervalo de coleta em `800 × 600` e `1024 × 768`.

**Acceptance Scenarios**:

1. **Given** o diálogo **Settings** aberto, **When** o usuário olha a tela, **Then** vê a barra
   lateral esquerda tingida de cima a baixo com **Settings**, **Troubleshoot** (selecionado) e
   **Monitoring**, e no painel direito o título **Troubleshoot**, o botão `×` no topo e o botão
   **Close** à direita no rodapé tingido.
2. **Given** um caminho longo de arquivo de log, **When** a seção **Troubleshoot** é exibida,
   **Then** o caminho é exibido inteiro com quebra de linha em uma faixa suave, com **Copy** ao
   lado e **Open logs folder** alinhado à direita da linha do título, sem barra de rolagem
   horizontal.
3. **Given** a seção **Monitoring**, **When** o usuário a seleciona, **Then** vê cada opção em
   linha limpa com descrição, separadores sutis e o controle de intervalo alinhado.
4. **Given** foco na lista de seções, **When** o usuário usa setas ou `Esc`, **Then** alterna entre
   seções ou fecha o diálogo devolvendo o foco ao botão **Settings**.

---

### User Story 3 - Read Help, CLI Commands and Operation Details Consistently (Priority: P3)

Ao abrir **Help**, **CLI commands** ou os detalhes de uma operação da **Activity**, o usuário vê a
mesma moldura modal da Proposta B (cabeçalho com título e `×`, conteúdo com rolagem vertical limpa
e comandos em faixa suave, rodapé tingido com **Close** à direita).

**Why this priority**: Completa a consistência dos diálogos simples de leitura usando o mesmo
componente, eliminando o `dialog` padrão do Fyne nessas telas.

**Independent Test**: Abrir **Help**, **CLI commands** de uma instância e **Show details** de uma
operação da **Activity**, verificando cabeçalho, conteúdo, `Copy`, `Esc` e retorno de foco.

**Acceptance Scenarios**:

1. **Given** o usuário abre **Help**, **Then** vê cabeçalho com título **Help** e `×`, seções
   separadas por divisórias sutis com rolagem vertical e rodapé tingido com **Close** à direita.
2. **Given** o usuário abre **CLI commands** de uma instância, **Then** cada comando aparece na
   faixa suave padrão com **Copy**, no mesmo modal com cabeçalho e rodapé.
3. **Given** o usuário abre os detalhes de uma operação na **Activity**, **Then** vê status, estado
   observado e diagnóstico monoespaçado no mesmo modal, com **Close** à direita.

### Edge Cases

- Janela no tamanho mínimo (`800 × 600`): nenhum diálogo ultrapassa os limites da janela nem corta
  botões do rodapé ou o botão `×`.
- Temas claro e escuro: superfícies tingidas (barra lateral, rodapé, faixa de comando, selos de
  alerta/perigo) mantêm contraste mínimo WCAG AA (4,5:1 para texto normal, 3:1 para elementos de
  interface) definido na `002-visual-identity`.
- Troca de tema com o diálogo aberto: as cores de superfície, divisórias e selos acompanham o tema
  imediatamente.
- Nomes de instâncias ou caminhos de log muito longos: quebram linha sem alargar o diálogo nem
  introduzir barra de rolagem horizontal.
- Múltiplas confirmações ou tentativa de abrir **Settings** com outro diálogo aberto: mantém a
  proteção contra empilhamento acidental e restaura o foco ao controle de origem ao fechar.
- `Settings` aberto a partir da tela de **Setup** (sem Lima instalado): continua disponível e
  funcional.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-010**: **New instance** MUST iniciar com 1 vCPU, 2 GiB de memória e 10 GiB de disco.
  O limite de memória em computadores com poucos recursos continua valendo. Os campos permanecem
  editáveis e o comando equivalente MUST refletir os valores mostrados.
- **FR-011**: O painel **Activity** MUST exibir selos suaves tingidos (20 × 20 px, **Proposta 2**)
  com pictogramas originais para cada estado (**em execução**, **concluído**, **aviso** e
  **falha**), inclusive nas linhas de operações em andamento, mantendo contraste WCAG AA nos temas
  claro e escuro e sem legenda adicional.
- **FR-012**: O estado vazio de seleção de **Instances**, **Disks** e **Networks** MUST usar o
  mesmo padrão centralizado com selo de ícone neutro (`instanceIcon`, `disksIcon`, `networksIcon`)
  e texto discreto.
- **FR-001**: A aplicação MUST fornecer um componente modal reutilizável no padrão **Flat Editorial
  (Proposta B)**, com superfície de diálogo com borda fina, cabeçalho com título e botão `×` à
  direita, corpo com espaçamento consistente e rodapé levemente tingido com botões alinhados à
  direita.
- **FR-002**: O componente modal MUST oferecer uma variante com barra lateral esquerda tingida de
  cima a baixo (*full-bleed*), contendo o título do diálogo e a lista de seções, separada do painel
  direito por uma divisória vertical, reutilizável em **Settings** e nas especificações `034` e
  `035`.
- **FR-003**: A aplicação MUST fornecer blocos reutilizáveis para o conteúdo dos diálogos: faixa de
  código/caminho suave com texto monoespaçado selecionável, quebra de linha e botão **Copy**;
  linhas de configuração com título/descrição à esquerda e ação/controle à direita; e selo
  semântico (alerta ou perigo) para o cabeçalho de confirmações.
- **FR-004**: Botões no rodapé dos diálogos migrados MUST alinhar-se à direita, com a ação
  secundária (**Cancel**) em estilo discreto à esquerda da ação principal, sem ícones redundantes
  nos botões de texto; a ação principal MUST usar cor semântica (primária para confirmar/salvar,
  alerta para **Stop**/**Restart**, perigo para **Delete**).
- **FR-005**: As confirmações **Stop**, **Restart**, **Unprotect**, **Delete instance** e **Quit**
  MUST usar o novo componente modal, preservando todos os avisos, validações (digitar o nome em
  **Delete**), comandos equivalentes copiáveis, atalhos `Esc`/`Enter` e retorno de foco.
- **FR-006**: **Settings** MUST usar a variante com barra lateral *full-bleed* (**Troubleshoot** e
  **Monitoring**), exibindo o caminho do arquivo de log inteiro com quebra de linha na faixa suave
  (sem barra de rolagem horizontal), linhas de configuração limpas com **Open logs folder** e
  **Check environment again** alinhados à direita, e preservando todas as funcionalidades e
  validações de **Troubleshoot** e **Monitoring**.
- **FR-007**: **Help**, **CLI commands** (de instâncias) e **Operation details** MUST usar o novo
  componente modal de painel único com rolagem vertical, mantendo todo o conteúdo, links, botões
  **Copy** e retorno de foco existentes.
- **FR-008**: Clicar no botão `×` do cabeçalho MUST ter o mesmo efeito que cancelar/fechar o
  diálogo (`Esc` ou **Cancel**/**Close**), executando o encerramento limpo e devolvendo o foco ao
  controle de origem.
- **FR-009**: **Edit**, **New instance**, **Clone**, **Snapshots**, **Disks**, **Networks**,
  **Resources** e **Instance monitoring** (bem como suas confirmações e janelas de comandos CLI)
  MUST usar o novo componente modal no padrão Flat Editorial; **Edit** (`General`, `Storage`,
  `Networks`, `CLI command`), **New instance** (`General`, `Options`, `CLI command`), **Disks** e
  **Networks** MUST usar a variante com barra lateral *full-bleed*.

### Non-Functional Requirements

- **NFR-001 (Contrast)**: Novas cores de superfície tingida e selos nos temas claro e escuro MUST
  atender WCAG 2.1 AA (contraste >= 4,5:1 para texto) e derivar da paleta da `002-visual-identity`.
- **NFR-002 (Layout)**: Todos os diálogos migrados MUST caber em `800 × 600` e `1024 × 768`, nos
  temas claro e escuro, sem corte de botões nem barra de rolagem horizontal no caminho de log.
- **NFR-003 (Keyboard & Focus)**: `Tab`, `Shift+Tab`, `Esc`, `Enter` (quando aplicável) e retorno
  de foco ao controle de origem MUST permanecer intactos em todos os diálogos migrados.
- **NFR-004 (Modularity)**: O componente modal e seus blocos auxiliares MUST ficar isolados em
  `internal/ui`, sem novas dependências externas.

### Key Entities

- **Modal dialog**: componente de diálogo padrão com variantes de painel único e barra lateral,
  cabeçalho (título, subtítulo opcional, selo semântico opcional, botão `×`), corpo e rodapé
  tingido.
- **Code strip**: faixa suave para comandos `limactl` e caminhos de arquivo, com texto monoespaçado
  quebrável, selecionável e ação **Copy**.
- **Setting row**: linha de configuração com título e descrição à esquerda e controle ou botão de
  ação à direita.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% dos diálogos próprios da aplicação usam o componente modal único em `modal.go`,
  sem chamadas a `dialog.NewCustom*`.
- **SC-002**: 100% dos testes de contraste (WCAG AA) para as novas cores de tema passam nos modos
  claro e escuro.
- **SC-003**: Em `800 × 600` e `1024 × 768`, nos temas claro e escuro, todos os diálogos migrados
  cabem na janela com botões alinhados à direita, sem barra de rolagem horizontal no caminho do log.
- **SC-004**: `make verify` aprovado no encerramento da entrega (a ser executado ao final de todas
  as mudanças, conforme orientado pelo responsável), com SonarQube `PASSED` e cobertura >= 80% no
  código novo.

## Assumptions

- Os rótulos textuais existentes dos botões de ação (**Open logs folder**, **Check environment
  again**, **Copy**, **Cancel**, **Close**, **Stop**, **Restart**, **Unprotect**, **Delete**,
  **Quit**, **Apply**) permanecem reconhecíveis e claros.
- A verificação completa (`make verify`) será executada somente no encerramento final das mudanças,
  conforme pedido do responsável; durante a implementação, rodam os testes focados de `internal/ui`.

## Out of Scope

- Seletor nativo de arquivos do sistema operacional (`dialog.NewFileOpen`) ao escolher imagem ISO em
  **New instance**.
- Alterações na janela principal (já concluídas na `032`).
- Mudanças de comportamento funcional nas operações do Lima ou nas preferências de monitoramento.
