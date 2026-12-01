# Validation: Instance Rename

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Renomear instância desligada (pura e combinada com alteração de CPUs) no Lima real | `TestIntegrationEdit` no Lima 2.0.0 e 2.3.0 | Aprovado nas duas versões |
| Montar argumentos separados `limactl rename`, recusar mesmo nome ou nome inválido | `TestClientEditArguments`, `TestClientEditRefusesUnsafeOrEmptyInput`, `TestEditIsNotAnActionOnDo` | Aprovado com `-race` |
| Bloquear `ActionRename` em instâncias protegidas ou ligadas, rejeitar conflito na revalidação e confirmar ausência do antigo + presença do novo | `TestRenameAvailabilityAndNameCheck`, `TestRenameOperationConfirmsAndRejectsConflict` | Aprovado com `-race` |
| Campo `Name` no diálogo **Edit**, desabilitado quando protegida, validação em tempo real, seleção automática após `Renamed` sem `"no longer exists"` e encaixe em 800 × 600 e 1024 × 768 | `TestEditDialogRenameFlowAndSelection`, `TestEditDialogProtectedDisablesNameOnly`, `TestEditDialogFitsWindowSizes` e capturas | Aprovado com `-race` |

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (incluindo `darwin` e `windows`), `golangci-lint`
(0 issues), `go test -race` com cobertura, integração no Lima 2.0.0 e 2.3.0, `govulncheck`
(sem vulnerabilidades) e quality gate do SonarQube (`PASSED`). A primeira execução reprovou o
gate por complexidade cognitiva de `TestIntegrationEdit`; o teste foi dividido em funções
auxiliares sem alterar as verificações.

## Manual Validation

O responsável validou a funcionalidade na janela real via `go run ./cmd/lima-desktop`,
aprovando a **spec 011** e autorizando os commits, merge na `dev` e push. A confirmação não
detalhou individualmente cada item do [`quickstart.md`](quickstart.md).
