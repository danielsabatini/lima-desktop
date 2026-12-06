# Research: Dialog System (Flat Editorial)

Verificações em 2026-12-05 no código vigente da `dev` (`internal/ui/dialogs.go`, `delete_dialog.go`,
`quit.go`, `settings_dialog.go`, `troubleshoot.go`, `help_dialog.go`, `operation_details.go`,
`actions.go`, `setup_view.go`, `theme.go`, `settings_test.go`) e no código-fonte do Fyne v2.8.3
(`dialog/base.go`).

## R1. Custom Modal Over `widget.NewModalPopUp`

- **Decision**: Implementar `modalDialog` em `internal/ui/modal.go` sobre `widget.NewModalPopUp`,
  compartilhando com os diálogos existentes somente os métodos usados por `showSizedDialog`
  (`Show`, `Hide`, `Resize`, `MinSize` e `SetOnClosed`).
- **Rationale**: No Fyne v2.8.3 (`dialog/base.go:154`), o próprio `dialog.Dialog` usa
  `widget.NewModalPopUp`. A interface reduzida permite reutilizar `showDialog` /
  `showSizedDialog` e manter compatibilidade total com `window.Canvas().Overlays().Top()` (usado por
  todos os testes e guardas de sobreposição), além de permitir migração gradual nas specs `033`,
  `034` e `035` sem duplicar controle de foco/teclado.
- **Alternatives considered**: Hackear os filhos internos de `dialog.CustomDialog` (frágil, viola
  princípio III) ou reescrever todos os 15 diálogos de uma vez (escopo grande demais para revisar).

## R2. Theme Tokens for Tinted Surfaces and Badges

- **Decision**: Adicionar ao `brandTheme` (`internal/ui/theme.go`) nomes de cor dedicados que
  respondem dinamicamente a claro/escuro:
  - `colorSurfaceTint`: fundo levemente tingido da barra lateral, do rodapé e das faixas de código
    (claro `#f3f6ee`, escuro `#161b11`);
  - `colorWarningSurface`: fundo suave do selo de alerta (claro `#fff6e8`, escuro `#2a2214`);
  - `colorDangerSurface`: fundo suave do selo de perigo (claro `#fdeceb`, escuro `#2e1513`).
  Os widgets que desenham esses fundos usam um `themedRect` (baseado em `widget.BaseWidget`, como o
  `frame` e o `tabMark` já existentes) para atualizar automaticamente quando o usuário troca de tema
  com o diálogo aberto.
- **Rationale**: `canvas.NewRectangle(theme.Color(...))` puro congela a cor no momento da criação;
  um widget leve de 25 linhas atualiza no `Refresh()` do tema e garante contraste WCAG AA nos dois
  modos (`theme_test.go`).

## R3. Log File Path and Command Strip Without Horizontal Scroll

- **Decision**: Criar `codeStrip(text string)` em `internal/ui/modal.go`: fundo `colorSurfaceTint`
  com cantos arredondados (`5px`), texto monoespaçado selecionável com `fyne.TextWrapBreak` e botão
  `Copy` alinhado à direita. Usar `codeStrip` em **Troubleshoot** (substituindo `pathRow` com
  `NewHScroll`), nas confirmações e em **CLI commands**.
- **Rationale**: `pathRow` (`setup_view.go:89`) envolve o caminho em `container.NewHScroll`, o que
  corta o caminho e desenha uma barra preta horizontal ao lado do botão `Copy`. Com `TextWrapBreak`,
  o caminho inteiro fica legível sem rolagem horizontal em `800 × 600` e `1024 × 768`. `pathRow`
  permanece em `setup_view.go` caso ainda tenha uso fora dos diálogos (ou é removido se ficar sem
  uso, conforme verificação na implementação).

## R4. Sidebar Navigation and Keyboard Compatibility

- **Decision**: Na variante com barra lateral (`newSidebarModal`), manter o `keyList` existente (ou
  uma lista focável com a mesma semântica de `Tab`, setas `Up`/`Down` e `Esc`) dentro da faixa
  esquerda `colorSurfaceTint`, com o título do diálogo acima e divisória vertical à direita. O
  painel direito exibe um cabeçalho por seção (título + subtítulo + botão `×`), o conteúdo rolável
  e o rodapé tingido.
- **Rationale**: `settings_test.go` já valida `Tab` até o `keyList`, navegação por seta e `Esc`
  fechando e devolvendo foco ao botão **Settings**. Preservar `keyList` mantém acessibilidade total
  por teclado e prepara o mesmo padrão para **Edit** e **New instance** na `034`.

## R5. Semantic Footer Buttons Without Redundant Icons

- **Decision**: Rodapé com `colorSurfaceTint`, divisória superior fina e botões alinhados à direita
  com vão de `8 px` (`frameGap()`). Botão **Cancel** usa `widget.LowImportance` (texto discreto);
  ação principal usa:
  - `widget.HighImportance` (verde primário) para salvar/criar;
  - `widget.WarningImportance` (âmbar) para **Stop**, **Restart**, **Unprotect** e **Quit**;
  - `widget.DangerImportance` (vermelho) para **Delete**.
  Botões de rodapé não carregam ícones redundantes (`✓` / `×`).
- **Rationale**: Alinha com o protótipo aprovado (`proposta-b.html`), elimina a inconsistência entre
  `NewCustomConfirm` (com ícones) e `NewCustomWithoutButtons` (sem ícones) e reforça a hierarquia
  semântica de ações destrutivas.
- **Impact on tests**: Conferir em `delete_dialog_test.go`, `lifecycle_ui_test.go`, `quit_test` e
  `settings_test.go` se algum teste procura por ícone em vez de texto do botão — os helpers usam
  `findButton(t, window, "Stop")` por texto, portanto permanecem compatíveis.

## R6. Sizing and Fit in `800 × 600`

- **Decision**: Definir larguras e alturas máximas seguras:
  - Confirmações: largura `500 px`, altura de `264 px`, ou `308 px` para **Delete**, com rolagem
    interna quando o conteúdo exigir;
  - Diálogos de leitura (**Help**, **CLI commands**, **Operation details**): largura `560 px`,
    altura `440 px`;
  - Diálogos com barra lateral (**Settings**): largura `660 px` (barra lateral `176 px` + painel
    direito), altura `440 px`.
  Quando a janela for menor que a altura/largura desejada, `showSizedDialog` limita o tamanho do
  modal à área útil da janela com margem mínima de `24 px` em cada lado.
- **Rationale**: Garante que nenhum modal corte o botão `×` ou o rodapé em `800 × 600`.
