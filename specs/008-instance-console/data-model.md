# Data Model: Instance Console

**Feature**: [spec.md](spec.md)

Complementa os modelos da [001](../001-instance-manager/data-model.md) e da
[007](../007-instance-shell/data-model.md). Nenhum dado é persistido em disco.

## Instance (extension)

| Field | Type | Meaning | Rule |
|---|---|---|---|
| `Instance.SerialConsole` | `bool` | Indica se `serial.sock` válido está presente no diretório da instância QEMU | Calculado na observação (`lima.Client.List`) via `platform.HasSerialSocket(Dir)` somente quando `VMType == "qemu"` e `Dir != ""` |

## ConsoleRequest

| Field | Type | Meaning | Rule |
|---|---|---|---|
| `ConsoleRequest.Name` | `string` | Nome da instância alvo | MUST satisfazer `lima.ValidateName` |
| `ConsoleRequest.Dir` | `string` | Diretório da instância informado pelo Lima | MUST ser caminho absoluto com `filepath.Base(Dir) == Name` e conter `serial.sock` válido |
| `ConsoleRequest.Executable` | `string` | Caminho absoluto do próprio binário `lima-desktop` | MUST ser caminho absoluto (`filepath.IsAbs`) |

## Operation

O pedido de abertura do console é uma `Operation` com `Action = ActionConsole` (`"Console"`).

| Aspect | Rule |
|---|---|
| Disponibilidade | Ambiente pronto, nome válido, versão atendida, `VMType == "qemu"`, `SerialConsole == true`, `State == Running` ou `activeAction` em `{ActionStart, ActionRestart, ActionStop}`, e nenhuma outra operação ativa incompatível |
| Concorrência | Pode iniciar enquanto `ActionStart`, `ActionRestart` ou `ActionStop` estiver ativa sobre a mesma instância (para diagnosticar boot ou shutdown); não interrompe a operação em curso nem altera o estado da VM |
| Revalidação | Nova listagem antes de lançar o terminal confirma a elegibilidade e a presença do `serial.sock` |
| Conclusão | Encerra em `StateSucceeded` com mensagem `"Terminal launched"` assim que o lançador do terminal iniciar, ou `StateDiscarded`/`StateFailed` em caso de bloqueio ou erro |
