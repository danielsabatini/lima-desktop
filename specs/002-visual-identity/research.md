# Research: Visual Identity

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

## R1. Applying the identity

- **Decision**: Um tema próprio em `internal/ui`, que implementa `fyne.Theme`, define as cores de
  [contracts/visual.md](contracts/visual.md) e delega fontes, ícones, tamanhos e demais cores ao tema
  padrão. É aplicado com `Settings().SetTheme` na criação da janela.
- **Variant**: o Fyne informa a variante clara ou escura ao pedir cada cor; o tema apenas a respeita,
  o que preserva o comportamento da funcionalidade anterior (FR-008).
- **Rationale**: Mecanismo documentado do toolkit
  (<https://docs.fyne.io/extend/custom-theme/>), sem dependências novas (princípio II).
- **Alternatives considered**: variáveis de ambiente ou arquivo de tema do usuário (não dá identidade
  ao produto).

## R2. Contrast verification

- **Decision**: Um teste calcula o contraste das WCAG 2.1 para todos os pares de
  [contracts/visual.md](contracts/visual.md), compondo as cores translúcidas como o toolkit faz, e
  falha abaixo do mínimo (SC-001).
- **Rationale**: Torna FR-001 a FR-003 verificáveis a cada alteração (princípio VI).

## R3. Keyboard focus

- **Decision**: Botões e links usam a cor `Focus` translúcida do tema; campos de texto usam a borda
  `Primary`; a lista marca com uma barra a linha selecionada enquanto tem o foco.
- **Rationale**: O botão do Fyne v2.8.3 indica o foco combinando `Focus` com a cor de fundo. Uma
  busca numérica encontrou uma cor por variante que atinge 3:1 com o entorno e 4,5:1 com o texto nos
  botões comuns, de destaque e de perigo. A lista só realça o item com a cor de passagem do
  ponteiro, que é quase invisível, por isso precisa de marca própria. O contorno em volta da lista,
  usado primeiro, foi rejeitado pelo responsável por ser pesado e aparecer também ao clicar.
- **Measured**: no tema claro, o botão comum muda 3,0:1 ao receber o foco; os de destaque e perigo,
  1,6:1 a 1,7:1. No escuro, de 1,8:1 a 2,5:1. A exigência da spec é o contraste com o entorno, que é
  atendido; a percepção nos botões coloridos é validada pelo responsável (SC-002).
- **Approval**: em 2026-11-30, o responsável aprovou pelas imagens o foco dos botões somente por cor.
- **Alternatives considered**: contorno próprio em todos os controles (exige substituir os botões
  internos dos diálogos; mais código sem necessidade comprovada).

## R4. Row hierarchy

- **Decision**: Nome em negrito no tamanho normal; demais linhas no tamanho de legenda.
- **Rationale**: Cria hierarquia sem reduzir o contraste e libera altura (FR-004, FR-005).
- **Alternatives considered**: cor mais clara nas linhas secundárias (o rótulo de baixa importância
  do Fyne usa a cor de desabilitado, o que confundiria disponibilidade).

## R5. Icon asset

- **Decision**: O SVG fica em `internal/ui/assets/icon.svg`, incorporado ao binário com `go:embed`,
  idêntico ao contrato, o que um teste verifica. É definido como ícone da aplicação e exibido nos
  estados vazio e de carregamento.
- **Rationale**: Recurso próprio, sem arquivo externo em execução. O leitor de SVG do toolkit ignora
  `rx` em retângulos, verificado no protótipo.

## R6. Window and taskbar icon

- **Decision**: A aplicação passa a usar o identificador `lima-desktop` (`app.NewWithID`), que o Fyne
  informa como `app_id` em Wayland. Um script versionado instala, a pedido do usuário, um atalho
  oculto e o ícone no diretório de dados do usuário
  ([contracts/desktop-integration.md](contracts/desktop-integration.md)).
- **Sources**: <https://www.glfw.org/docs/latest/group__window.html> (`glfwSetWindowIcon`: em Wayland
  o ícone vem do atalho de aplicativo);
  <https://specifications.freedesktop.org/desktop-entry-spec/latest/> (`NoDisplay`);
  <https://specifications.freedesktop.org/icon-theme-spec/latest/>.
- **Confirmed**: em 2026-11-30, o KDE do ambiente de referência exibiu o ícone na barra de título e,
  depois de reiniciar a sessão, na barra de tarefas, usando o atalho com `NoDisplay=true`. Antes
  disso a barra mostrava um ícone genérico, porque o `plasmashell` era anterior à criação do
  diretório `icons/hicolor/scalable` do usuário; o script avisa nesse caso.
- **Security**: grava apenas dois arquivos do próprio usuário, sem privilégios, sem sobrescrever
  nem apagar arquivos alheios (princípio I).
- **Alternatives considered**: atalho visível (não escolhido); somente ícone interno (não atende).

## R7. Buttons

- **Decision**: Botão disponível com fundo mais forte; indisponível com fundo transparente. A cor de
  foco do tema claro foi recalculada para o novo fundo.
- **Rationale**: Na validação da janela, o contraste calculado era suficiente, mas os dois botões
  pareciam iguais (FR-021).

## R8. Details panel without scrolling

- **Decision**: Cabeçalho, ações em uma linha, três blocos de recursos e um quadro em duas colunas.
  Os comandos da CLI passam para um diálogo. O painel continua dentro de uma área com rolagem, como
  segurança para conteúdo adicional.
- **Rationale**: Cabe na janela mínima, o que um teste verifica em cada estado (FR-019, SC-007); um
  diálogo não aumenta a altura do painel.
- **Alternatives considered**: seção recolhível (aumenta a altura ao abrir); janela mínima maior
  (não atende telas pequenas).

## R9. Theme preference

- **Decision**: `Preferences` do Fyne, com a chave `theme`; exige o identificador `lima-desktop`
  (R6). O tema próprio recebe a variante escolhida e, em "system", respeita a informada pelo toolkit.
- **Security**: valor lido é entrada externa; qualquer outro vira `system`.
- **Rationale**: Mecanismo do toolkit, no diretório de configuração do usuário, sem dependências
  (<https://docs.fyne.io/explore/preferences/>). Nenhum estado do Lima é persistido.
