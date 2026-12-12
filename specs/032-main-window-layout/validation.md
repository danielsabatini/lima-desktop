# Validation: Main Window Layout

Validação em 2026-12-05, Linux AMD64, com os dados simulados dos testes de `internal/ui`.

## Automated

Executado sobre o conjunto final das mudanças: `make verify` aprovado, com `golangci-lint` com 0
issues, testes com `-race`, integração com o Lima, `govulncheck` sem vulnerabilidades e SonarQube
`QUALITY GATE STATUS: PASSED`.

## Results

| Criterion | Evidence | Result |
|---|---|---|
| FR-001, SC-001: mensagem só na barra da **Activity** | `TestActivityStartsCollapsedAndEmpty` | Aprovado |
| FR-002, SC-002: contagem com ` \| ` | `TestInstanceCountsUseTheRowSeparator` | Aprovado |
| FR-003–FR-005: cartão **Connected network** | `TestConnectedNetworkText`, `TestConnectedNetworkTileIsNotCut` | Aprovado |
| FR-006, SC-003: botões entre os cartões e as abas | `TestDetailsOrder`, `TestAccessButtonsAreAboveTheTabs` | Aprovado |
| FR-007–FR-009: aba **Storage** | `TestStorageTabLayout`, `TestRootDiskTextDoesNotDependOnTheSize`, `TestStorageTabShowsDisksFoldersAndSnapshots` | Aprovado |
| FR-010: uma ou duas linhas de cartões | `TestTilesWrapInANarrowPanel` | Aprovado |
| FR-012: vãos iguais entre os blocos | `TestSpaceBetweenFrames` | Aprovado |
| FR-013: botões alinhados aos cartões | `TestAccessButtonsAlignWithTheTiles` | Aprovado |
| FR-014: 8 px entre os blocos da janela principal | `TestMainWindowBlocksAreEvenlySpaced` | Aprovado |
| FR-015: textos dos cartões em 10 e 16 | `TestTileTextSizes` | Aprovado |
| FR-011, NFR-002, SC-004: encaixe | `TestDetailsFitTheSmallestWindow`, `TestDetailsFitWithTheActivity` e capturas | Aprovado |

## Visual Check

Capturas geradas pelo driver de teste, não pela aplicação em uma sessão gráfica real:
`800 × 600` (Overview claro e Network escuro) com os cartões em 2×2 e nada cortado;
`1024 × 768` (Storage escuro e **Activity** aberta) com os cartões em uma linha.

## Review by the Maintainer

O responsável revisou a janela na aplicação, em uma sessão gráfica com instâncias reais, pediu os
ajustes de FR-012 a FR-015 e considerou a especificação finalizada em 2026-12-05. Os ajustes FR-014
e FR-015 não têm confirmação visual registrada na aplicação.

## Findings During Implementation

- `Default user-mode +1` não cabia no cartão; o texto passou a `Default` (spec, Clarifications).
- Quatro cartões em linha cortavam o painel em `800 × 600`. O teste de encaixe só media a altura e
  passou a medir também a largura.
- Em `800 × 600` com a **Activity** aberta, o limite de rolagem passou de 32 px para 90 px, com
  aprovação do responsável.

## Not Verified

- Roteiro completo do quickstart na aplicação, incluindo redes `user-v2` reais, o alcance dos
  botões com `Tab` e o arraste do divisor da lista.
- macOS e Windows: sem execução; a compilação dos pacotes com Fyne não é verificada neles.

> Nota de encerramento de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): o roteiro completo
> do quickstart continua sem evidência registrada e permanece pendente. No macOS, os pacotes com Fyne
> passaram a ser compilados e testados na [036](../036-macos-support/validation.md) (`make test` com
> `-race` no Mac, `internal/ui` 96,3 %), o que não equivale a executar este quickstart. O Windows
> continua sem execução.
