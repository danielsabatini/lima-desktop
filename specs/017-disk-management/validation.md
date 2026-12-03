# Validation: Disk Management

**Feature**: [spec.md](spec.md)

## Automated Checks (2026-12-03)

`make verify` aprovado sobre o código final:

| Check | Result |
|---|---|
| `gofmt`, `go vet` (inclusive macOS e Windows), `golangci-lint` | Aprovados, 0 avisos |
| `go test -race ./...` | Aprovado |
| Integração no Lima 2.0.0 e 2.3.0 | Aprovada |
| `govulncheck` | Nenhuma vulnerabilidade encontrada |
| SonarQube | Quality gate **PASSED** |

Cobertura por pacote: `internal/lima` 93,6%, `internal/inventory` 95,4%, `internal/ui` 96,2%.

A primeira análise do SonarQube reprovou por três apontamentos novos (texto repetido em
`internal/inventory/disks.go`, complexidade de `showOperation` e uma função vazia sem comentário em
`internal/ui/troubleshoot.go`, esta vinda da 016). Os três foram corrigidos antes da aprovação.

`TestStopWhileStartingInterruptsTheStart`, intermitente antes desta funcionalidade, foi corrigido: o
teste encerrava o início antes de o desligamento verificar o estado observado.

## Known Limitation

No Lima 2.0.0, `limactl list --json` não informa o `mountPoint` de uma entrada de
`additionalDisks`. Em um disco com ponto de montagem personalizado, **Instance information** mostra o
caminho padrão `/mnt/lima-<nome>` (afeta o FR-017). A opção é preservada no `lima.yaml` ao anexar e
desanexar outros discos.

## Manual Validation

Em 2026-12-03 o responsável usou a aplicação e informou que tudo funcionou bem. Pontos levantados:

- o ícone **Disks** precisava representar um disco e ter uma divisória: corrigido e aprovado;
- os discos anexados deveriam ficar mais visíveis, junto da configuração da máquina: fica para uma
  especificação própria, que reorganiza o painel da instância.
