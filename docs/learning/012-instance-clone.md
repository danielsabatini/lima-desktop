# Instance Clone Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[012-instance-clone](../../specs/012-instance-clone/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Walking a directory tree | `filepath.WalkDir` percorre a árvore chamando uma função por entrada; devolver um erro interrompe a varredura. `DirEntry.Info` usa `Lstat`, então links simbólicos não são seguidos | `DirSize` (`internal/platform/size.go`) | [filepath.WalkDir](https://pkg.go.dev/path/filepath#WalkDir) |
| Generic comparison of pointers | `samePointed[T comparable]` compara dois ponteiros opcionais de qualquer tipo comparável, tratando `nil` como "desconhecido" | `internal/inventory/cloning.go` | [Type parameters](https://go.dev/ref/spec#Type_parameter_declarations) |
| Reserving a second name | A cópia aparece na listagem antes de ficar pronta; `otherActiveAction` considera `TargetName` para desabilitar suas ações até o fim | `internal/inventory/operations.go` | [Mutex](https://pkg.go.dev/sync#Mutex) |
| Function field injection | A interface não importa `platform`: recebe `DirSize` como função em `Services`, ligada em `main`, e os testes entregam um mapa | `internal/ui/app.go`, `cmd/lima-desktop/main.go` | [Function types](https://go.dev/ref/spec#Function_types) |
| Blocking work off the UI goroutine | Medir o disco pode demorar; `Window.run` mede em segundo plano e só aplica o aviso se o mesmo diálogo continua aberto | `measure` (`internal/ui/clone_dialog.go`) | [Fyne goroutines](https://docs.fyne.io/started/goroutines) |
| Chaining follow-up operations | `followUps` guarda por nome o que fazer depois; o `Start` só é pedido quando o `Clone` termina com sucesso | `continueCreation` (`internal/ui/create_dialog.go`) | [Maps](https://go.dev/blog/maps) |
| Embedding a file in the binary | `//go:embed` com `_ "embed"` coloca o conteúdo de um arquivo numa variável `string` na compilação; o script fica legível e o binário não depende de arquivos externos | `resetScript` (`internal/lima/clone.go`) | [embed](https://pkg.go.dev/embed) |
| JSON without HTML escaping | `json.Marshal` troca `<`, `>` e `&` por `\u00XX`; um `Encoder` com `SetEscapeHTML(false)` os mantém, e o comando exibido continua legível | `resetExpression` (`internal/lima/clone.go`) | [Encoder.SetEscapeHTML](https://pkg.go.dev/encoding/json#Encoder.SetEscapeHTML) |
| Random identifiers | `crypto/rand.Read` preenche bytes aleatórios e, desde o Go 1.24, nunca devolve erro | `newResetToken` (`internal/ui/clone_dialog.go`) | [crypto/rand](https://pkg.go.dev/crypto/rand#Read) |
| Not following links before removing | `os.Lstat` descreve o próprio link; conferir que o caminho é um diretório real evita apagar o arquivo de outra instância | `removePinnedHostKey` (`internal/lima/clone.go`) | [os.Lstat](https://pkg.go.dev/os#Lstat) |
| Scripts merged by the guest | O cloud-init junta os scripts de boot num só: um `exit` herdado interromperia os seguintes, por isso o script roda num subshell `( … )` | `internal/lima/reset-identity.sh` | [POSIX subshell](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html#tag_18_12) |
