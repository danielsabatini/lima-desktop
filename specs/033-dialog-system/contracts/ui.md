# UI Contract: Dialog System (Flat Editorial)

Referência visual aprovada: `.workspace/dialog-proposals/proposta-b.html`.

## Single-Pane Modal

```text
┌──────────────────────────────────────────────────────────┐
│ [!] Stop instance lab-0?                             [×] │
│     The instance is still starting                       │
│                                                          │
│ Stopping interrupts the start and may take a few         │
│ minutes: Lima forces the shutdown if the guest does not  │
│ respond.                                                 │
│                                                          │
│ Equivalent command                                       │
│ ┌──────────────────────────────────────────────────────┐ │
│ │ limactl stop lab-0                            [Copy] │ │
│ └──────────────────────────────────────────────────────┘ │
├──────────────────────────────────────────────────────────┤
│                                       Cancel     [Stop]  │ ← tinted footer
└──────────────────────────────────────────────────────────┘
```

- **Moldura:** fundo `ColorNameOverlayBackground`, borda `1px` `ColorNameSeparator`, cantos
  arredondados.
- **Cabeçalho:** título `16pt bold`, subtítulo opcional `12pt` secundário, selo semântico opcional
  à esquerda (`!` âmbar em `colorWarningSurface` ou `×` vermelho em `colorDangerSurface`), botão
  `×` à direita (`LowImportance`).
- **Corpo:** padding horizontal `20 px`, espaçamento vertical consistente entre blocos; quando o
  conteúdo puder crescer (Help, CLI commands, Operation details), rola verticalmente sem mover o
  cabeçalho nem o rodapé.
- **Rodapé:** fundo `colorSurfaceTint`, divisória superior `1px`, nota opcional à esquerda, ações à
  direita com vão de `8 px`.

## Sidebar Modal (Settings, e base para 034/035)

```text
┌───────────────────┬──────────────────────────────────────┐
│ Settings          │ Troubleshoot                     [×] │
│                   │ Logs, diagnostics and environment    │
│ ┌───────────────┐ │                                      │
│ │ Troubleshoot  │ │ Log file             [Open folder]   │
│ └───────────────┘ │ Diagnostic log on this computer      │
│   Monitoring      │ ┌──────────────────────────────────┐ │
│                   │ │ /home/.../lima-desktop.log [Copy]│ │
│                   │ └──────────────────────────────────┘ │
│                   │ ──────────────────────────────────── │
│                   │ Last failure                         │
│                   │ No recent failures                   │
│                   │ ──────────────────────────────────── │
│                   │ Environment          [Check again]   │
│                   │ Re-check Lima and prerequisites      │
│                   ├──────────────────────────────────────┤
│                   │                              [Close] │
└───────────────────┴──────────────────────────────────────┘
  ↑ full-bleed tinted sidebar (176 px)
```

- **Barra lateral:** fundo `colorSurfaceTint` da borda superior até a inferior, título do diálogo no
  topo, lista de seções (`keyList`) navegável por teclado e divisória vertical à direita.
- **Painel direito:** cabeçalho da seção selecionada + `×`, corpo rolável com linhas separadas por
  divisórias sutis (`settingRow`), rodapé tingido com botões alinhados à direita.

## Theme Colors (WCAG AA)

| Token | Light | Dark | Uso |
|---|---|---|---|
| `colorSurfaceTint` | `#f3f6ee` | `#161b11` | Barra lateral, rodapé, faixa de código |
| `colorWarningSurface` | `#fff6e8` | `#2a2214` | Fundo do selo de alerta |
| `colorDangerSurface` | `#fdeceb` | `#2e1513` | Fundo do selo de perigo |
