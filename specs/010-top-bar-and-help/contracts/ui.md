# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Complementa [002](../../002-visual-identity/contracts/ui.md),
[003](../../003-activity-panel/contracts/ui.md),
[008](../../008-instance-console/contracts/ui.md) e
[009](../../009-instance-access/contracts/ui.md). Textos da interface em inglês.

## Top Bar

- **Esquerda**: ícone da aplicação (`22 × 22`) e título **Lima Desktop** em negrito.
- **Direita**: dois grupos de botões compactos (`30 × 30`) somente ícone separados por divisória
  vertical na cor `Separator`:
  1. Tema: **System** (meio-círculo), **Light** (sol), **Dark** (lua). Apenas o tema ativo fica
     preenchido (`MediumImportance`); os demais ficam sem fundo (`LowImportance`).
  2. Utilitários: **Refresh** (`ViewRefreshIcon`), **Troubleshoot** (chave inglesa original),
     **Help** (`HelpIcon`).
- **Avisos de ambiente**: permanecem abaixo da barra superior quando houver alertas.

## Activity Footer (Environment Summary)

- No canto direito do cabeçalho da **Activity** (tanto recolhida quanto expandida), em texto de
  legenda discreto (`CaptionText`, `LowImportance`, truncamento por reticências):
  - Lima disponível: `Lima <versão> | <os>/<arch> | <LIMA_HOME>` (com `~` no lugar da pasta pessoal).
  - Lima indisponível: `Lima is not available | <os>/<arch>`.

## Help Dialog

Título `"Help"`, botão `"Close"` (fecha também com `Esc`, devolvendo o foco ao botão **Help**).
Seções:

1. **Action icons**: legenda curta das ações de instância, estados de VM e barra superior.
2. **Keyboard shortcuts**: `Tab / Shift+Tab`, `Up / Down`, `Space`, `Enter / Esc`, `Ctrl+R`,
   `Ctrl+]` no console serial.
3. **Good to know**: fechar o Lima Desktop nunca desliga VMs nem encerra sessões de terminal.
4. **Documentation**: link oficial `"Lima documentation"` (`https://lima-vm.io/docs/`).

## Details Frame Typography

- Os valores dos 7 campos do quadro de detalhes (`Guest OS`, `Architecture`,
  `Virtualization driver`, `Guest user`, `SSH`, `Deletion protection`, `Directory`) são exibidos
  em **negrito (`12 pt`)**.
