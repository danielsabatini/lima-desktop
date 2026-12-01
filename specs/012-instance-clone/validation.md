# Validation: Instance Clone

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Clonar origem protegida sem alterá-la; cópia desligada, desprotegida e com os mesmos recursos; destino existente recusado | `TestIntegrationClone` no Lima 2.0.0 e 2.3.0 | Aprovado nas duas versões |
| Argumentos separados `clone -- <old> <new>`, sem `--start`; nomes inválidos ou iguais não executam | `TestClientCloneArguments`, `TestClientCloneRefusesUnsafeInput` | Aprovado com `-race` |
| Disponibilidade, sugestão de nome, aviso de espaço, revalidação, confirmação de origem e cópia, reserva do nome da cópia e limpeza sugerida após falha | `internal/inventory/cloning_test.go` | Aprovado com `-race` |
| Tamanho do diretório sem seguir links simbólicos | `TestDirSize`, `TestDirSizeUnknown` | Aprovado com `-race` |
| Diálogo, bloqueios, avisos, **Activity**, seleção da cópia, reinício do `watch`, **Start after cloning** e encaixe em 800 × 600 e 1024 × 768 | `internal/ui/clone_test.go` e capturas | Aprovado com `-race` |

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (incluindo `darwin` e `windows`), `golangci-lint`
(0 issues), `go test -race` com cobertura, integração no Lima 2.0.0 e 2.3.0, `govulncheck`
(sem vulnerabilidades) e quality gate do SonarQube (`PASSED`).

## Manual Validation

O responsável confirmou em 2026-12-01 que testou a funcionalidade na janela real via
`go run ./cmd/lima-desktop` e a aprovou. A confirmação não detalhou individualmente cada item do
[`quickstart.md`](quickstart.md).
