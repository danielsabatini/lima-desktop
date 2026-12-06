# Research: Top Bar Refinement and Help Dialog

**Feature**: [spec.md](spec.md)

## R1. Top Bar Icon Controls and Original SVGs (Principle VII)

- **Decision**: Substituir o `widget.Select` de tema por um componente `themeSwitcher` com 3
  botões compactos (`30 × 30`) usando SVGs originais desenhados apenas com `<path>` (meio-círculo
  para `System`, sol para `Light`, lua para `Dark`). O tema selecionado usa `MediumImportance`
  (preenchido) e os outros dois usam `LowImportance` (somente ícone).
- **Troubleshoot vs Help**: Substituir `theme.HelpIcon()` em **Troubleshoot** por um SVG original
  de chave inglesa e reservar `theme.HelpIcon()` (`?`) exclusivamente para **Help**. Separar o
  grupo de tema e o grupo utilitário com um divisor vertical (`1 × 20`) na cor `Separator` do tema
  (atualizado em um pequeno `widget.BaseWidget` ou `Refresh()` ao trocar de tema!).
- **Rationale**: Elimina a ambiguidade do `?` em **Troubleshoot**, padroniza toda a janela na
  linguagem de botões compactos de ícone e garante independência de ícones de terceiros.

## R2. Environment Summary in the Activity Footer

- **Decision**: Exibir `Lima <versão> | <os>/<arch> | <LIMA_HOME>` (com `~` no lugar da pasta
  pessoal usando o `Redactor` já existente ou `lima.NewRedactor(home, "")`) no lado direito do
  cabeçalho da **Activity** (`CaptionText`, `LowImportance`, `TextTruncateEllipsis`).
- **Rationale**: Mantém o topo limpo com a marca **Lima Desktop**, não adiciona nenhuma barra extra
  que reduza a altura útil em **800 × 600** (preservando `TestDetailsFitWithTheActivity`) e mantém
  os avisos de ambiente na faixa superior de alertas.

## R3. Help Dialog and Bold Detail Values

- **Decision**: Abrir o diálogo `Help` no padrão de `Troubleshoot` (`showDialog`, `Esc`/`Close`
  devolvendo foco ao botão **Help**), contendo legenda dos ícones, atalhos de teclado, nota de
  encerramento seguro e link oficial `https://lima-vm.io/docs/`.
- **Details Frame**: Exibir os 7 valores de metadados (`Guest OS`, `Architecture`,
  `Virtualization driver`, `Guest user`, `SSH`, `Deletion protection` e `Directory`) em negrito
  (`12 pt`), mantendo contraste claro entre rótulo (`11 pt` normal) e valor (`12 pt` negrito).
