# Contract: Visual Identity

**Feature**: [../spec.md](../spec.md) | **Research**: [../research.md](../research.md)

Paleta A e ícone b, aprovados em 2026-11-30.

## Colors

Cores em hexadecimal; quando houver oito dígitos, os dois últimos são a opacidade. Nomes não
listados usam o tema padrão do Fyne.

| Theme color | Light | Dark |
|---|---|---|
| `Background` | `#fbfcf9` | `#14180f` |
| `Foreground` | `#1a2016` | `#eef2e8` |
| `Button` | `#e6ebdf` | `#2b3322` |
| `DisabledButton` | `#eff1eb` | `#1e2418` |
| `Disabled` | `#656c5c` | `#8b937f` |
| `Primary` | `#47660f` | `#b4dc4a` |
| `ForegroundOnPrimary` | `#ffffff` | `#16200a` |
| `Selection` | `#e0efbc` | `#30430f` |
| `Success` | `#00736a` | `#4fd0c0` |
| `Warning` | `#8f5300` | `#f0ac3c` |
| `Error` | `#b3261e` | `#ff8a80` |
| `ForegroundOnError` | `#ffffff` | `#2a0705` |
| `ForegroundOnSuccess` | `#ffffff` | `#06211d` |
| `ForegroundOnWarning` | `#ffffff` | `#261700` |
| `Focus` | `#2124047e` | `#378a0ecc` |
| `Hyperlink` | `#47660f` | `#b4dc4a` |
| `InputBorder` | `#656c5c` | `#8b937f` |
| `PlaceHolder` | `#656c5c` | `#8b937f` |
| `Separator` | `#d5dacd` | `#333b2a` |
| `OverlayBackground` | `#ffffff` | `#1b2115` |
| `MenuBackground` | `#ffffff` | `#1b2115` |
| `InputBackground` | `#ffffff` | `#1b2115` |
| `Hover` | `#1a201612` | `#ffffff14` |

## Contrast Pairs

Verificados por teste automatizado nas duas variantes (FR-001 a FR-003). "Focado" é a cor do botão
combinada com `Focus`, como o toolkit a desenha.

| Foreground | Background | Minimum |
|---|---|---|
| `Foreground` | `Background`, `Button`, `Selection`, `OverlayBackground`, `InputBackground`, `Button` focado | 4,5:1 |
| `ForegroundOnPrimary` | `Primary`, `Primary` focado | 4,5:1 |
| `ForegroundOnError` | `Error`, `Error` focado | 4,5:1 |
| `ForegroundOnSuccess` | `Success` | 4,5:1 |
| `ForegroundOnWarning` | `Warning` | 4,5:1 |
| `Hyperlink`, `Error`, `Warning` | `Background`, `OverlayBackground` | 4,5:1 |
| `Disabled` | `DisabledButton`, `Background` | 3:1 |
| `Success`, `Warning` | `Selection` | 3:1 |
| `Primary`, `InputBorder` | `Background`, `OverlayBackground` | 3:1 |
| `Button`, `Primary` e `Error` focados | `Background`, `OverlayBackground` | 3:1 |
| `Background` focados (contorno de link; não há links em diálogos) | `Background` | 3:1 |

## Instance Row

- Primeira linha: nome em negrito e estado, no tamanho de texto normal.
- Segunda e terceira linhas: no tamanho de legenda do tema, na cor `Foreground`.
- Lista com foco do teclado: contorno de 2 unidades na cor `Primary`.

## Icon

- Fonte: [icon.svg](icon.svg), desenho original deste projeto, sob a licença do projeto.
- Formas descritas como caminhos, porque o desenho de SVG do toolkit ignora cantos arredondados em
  retângulos.
- Exibido nos estados vazio e de carregamento, com 96 unidades, e definido como ícone da aplicação.
