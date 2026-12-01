# Validation: Instance Access Details

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Decodificar `Guest user`, `Hostname`, `SSHAddress`, `SSHLocalPort`, `SSHConfigFile` e `LoadDotSSHPubKeys` sem decodificar `IdentityFile` | `TestListDecodesAccessFieldsWithoutPrivateKey`, `TestListOutOfRangePortIsIgnored`, `TestClientListContract` | Aprovado com `-race` |
| Montar comando `ssh -F` com quoting seguro e rejeitar valores inseguros | `TestSSHCommand`, `TestCLIDialogIncludesCopyableSSHCommand` | Aprovado com `-race` |
| Conferir campos de acesso reais em `limactl list --json` nas duas versões | `TestIntegrationAccess` | Aprovado no Lima 2.0.0 e 2.3.0 |
| Exibir `Guest user`, `SSH access` (`Stopped`, `Running`, `LoadDotSSHPubKeys`, desconhecido) e nota de console QEMU cabendo em 800 × 600 com Activity aberta | `TestAccessDetailsStoppedAndRunning`, `TestAccessDetailsUnknownFallback`, `TestConsolePasswordNoteOnlyForQEMU`, `TestAccessDetailsFitSmallestWindow`, `TestDetailsFitWithTheActivity` e capturas em 800 × 600 e 1024 × 768 | Aprovado com `-race` |

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (inclusive `darwin` e `windows`), `golangci-lint` (0
issues), testes unitários e de UI com `-race` (cobertura de 96,7% em `internal/ui`, 93,5% em
`internal/inventory` e 92,4% em `internal/lima`), integração em Lima 2.0.0 e 2.3.0, `govulncheck`
sem vulnerabilidades e quality gate do SonarQube **PASSED**.

## Manual Validation

O responsável validou o layout em 3 colunas (valores em 12 pt) e os detalhes de acesso na janela
real via `go run ./cmd/lima-desktop`, aprovando a funcionalidade e a integração na `dev`. A
confirmação não detalhou individualmente cada item do [`quickstart.md`](quickstart.md).
