# Validation: Instance Snapshots

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Real Guests

Em 2026-12-01, Alpine 3.24 em `LIMA_HOME` temporário, com os comandos do Lima previstos em
[contracts/limactl.md](contracts/limactl.md).

| Lima | Criar (desligada) | Aplicar devolve o conteúdo | Excluir |
|---|---|---|---|
| 2.3.0 | Aprovado | Aprovado (`B` → `A`) | Aprovado |
| 2.0.0 | Aprovado | Aprovado (`B` → `A`) | Aprovado |

T013: repetido nas duas versões com o comando exatamente como a implementação o exibe
(`limactl snapshot <ação> --tag=<nome> <instância>`), com o mesmo resultado.

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Nomes, argumentos, comando copiável, entradas recusadas e leitura da listagem | `internal/lima/snapshot_test.go` | Aprovado com `-race` |
| Disponibilidade, proteção, revalidação, confirmação, instância ocupada | `internal/inventory/snapshots_test.go` | Aprovado com `-race` |
| Diálogo, confirmações, nomes ambíguos, **Activity**, log e encaixe em 800 × 600 e 1024 × 768 | `internal/ui/snapshot_test.go` e capturas | Aprovado com `-race` |
| Criar, listar, aplicar, excluir e tag inexistente em instância desligada | `TestIntegrationSnapshot` no Lima 2.0.0 e 2.3.0 | Aprovado nas duas versões |

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (incluindo `darwin` e `windows`), `golangci-lint`
(0 issues), `go test -race` com cobertura, integração no Lima 2.0.0 e 2.3.0, `govulncheck` (sem
vulnerabilidades) e quality gate do SonarQube (`PASSED`). A primeira execução reprovou o gate por
complexidade cognitiva da descoberta do ambiente; a montagem do que o ambiente oferece foi extraída
para `Services.creator`, sem mudar o comportamento.

### Revisão: indicador de snapshots

`make verify` aprovado depois da revisão (campo **Snapshots**, botão destacado e leitura do número):
mesmas etapas, quality gate `PASSED`. Testes: `internal/ui/snapshot_status_test.go`.

## Manual Validation

O responsável validou em 2026-12-01 na janela real, via `go run ./cmd/lima-desktop`, a funcionalidade
(**Snapshots**, criar, aplicar, excluir e proteção) e a revisão do indicador (campo **Snapshots** e
botão destacado), e aprovou ambas. A confirmação não detalhou individualmente cada item do
[`quickstart.md`](quickstart.md).
