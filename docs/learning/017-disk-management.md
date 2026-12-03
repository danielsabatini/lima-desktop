# Disk Management Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[017-disk-management](../../specs/017-disk-management/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Zero value as a default | `Operation.Target` vazio vale instância; o método `Type()` devolve `TargetInstance` e o código antigo continua certo sem mudar | `Operation.Type` (`internal/inventory/operations.go`) | [The zero value](https://go.dev/ref/spec#The_zero_value) |
| Same name, different namespace | O rastreador compara o tipo do alvo junto com o nome, então um disco e uma instância de mesmo nome não se bloqueiam | `canStart`, `ActiveDisk` (`internal/inventory/operations.go`) | [Maps](https://go.dev/blog/maps) |
| Pure rules with a view struct | `CheckDiskAction` recebe o disco e um `DiskView` e não faz I/O, então todas as regras de segurança são testadas em tabelas | `internal/inventory/disks.go` | [Table-driven tests](https://go.dev/wiki/TableDrivenTests) |
| Failing safe | Sem a lista de instâncias, `Delete` e `Unlock` são recusados: nada prova que o disco está livre | `deleteReason`, `unlockReason` | [Errors](https://go.dev/blog/error-handling-and-go) |
| Never a partial list | `Disks` devolve todos os discos ou um erro, para que uma leitura quebrada não pareça disco excluído | `Client.Disks` (`internal/lima/disk.go`) | [encoding/json](https://pkg.go.dev/encoding/json) |
| Units in commands | `--size` sem unidade é lido em bytes; o comando sempre leva `GiB` e o tamanho é validado antes | `DiskRequest.validate` | [strconv](https://pkg.go.dev/strconv) |
| Injection-safe expressions | Os nomes de disco entram numa expressão `yq`; só identificadores válidos e sem repetição chegam a ela | `EditRequest.validDiskChanges` (`internal/lima/edit.go`) | [slices.Concat](https://pkg.go.dev/slices#Concat) |
| Changing only the difference | `DiskChanges` compara o desejado com o atual e envia só o que muda, preservando as demais entradas | `internal/inventory/editing.go` | [slices.Contains](https://pkg.go.dev/slices#Contains) |
| Several parts in one stack | `container.NewStack` mostra uma parte por vez (mensagem, falha, detalhes, formulários) sem empilhar diálogos | `showPart` (`internal/ui/disk_dialog.go`) | [Stack layout](https://pkg.go.dev/fyne.io/fyne/v2/container#NewStack) |
| Fixed-width columns | `columnWidths` ganhou a coluna `Type`; um teste confere que as colunas fixas cabem em 800 px | `internal/ui/activity_panel.go` | [fyne.Layout](https://pkg.go.dev/fyne.io/fyne/v2#Layout) |
