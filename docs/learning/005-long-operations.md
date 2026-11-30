# Long Operations Learning Notes

Conceitos de Go usados na funcionalidade
[005-long-operations](../../specs/005-long-operations/spec.md), com o local no código e a
documentação oficial.

## Streams and Concurrency

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `io.Writer` adapter | `lineWriter` implementa `Write` para receber os bytes do `exec.Cmd` em tempo real e dividi-los em linhas | `internal/lima/runner.go` | [io.Writer](https://pkg.go.dev/io#Writer) |
| Context cancellation | Um `context.WithCancel` filho encerra o `limactl watch` ao trocar de ambiente ou fechar a janela | `Window.startWatch` | [context](https://pkg.go.dev/context) |
| `time.NewTimer` | Pausa cancelável antes de reiniciar um comando que saiu | `sleepContext` | [Timer](https://pkg.go.dev/time#NewTimer) |

## State and Identity

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Keying by ID | Guardar operações pelo número único evita colisão quando um `Stop` corre ao lado de um `Start` | `Tracker.operations` | [Go maps in action](https://go.dev/blog/maps) |
| State machine | A fase da instância muda apenas pelas transições esperadas, ignorando eventos extras como portas | `Phases.Apply` | [RFC / State](https://pkg.go.dev/slices) |
| Debouncing observations | Exigir duas leituras concordantes evita criar operações falsas quando o histórico chega junto | `Tracker.detectExternal` | — |
