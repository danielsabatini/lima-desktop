# Validation: Instance Shell

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Executar `uname`, interromper `sleep` com `Ctrl+C`, sair com `exit` e manter a VM ligada | `TestIntegrationShellInteractive`, PTY real e VMs descartáveis | Passou no Lima 2.0.0 e 2.3.0 |
| Não iniciar VM desligada nem pedir confirmação de início | `TestIntegrationShellDoesNotStart` | Passou no Lima 2.0.0 e 2.3.0 |
| Revalidar o estado e registrar só o lançamento | `TestTrackerShell` | Passou |
| Argumentos separados, terminal ausente ou processo que não inicia | `TestShellRequest`, `TestTerminalSelection`, `TestStartTerminalFailure` | Passou |
| Konsole entrega os argumentos sem separar valores com espaços e fornece terminal para entrada, saída e erro | Sonda com `konsole --separate -e`, em modo offscreen e com configuração temporária | Passou no host de referência |
| O comando continua no Konsole depois que o processo que o abriu termina | Sonda offscreen por `platform.OpenTerminal`; o programa no PTY só escreve o resultado após o processo pai sair | Passou no host de referência |
| Disponibilidade, cópia sem executar, falha com orientação e encaixe dos botões | Testes `TestShell…` no Fyne e capturas em 800 × 600 e 1024 × 768 | Passou com dados e lançador simulados |

O teste interativo usou `LIMA_DESKTOP_IT_LIFECYCLE=1`, o pseudoterminal de `script` (util-linux)
e uma VM Alpine temporária em cada versão. A sonda de Konsole verifica o lançamento e o
pseudoterminal, sem criar uma janela visível. GNOME Terminal e o lançador XDG foram cobertos
no nível dos argumentos, sem execução nativa neste host.

O acesso a convidados Windows não foi validado. A disponibilidade de **Shell** segue as mesmas
regras de estado e de versão mínima declarada pela instância.

## Quality Gates

`make verify` aprovado: formatação, vet, lint sem apontamentos, testes com `-race`, integração
em Lima 2.0.0 e 2.3.0, `govulncheck` sem vulnerabilidades encontradas e quality gate do SonarQube
aprovado.

## Manual Validation

O responsável testou a funcionalidade na janela real e considerou o resultado muito bom.
O retorno não especificou quais cenários do [quickstart](quickstart.md) foram executados.

## Success Criteria

> Rastreamento acrescentado em 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): cada
> critério da [spec.md](spec.md) aponta somente para a evidência já registrada neste arquivo ou em
> [tasks.md](tasks.md). Nenhuma verificação nova foi executada.

| Criterion | Evidence |
|---|---|
| SC-001 | Automated Evidence: `TestIntegrationShellInteractive` (`uname`, `Ctrl+C` em `sleep`, `exit`) aprovado no Lima 2.0.0 e 2.3.0 (tarefa T009) |
| SC-002 | Automated Evidence: `TestIntegrationShellDoesNotStart` (VM desligada) e `TestTrackerShell` (revalidação do estado); disponibilidade nos testes `TestShell…` (tarefa T010). O caso de operação ativa não aparece isolado no registro |
| SC-003 | Automated Evidence: testes `TestShell…` e capturas em 800 × 600 e 1024 × 768, com cópia sem executar (tarefa T010); Manual Validation sem detalhe por cenário |
