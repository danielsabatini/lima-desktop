# Data Model: Instance Editing

**Feature**: [spec.md](spec.md)

Complementa os modelos da [001](../001-instance-manager/data-model.md) e da
[004](../004-instance-creation/data-model.md). Tudo em memória.

## EditRequest

| Field | Description | Rule |
|---|---|---|
| `Name` | Nome da instância | Regra de nomes da 001 |
| `CPUs` | Novo número de CPUs, ou vazio | Inteiro de 1 ao total do computador |
| `MemoryGiB` | Nova memória em GiB, ou vazio | Inteiro de 1 ao total do computador |
| `DiskGiB` | Novo disco em GiB, ou vazio | Inteiro do disco atual (arredondado para cima, mínimo 5) até 100000 |
| `ShareHome` | Novo estado do compartilhamento, ou vazio | Quando verdadeiro, `Home` deve ser absoluto e seguro (`Shareable`) |
| `Home` | Pasta pessoal do usuário | Obrigatória se `ShareHome` for verdadeiro |

Ao menos um campo entre `CPUs`, `MemoryGiB`, `DiskGiB` e `ShareHome` deve estar preenchido.

## Operation

A edição é uma `Operation` com a ação `Edit`.

| Rule | Description |
|---|---|
| Disponibilidade | `Stopped`, ambiente pronto, nome válido, versão atendida e nenhuma operação ativa |
| Revalidação | Nova listagem antes do comando: disponibilidade, tamanho do disco se alterado e montagens observadas se substituídas |
| Confirmação | Nova listagem mostra os recursos e o compartilhamento pedidos |
| Demora | Aviso após 1 minuto (`slowStopThreshold`), como ações locais |
