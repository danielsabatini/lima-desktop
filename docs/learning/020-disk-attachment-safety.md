# Disk Attachment Safety Learning Notes

Conceitos de Go usados na correção
[020-disk-attachment-safety](../../specs/020-disk-attachment-safety/spec.md), com localização no
código e documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Failing closed on unknown data | Versão ilegível ou discos não informados são tratados como o pior caso | `DiskNameRisky`, `AttachBlock` (`internal/inventory/disks.go`) | [Errors](https://go.dev/blog/error-handling-and-go) |
| Comparing versions | `semver` ordena `2.3.0-beta.0` antes de `2.3.0` | `lima.AtLeast` | [semver](https://pkg.go.dev/golang.org/x/mod/semver) |
| Variadic parameter | `warnings ...string` acrescenta avisos sem mudar as chamadas que não os têm | `instanceNotes` (`internal/ui/instance_notes.go`) | [Variadic functions](https://go.dev/ref/spec#Passing_arguments_to_..._parameters) |
| Ordering concurrent requests | A operação só olha para as de `ID` menor: a primeira vence e não há impasse | `attachedByAnother` (`internal/inventory/operations.go`) | [sync.Mutex](https://pkg.go.dev/sync#Mutex) |
| Copy before append | `slices.Clone` evita que o `append` altere a fatia de quem chamou | `instanceNotes` | [slices.Clone](https://pkg.go.dev/slices#Clone) |
