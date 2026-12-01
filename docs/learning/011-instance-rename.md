# Instance Rename Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[011-instance-rename](../../specs/011-instance-rename/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Additive struct extension | Adicionar `NewName string` ao `lima.EditRequest` permite escolher `limactl rename` ou `limactl edit` reutilizando toda a validação de flags | `internal/lima/edit.go` | [Struct types](https://go.dev/ref/spec#Struct_types) |
| Two-name observation confirmation | Em `Rename`, o rastreador confirma na mesma listagem que o nome antigo sumiu (`!oldFound`) e o novo apareceu (`newFound`) com os valores esperados | `confirmObservation` (`internal/inventory/operations.go`) | [Slices package](https://pkg.go.dev/slices) |
| Active target reservation | `hasActive(name)` verifica tanto `InstanceName` quanto `TargetName`, impedindo que outra operação use o nome de destino enquanto um `Rename` está em andamento | `internal/inventory/operations.go` | [Mutex](https://pkg.go.dev/sync#Mutex) |
| Reusing existing validation rules | `CheckEditName` trata nome inalterado ou vazio e delega os demais casos a `CheckName` da criação, mantendo mensagens e regras únicas | `internal/inventory/editing.go` | [Effective Go](https://go.dev/doc/effective_go) |
