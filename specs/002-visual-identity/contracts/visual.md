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
| `Button` | `#d3dfbd` | `#394529` |
| `DisabledButton` | `#00000000` | `#00000000` |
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
| `Restart` | `#e8c547` | `#f2dd6e` |
| `ForegroundOnRestart` | `#1a2016` | `#1a2016` |
| `Focus` | `#67850dd9` | `#378a0ecc` |
| `Hyperlink` | `#47660f` | `#b4dc4a` |
| `InputBorder` | `#656c5c` | `#8b937f` |
| `PlaceHolder` | `#656c5c` | `#8b937f` |
| `Separator` | `#a3ad93` | `#333b2a` |
| `OverlayBackground` | `#ffffff` | `#1b2115` |
| `MenuBackground` | `#ffffff` | `#1b2115` |
| `InputBackground` | `#ffffff` | `#1b2115` |
| `Hover` | `#1a201612` | `#ffffff14` |

## Contrast Pairs

Verificados por teste automatizado nas duas variantes (FR-001 a FR-003). "Focado" é a cor do botão
combinada com `Focus`, como o toolkit a desenha.

| Foreground | Background | Minimum |
|---|---|---|
| `Foreground` | `Background`, `Button`, `Selection`, `OverlayBackground`, `InputBackground`, `Button` e `InputBackground` focados | 4,5:1 |
| `ForegroundOnPrimary` | `Primary`, `Primary` focado | 4,5:1 |
| `ForegroundOnError` | `Error`, `Error` focado | 4,5:1 |
| `ForegroundOnSuccess` | `Success` | 4,5:1 |
| `ForegroundOnWarning` | `Warning` | 4,5:1 |
| `ForegroundOnRestart` | `Restart` | 4,5:1 |
| `Hyperlink`, `Error`, `Warning` | `Background`, `OverlayBackground` | 4,5:1 |
| `Disabled` | `Background`, `OverlayBackground` | 3:1 |
| `Success`, `Warning`, `Disabled` | `Selection` | 3:1 |
| `Primary`, `InputBorder` | `Background`, `OverlayBackground` | 3:1 |
| `Button`, `Primary` e `Error` focados | `Background`, `OverlayBackground` | 3:1 |
| `Background` focados (contorno de link; não há links em diálogos) | `Background` | 3:1 |

No tema claro, `Separator`, usada nas bordas e divisões, tem pelo menos 2:1 sobre `Background`,
por pedido do responsável na validação da janela.

## Instance Row

- Ícones de estado distintos na forma e na cor: monitor de VM preenchido com símbolo de execução na
  cor `Success` (`Running`), monitor vazado com barra na cor `Disabled` (`Stopped`), histórico
  (`Installing`) e triângulo de alerta na cor `Warning` (`Broken`/outros).
- Primeira linha: nome em negrito no tamanho de texto normal, com os três botões rápidos de ciclo
  de vida (`Start`, `Stop`, `Restart`) somente ícone e compactos (`28 × 28`, mesmas cores semânticas
  da barra de detalhes, apenas os aplicáveis habilitados) alinhados à direita.
- Segunda linha: estado da instância seguido de sistema operacional, driver e arquitetura, no
  tamanho de legenda do tema, na cor `Foreground`.
- Terceira linha: recursos alocados (ou andamento da operação), no tamanho de legenda do tema, na
  cor `Foreground`.
- Lista com foco do teclado: barra de 4 unidades na cor `Primary`, à esquerda da linha selecionada
  ou, sem seleção, da primeira. O espaço da barra é sempre reservado.

## Icon

- Fonte: [icon.svg](icon.svg), desenho original deste projeto, sob a licença do projeto.
- Formas descritas como caminhos, porque o desenho de SVG do toolkit ignora cantos arredondados em
  retângulos.
- Exibido nos estados vazio e de carregamento, com 96 unidades, e definido como ícone da aplicação.
