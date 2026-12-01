# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Complementa [008](../../008-instance-console/contracts/ui.md). Textos da interface em inglês.

## Details Frame

Ordem das linhas no quadro de detalhes (valores em 12 pt, 2 pt menores que o texto padrão, para
caber nas três colunas sem truncar em 800 × 600):

> A [funcionalidade 010](../../010-top-bar-and-help/contracts/ui.md) exibe os valores desses
> campos em negrito (12 pt).

1. `Guest OS` | `Architecture` | `Virtualization driver` (três colunas alinhadas aos cartões e botões)
2. `Guest user` | `SSH (Lima key)` / `SSH (Lima + ~/.ssh)` | `Deletion protection` (três colunas)
3. `Directory`
4. Barra de acesso e CLI: **Shell**, **Console**, **CLI** (três colunas alinhadas acima)

Formatação dos novos campos:

- **Guest user**: valor de `Access.User`, ou `"Not available"` se vazio.
- **SSH**:
  - Legenda: `"SSH"` quando `!Access.Known`; `"SSH (Lima key)"` quando `!Access.LoadDotSSHPubKeys`;
    `"SSH (Lima + ~/.ssh)"` quando `Access.LoadDotSSHPubKeys` for verdadeiro.
  - Valor: `"Not available"` quando `!Access.Known`; `"<SSHAddress>:<SSHLocalPort>"` quando
    `State == Running`, `SSHAddress != ""` e `SSHLocalPort > 0`; `"Not running"` quando desligada.

## CLI Dialog

`CLI commands for <name>` acrescenta a seção **SSH** com o comando:

```text
ssh -F <sshConfigFile> <hostname>
```

Com botão **Copy**, exibida apenas quando `lima.SSHCommand(instance)` confirmar que
`SSHConfigFile` e `Hostname` são seguros para shell.

## Instance Information

Na seção `Good to know`, para instâncias com `VMType == "qemu"`, incluir:

```text
• Lima uses SSH keys by default. To log in through Console, set a password in Shell first.
```
