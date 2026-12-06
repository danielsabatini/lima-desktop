# Clone with Additional Disks Learning Notes

Conceitos usados na [021](../../specs/021-clone-with-disks/spec.md).

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Scoped filesystem access | A imagem é inspecionada a partir do diretório de discos do Lima; links nos caminhos dos discos são recusados | `checkDiskSource` em `internal/lima/clone_disks.go` | [os.Root](https://pkg.go.dev/os#Root) |
| Fixed-size reads | A leitura dos primeiros bytes do QCOW2 detecta dependências externas sem carregar a imagem | `checkIndependentImage` em `internal/lima/clone_disks.go` | [io.ReadFull](https://pkg.go.dev/io#ReadFull) |
| Reservations | O rastreador reserva os nomes dos discos de origem e destino durante o clone | `diskConflict` em `internal/inventory/operations.go` | [sync.Mutex](https://pkg.go.dev/sync#Mutex) |
