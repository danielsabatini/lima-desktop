# Data Model: Instance Access Details

**Feature**: [spec.md](spec.md)

Complementa `Instance` em [001](../001-instance-manager/data-model.md). Tudo em memória.

## Access (embedded/field on `Instance`)

| Field | Type | Source in `limactl list --json` | Rule |
|---|---|---|---|
| `Access.User` | `string` | `config.user.name` | Vazio quando não informado pelo Lima; exibido como `"Not available"` |
| `Access.Hostname` | `string` | `hostname` | MUST satisfazer `ValidateName` para compor `SSHCommand` |
| `Access.SSHAddress` | `string` | `sshAddress` | Exibido junto à porta apenas quando `State == Running` e `SSHLocalPort > 0` |
| `Access.SSHLocalPort` | `int` | `sshLocalPort` | `0` quando desligada ou não informado; MUST ser `> 0` e `<= 65535` para exibição |
| `Access.SSHConfigFile` | `string` | `sshConfigFile` | Caminho absoluto sem caracteres de controle (`\r`, `\n`, `\x00`) para compor `SSHCommand` |
| `Access.LoadDotSSHPubKeys` | `bool` | `config.ssh.loadDotSSHPubKeys` | `false` → `"Lima key"`; `true` → `"Lima + ~/.ssh keys"` |
| `Access.Known` | `bool` | Derivado de `config.user.name != ""` ou `config.os != ""` | Distingue instância sem configuração reportada (`"Not available"`) de instância com `LoadDotSSHPubKeys == false` |
