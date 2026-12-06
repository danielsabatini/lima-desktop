# Instance Creation Learning Notes

Conceitos de Go e do Fyne usados na funcionalidade
[004-instance-creation](../../specs/004-instance-creation/spec.md), com o local no código e a
documentação oficial.

## Commands and Data

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Closure | Uma função criada dentro de outra guarda os dados escolhidos e é executada depois | `Window.createInstance` | [Function literals](https://go.dev/ref/spec#Function_literals) |
| Limited concurrency | Um canal com 8 vagas limita quantas consultas rodam ao mesmo tempo | `Client.runnable` | [Effective Go: channels](https://go.dev/doc/effective_go#channels) |
| `sync.WaitGroup.Go` | Inicia uma goroutine e permite esperar por todas | `Client.runnable` | [WaitGroup](https://pkg.go.dev/sync#WaitGroup.Go) |
| Writing by index | Cada goroutine grava em sua própria posição, sem precisar de trava | `Client.runnable` | [Go memory model](https://go.dev/ref/mem) |
| Allow list | Nomes são aceitos somente se casam com um padrão, em vez de bloquear caracteres | `templatePattern` | [regexp](https://pkg.go.dev/regexp) |

## Operating System

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Build constraints | O sufixo `_linux.go` e `//go:build !linux` escolhem o arquivo de cada sistema | `internal/platform/resources_*.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| `comma ok` | O segundo retorno diz se o valor é conhecido | `HostMemory`, `FreeSpace` | [Effective Go: multiple returns](https://go.dev/doc/effective_go#multiple-returns) |
| System call | `syscall.Statfs` pergunta ao sistema o espaço livre | `FreeSpace` | [syscall](https://pkg.go.dev/syscall) |

## Interface and Tests

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Embedding | Um tipo que contém um widget ganha seus métodos e pode trocar o tratamento de teclas | `keyCheck`, `keySelect` | [Effective Go: embedding](https://go.dev/doc/effective_go#embedding) |
| Variadic parameter | `onClose ...func()` aceita nenhuma ou várias funções sem mudar as chamadas antigas | `showDialog` | [Variadic functions](https://go.dev/ref/spec#Passing_arguments_to_..._parameters) |
| Stale results | A resposta que chega depois de o diálogo fechar é descartada | `createDialog.load` | [Fyne goroutines](https://docs.fyne.io/architecture/goroutines/) |
| Integration tests | Um erro no filtro de modelos só apareceu com o `limactl` real: a resposta simulada supunha o formato errado | `create_integration_test.go` | [testing](https://pkg.go.dev/testing) |

## Progress

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `io.ReaderAt` | Ler por posição não move o ponto em que o outro processo escreve | `follow` | [io.ReaderAt](https://pkg.go.dev/io#ReaderAt) |
| `select` and `time.Ticker` | A goroutine acorda em intervalos ou quando é avisada para terminar | `follow` | [Ticker](https://pkg.go.dev/time#Ticker) |
| Closing a channel | `close(done)` avisa a goroutine, e `<-stopped` espera por ela | `follow` | [Go concurrency patterns](https://go.dev/blog/pipelines) |
| Copy on write | A lista de etapas é copiada antes de mudar, pois outras cópias da operação a leem | `Tracker.report` | [slices.Clone](https://pkg.go.dev/slices#Clone) |
| Tolerant parsing | Uma mensagem desconhecida só deixa de aparecer, sem afetar a operação | `progressReader` | [regexp](https://pkg.go.dev/regexp) |

## Protection

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Embedded files | `//go:embed` coloca o desenho dentro do programa | `internal/ui/protection.go` | [embed](https://pkg.go.dev/embed) |
| Themed resource | O ícone assume a cor do tema claro ou escuro | `protectionIcon` | [theme](https://pkg.go.dev/fyne.io/fyne/v2/theme#NewThemedResource) |
| Responsive layout | Um layout próprio decide entre texto e ícone conforme a largura | `actionsRow` | [Custom layout](https://docs.fyne.io/extend/custom-layout/) |

## Instance Information

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Border layout | O topo ocupa só o que precisa, e o centro fica com o resto, sem empurrar o que está acima | `newDetailsView` | [Border](https://docs.fyne.io/container/border/) |
| Zero value and flag | `MountsKnown` distingue uma lista vazia de uma informação ausente | `Instance.MountsKnown` | [Zero value](https://go.dev/ref/spec#The_zero_value) |
| Anonymous struct slice | Os campos de cada pasta são decodificados sem criar um tipo à parte | `listEntry.Config.Mounts` | [encoding/json](https://pkg.go.dev/encoding/json) |
