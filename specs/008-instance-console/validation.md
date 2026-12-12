# Validation: Instance Console

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Conectar ao `serial.sock` real de VM Alpine, receber `login:`, desconectar com `Ctrl+]` e manter a VM em execução | `TestIntegrationConsoleInteractive` (`LIMA_DESKTOP_IT_LIFECYCLE=1`) com `-race` | Aprovado no Lima 2.0.0 e 2.3.0 |
| Instância desligada não expõe `serial.sock` e falha em `ValidateSerialSocket` | `TestIntegrationConsoleStoppedHasNoSocket` | Aprovado no Lima 2.0.0 e 2.3.0 |
| Rejeitar caminhos relativos, arquivos comuns e symlinks; ponte bidirecional e `Ctrl+]` | `TestValidateSerialSocket`, `TestRunSerialConsoleDetachesOnCtrlBracket`, `TestRunSerialConsoleEndsWhenPeerCloses` | Aprovado com `-race` |
| Disponibilidade (`Running`, `Start` ativo com socket, `Stopped`, não QEMU, sem socket) e revalidação | `TestConsoleAvailability`, `TestTrackerConsole` | Aprovado com `-race` |
| Botão **Console**, barra superior somente ícones com cores semânticas (contraste WCAG em Light/Dark), barra inferior com **Shell**, **Console** e **CLI** de largura igual, cópia em **CLI** e falha sugerindo **CLI** | `TestConsoleButtonAndLaunch`, `TestConsoleUnavailableReasons`, `TestConsoleLaunchFailureOffersCLI`, `TestConsoleButtonsFitWindowSizes`, `TestTopActionBarUsesIconsAndFits`, `TestThemeFollowsTheContract`, `TestThemeContrast` e capturas em 800 × 600 e 1024 × 768 | Aprovado com `-race` |

## Quality Gates

`make verify` aprovado: formatação (`gofmt`), `go vet` (incluindo `darwin` e `windows`),
`golangci-lint` sem apontamentos, testes unitários e de UI com `-race` (cobertura de 96,7% em
`internal/ui`, 93,5% em `internal/inventory` e 92,3% em `internal/lima`), integração em Lima
2.0.0 e 2.3.0, `govulncheck` sem vulnerabilidades encontradas e quality gate do SonarQube
aprovado (0 issues abertas, cobertura de código novo > 80%).

## Manual Validation

O responsável testou o console serial e o novo layout das barras na janela real e aprovou a
funcionalidade. A confirmação não detalhou individualmente cada passo do
[`quickstart.md`](quickstart.md).

## Success Criteria

> Rastreamento acrescentado em 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): cada
> critério da [spec.md](spec.md) aponta somente para a evidência já registrada neste arquivo ou em
> [tasks.md](tasks.md). Nenhuma verificação nova foi executada.

| Criterion | Evidence |
|---|---|
| SC-001 | Automated Evidence: `TestIntegrationConsoleInteractive` recebe `login:`, desconecta com `Ctrl+]` e mantém a VM em execução no Lima 2.0.0 e 2.3.0 (tarefas T009 e T013); a ponte bidirecional e o `Ctrl+]` também têm testes unitários (`TestRunSerialConsole…`). Sem evidência registrada específica da restauração do terminal |
| SC-002 | Automated Evidence: `TestIntegrationConsoleStoppedHasNoSocket`, `TestValidateSerialSocket`, `TestConsoleAvailability`, `TestTrackerConsole` e `TestConsoleUnavailableReasons` (tarefas T009 e T010) |
| SC-003 | Sem evidência registrada: a Manual Validation (tarefa T014) não detalha o fechamento do Lima Desktop com o console aberto |
| SC-004 | Automated Evidence: `TestConsoleButtonsFitWindowSizes`, `TestTopActionBarUsesIconsAndFits` e capturas em 800 × 600 e 1024 × 768; Quality Gates: `make verify` aprovado (tarefas T010, T013 e T014) |
