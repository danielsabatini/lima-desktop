# Research: Settings Dialog

**Feature**: [spec.md](spec.md)

Verificações de 2026-12-02 no código de `dev` (`3b66ea4`) e num mockup gerado com o Fyne v2.8.3 e o
tema da aplicação (`.workspace/settings-mock/`, fora do controle de versão), aprovado pelo
responsável nos temas claro e escuro, em 1024 × 768 e 800 × 600.

## R1. Modal Dialog Instead of a Separate Window

- **Decision**: A área **Settings** é um `dialog.CustomDialog` aberto por `showSizedDialog`, como
  **Help**, **CLI** e **Edit**.
- **Rationale**: Mantém o padrão único de diálogos (Princípio VII), reaproveita `Esc`, **Close** e a
  devolução do foco ao botão que abriu, e conserva o modelo atual do **Troubleshoot** como retrato do
  momento da abertura, sem estado ao vivo para manter coerente (Princípio V). O diálogo modal também
  impede abrir uma segunda cópia, porque cobre a barra superior.
- **Alternatives considered**: janela própria do Fyne (`app.NewWindow`), rejeitada: exigiria fechar
  junto com a janela principal, atualizar última falha e avisos enquanto aberta, e a posição no Linux
  fica a cargo do gerenciador de janelas.

## R2. Section Navigation

- **Decision**: Lista de seções à esquerda com `widget.List`, largura fixa de 140, separador vertical
  e o conteúdo da seção selecionada à direita, em `container.NewVScroll`. As seções são uma lista
  ordenada de pares nome e construtor de conteúdo; a primeira vem selecionada.
- **Rationale**: `widget.List` já recebe foco por `Tab` e muda a seleção pelas setas, atendendo ao
  FR-005 sem código de teclado próprio. Com uma única seção, a lista e a seleção continuam visíveis
  (FR-003), e a próxima seção prevista (local das instâncias) entra como mais um item.
- **Alternatives considered**: `container.AppTabs` (abas no topo), rejeitada porque consome altura
  em 800 × 600 e o mockup aprovado usa lista lateral; sem lista enquanto houver uma seção, rejeitada
  porque mudaria a navegação quando a segunda seção chegar.

## R3. Dialog Size

- **Decision**: Largura de 680 e altura `troubleshootHeight` (440), por `showSizedDialog`.
- **Rationale**: A largura atual dos diálogos (`dialogWidth`, 520) não comporta a lista lateral e o
  caminho do log; 680 cabe na janela mínima de 800 de largura com margem, como no mockup. A altura
  é a mesma do **Troubleshoot** e do **Help**, já validada em 800 × 600
  (`TestTroubleshootFitsTheSmallestWindow`).

## R4. Troubleshoot Content Reuse

- **Decision**: Extrair de `showTroubleshoot` uma função que monta o conteúdo da seção e recebe a
  ação de fechar a área, usada por **Check environment again** antes de `w.discover()`. Textos,
  ordem e comportamentos não mudam.
- **Rationale**: Atende ao FR-004 sem duplicar código e mantém os testes atuais do conteúdo
  (`TestTroubleshoot`, `TestTroubleshootWithoutALogFile`, `TestLogPathIsNotBroken`) válidos, trocando
  apenas o botão acionado.

## R5. Gear Icon

- **Decision**: Usar `theme.SettingsIcon()` do Fyne no botão, agora chamado `settings`, e remover o
  SVG da chave inglesa (`troubleshootGlyph`).
- **Rationale**: O ícone vem do toolkit já adotado, como `theme.ViewRefreshIcon()` e
  `theme.HelpIcon()` na mesma barra; não reproduz material de terceiros (Princípio VII) e acompanha
  o tema automaticamente.
- **Alternatives considered**: SVG original de engrenagem, rejeitado: sem ganho para o usuário e
  com mais código para manter.

## R6. Supersession of Spec 010

- **Decision**: A spec 010 não é editada. Esta funcionalidade substitui o FR-003 da 010 e atualiza a
  legenda do **Help**, o `README.md` e o `CHANGELOG.md`.
- **Rationale**: A 010 está aprovada, implementada e validada; reescrevê-la apagaria o registro do
  que foi entregue (Princípio VIII).

## R7. Principle II Deviation

- **Finding**: A área nasce com uma única seção; a lista de seções existe para receber a próxima
  configuração prevista, o local das instâncias, que ainda não tem especificação.
- **Decision**: Aceitar o desvio, aprovado pelo responsável em 2026-12-01, e registrá-lo no
  Complexity Tracking do `plan.md`. O custo é baixo: uma lista com um item e um construtor por seção,
  sem interfaces nem camadas novas.
- **Pillar resolution**: Simplicidade (pilar 2) cede à evolução planejada pelo responsável, sem efeito
  sobre Segurança (pilar 1); a estrutura não adiciona entradas, processos nem dados.
- **Note**: o Constitution Check do [plan.md](plan.md) classifica o Princípio II como "Não
  conforme", com a exceção aprovada registrada no Complexity Tracking; a constituição admite
  somente as categorias "Conforme", "N/A" e "Não conforme"
  (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).
