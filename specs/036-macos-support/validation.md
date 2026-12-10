# Validation: macOS Support

**Date**: 2026-12-10 | **Branch**: `036-macos-support`

> Registro em andamento: cada seção é preenchida quando a tarefa correspondente é concluída.

## T006: Lint Finding Not Reported by Earlier Validations

**Observation**: `revive` (`unexported-return`) aponta `ComputeInstanceHostConsumption`
(`internal/inventory/monitoring_host_processes.go`), exportada e retornando o tipo não exportado
`hostProcBaseline`. As validações das entregas 024 a 034 registram `golangci-lint` com `0 issues`,
e a `v0.1.0` foi publicada com o pipeline de release executando `make check`.

**Reproduction** (2026-12-10, macOS 27.2.1 arm64, Go 1.27.5, `golangci-lint` 2.15.0 instalado com
`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`, checkouts limpos em
`git worktree`):

| Commit | Result |
|---|---|
| `7b1abc0` (introduz a função) | 1 apontamento `unexported-return` |
| `73f31c0` | 1 apontamento `unexported-return` |
| `v0.1.0` | 1 apontamento `unexported-return` |

**Conclusion**: o apontamento não é uma regressão de código nem específico do macOS: aparece no
commit que introduziu a função. A diferença está entre o ambiente em que ele foi reproduzido e o
ambiente das validações anteriores (Linux AMD64 e o runner do pipeline).

**Not determined**: a causa dessa diferença não foi identificada. O `gh` não está autenticado neste
computador, então não foi possível consultar o histórico do pipeline. Hipóteses não verificadas:
diferença entre o binário oficial da release e o instalado com `go install`; versão diferente do
`golangci-lint` usada nas validações locais anteriores (o `CONTRIBUTING.md` aceita "ou compatível").

**Follow-up**: na máquina Linux, executar `golangci-lint version` e `make lint` na `v0.1.0` e
comparar; registrar o resultado aqui. Enquanto isso, o `make lint` aprovado nesta entrega vale para
o código corrigido (função não exportada).

**Fix**: `computeInstanceHostConsumption` agora é não exportada (T003); `golangci-lint` sem
apontamentos em `internal/inventory`.
