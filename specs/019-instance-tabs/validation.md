# Validation: Instance Details Tabs

**Feature**: [spec.md](spec.md)

## Automated Checks (2026-12-03)

`make verify` aprovado sobre o código final:

| Check | Result |
|---|---|
| `gofmt`, `go vet` (inclusive macOS e Windows), `golangci-lint` | Aprovados, 0 avisos |
| `go test -race ./...` | Aprovado; `internal/ui` com 96,3% de cobertura |
| Integração no Lima 2.0.0 e 2.3.0 | Aprovada |
| `govulncheck` | Nenhuma vulnerabilidade encontrada |
| SonarQube | Quality gate **PASSED** |

A primeira análise do SonarQube reprovou por um apontamento (função vazia sem comentário em
`internal/ui/details_tabs.go`), corrigido antes da nova execução.

## Manual Validation

Em 2026-12-03 o responsável usou a aplicação:

- pediu mais espaço entre as abas e a primeira linha: aumentado em 8 px e aprovado;
- aprovou as abas **Overview** e **Storage** e o título **Storage (n)**.

## Known Issue (017)

Na validação, o responsável anexou o mesmo disco a duas instâncias (`lab-1` e `lab-2`). A regra
vem da [017](../017-disk-management/spec.md), que permitiu esse compartilhamento. A correção fica na
especificação 020: um disco anexado a uma única instância, **Clone** bloqueado para instâncias com
discos adicionais até a especificação 021 (cópia dos discos, Lima 2.3.0 ou posterior) e limite de
nome de disco nas versões anteriores ao Lima 2.3.0, que formatam discos de nome longo a cada boot.

## Traceability

Ligação de requisitos e critérios sem rastreamento às tarefas e evidências existentes (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Evidence |
|---|---|
| [SC-003](spec.md) (campos anteriores disponíveis em uma das abas) | [tasks.md](tasks.md) T002 (campos de **Overview** e botões fora das abas) e T004 (seções de **Storage**), com os testes aprovados em **Automated Checks** acima; aprovação das abas **Overview** e **Storage** pelo responsável em **Manual Validation** |
