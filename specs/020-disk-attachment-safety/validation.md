# Validation: Disk Attachment Safety

**Feature**: [spec.md](spec.md)

## Automated Checks (2026-12-03)

`make verify` aprovado sobre o código final:

| Check | Result |
|---|---|
| `gofmt`, `go vet` (inclusive macOS e Windows), `golangci-lint` | Aprovados, 0 avisos |
| `go test -race ./...` | Aprovado; `internal/inventory` 95,6% e `internal/ui` 96,4% de cobertura |
| Integração no Lima 2.0.0 e 2.3.0 | Aprovada |
| `govulncheck` | Nenhuma vulnerabilidade encontrada |
| SonarQube | Quality gate **PASSED** |

O limite de nome para versões anteriores ao Lima 2.3.0 é coberto por testes automatizados; a
formatação que ele evita foi reproduzida com um convidado real antes da especificação
([research.md](research.md), R1).

## Manual Validation

Em 2026-12-03 o responsável usou a aplicação com o Lima 2.3.0 e informou que tudo funcionou muito
bem.

## Traceability

Ligação de requisitos e critérios sem rastreamento às tarefas e evidências existentes (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Evidence |
|---|---|
| [SC-001](spec.md) (nenhum disco de nome longo criado ou anexado antes do Lima 2.3.0) | [tasks.md](tasks.md) T001, T002 e T004, com os testes aprovados em **Automated Checks** acima, que registram o limite de nome coberto por testes automatizados; reprodução do defeito em [research.md](research.md) (R1) |
| [SC-002](spec.md) (nenhum disco anexado a duas instâncias; nenhum clone de instância com discos adicionais) | [tasks.md](tasks.md) T002 (regra de anexo e revalidação) e T003 (**Clone** indisponível), com os testes aprovados em **Automated Checks** acima |
