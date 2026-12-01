# Validation: Top Bar Refinement and Help Dialog

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Barra superior com `[L] Lima Desktop`, 3 ícones de tema, divisória vertical e ícones `Refresh`, `Troubleshoot` (chave inglesa) e `Help` (`?`) em 800 × 600 e 1024 × 768 | `TestTopBarIconsAndOrder`, `TestEnvironmentBarFitsWithOperations` e capturas | Aprovado com `-race` |
| Troca de tema pelos 3 ícones, destaque exclusivo do ativo e persistência nas preferências | `TestThemeFollowsTheSystemByDefault`, `TestChosenThemeIsAppliedAndRemembered`, `TestUnknownThemePreference` | Aprovado com `-race` |
| Resumo do ambiente (`Lima <versão> | <os>/<arch> | ~/.lima`) no canto direito da barra da Activity (recolhida e expandida) | `TestEnvironmentSummaryInActivityFooter` | Aprovado com `-race` |
| Diálogo `Help` com legenda de ícones, atalhos, aviso seguro, link oficial, `Esc` e retorno de foco | `TestHelpDialogContentAndFocus` | Aprovado com `-race` |
| Valores em negrito (12 pt) no quadro de detalhes | `TestDetailsMetadataValuesAreBold` | Aprovado com `-race` |

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (inclusive `darwin` e `windows`), `golangci-lint` (0
issues), testes com `-race` (cobertura de 96,7% em `internal/ui`), integração no Lima 2.0.0 e
2.3.0, `govulncheck` sem vulnerabilidades e quality gate do SonarQube **PASSED**.

## Manual Validation

O responsável validou a barra superior, os 3 ícones de tema, o rodapé com separador ` | `, o
diálogo **Help (`?`)** e os valores em negrito (12 pt) na janela real via
`go run ./cmd/lima-desktop`, aprovando a funcionalidade. A confirmação não detalhou
individualmente cada item do [`quickstart.md`](quickstart.md).
