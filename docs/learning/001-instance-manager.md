# Instance Manager Learning Notes

Conceitos de Go usados na funcionalidade [001-instance-manager](../../specs/001-instance-manager/spec.md),
com o local no código e a documentação oficial.

## Modules and Packages

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Module | O `go.mod` declara o nome do projeto, a versão do Go e as dependências; o `go.sum` guarda o checksum de cada uma | `go.mod`, `go.sum` | [Go Modules Reference](https://go.dev/ref/mod) |
| Package | Cada diretório é um pacote; todos os arquivos dele compartilham os mesmos nomes | `internal/platform/` | [How to Write Go Code](https://go.dev/doc/code) |
| `internal/` | Pacotes dentro de `internal/` só podem ser importados por este projeto; o compilador impõe a regra | `internal/` | [Organizing a Go module](https://go.dev/doc/modules/layout) |
| Exported names | Nome com inicial maiúscula é visível fora do pacote (`LogDir`); com minúscula, só dentro (`makeDir`) | `internal/platform/safedir.go` | [A Tour of Go: Exported names](https://go.dev/tour/basics/3) |
| Package comment | Comentário antes de `package` documenta o pacote inteiro | `internal/platform/doc.go` | [Go Doc Comments](https://go.dev/doc/comment) |

## Platform-Specific Code

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| File name suffix | Um arquivo terminado em `_linux.go`, `_darwin.go` ou `_windows.go` só é compilado nesse sistema | `paths_linux.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| `//go:build` | Condição explícita de compilação. O sufixo `_unix` **não** é automático; por isso esses arquivos têm `//go:build unix` | `safedir_unix.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| Cross-compilation check | `GOOS=windows go vet` analisa o código de outro sistema sem sair do Linux; não executa nada | `Makefile` (`vet-portable`) | [go command](https://pkg.go.dev/cmd/go) |

## Errors

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Errors as values | Funções devolvem o erro como último valor; quem chama decide o que fazer | `EnsurePrivateDir` | [Error handling and Go](https://go.dev/blog/error-handling-and-go) |
| Sentinel error | Uma variável como `ErrUnsafeDir` identifica um tipo de falha | `safedir.go` | [Working with Errors](https://go.dev/blog/go1.13-errors) |
| Wrapping with `%w` | `fmt.Errorf("...: %w", err)` acrescenta contexto sem perder o erro original | `safedir.go` | [Working with Errors](https://go.dev/blog/go1.13-errors) |
| `errors.Is` | Pergunta se um erro é, ou envolve, outro; não compare com `==` | `safedir_unix_test.go` | [errors](https://pkg.go.dev/errors) |
| `errors.Join` | Reúne duas falhas em um único erro | `makeDir` | [errors.Join](https://pkg.go.dev/errors#Join) |

## Language Features

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Multiple return values | `(binary string, ok bool)` devolve o resultado e se ele é válido | `QEMUBinary` | [Effective Go](https://go.dev/doc/effective_go#multiple-returns) |
| Comma-ok idiom | `arch, ok := mapa[chave]` informa se a chave existe | `driver.go` | [Maps](https://go.dev/doc/effective_go#maps) |
| Type assertion | `info.Sys().(*syscall.Stat_t)` obtém o tipo concreto por trás de um valor genérico | `safedir_unix.go` | [Type assertions](https://go.dev/ref/spec#Type_assertions) |
| Functions as parameters | `QEMUBinary` recebe `getenv`; em produção é `os.Getenv`, no teste é uma função falsa | `driver.go` | [Function types](https://go.dev/ref/spec#Function_types) |
| File permissions | `0o700` é um número octal; `&0o022` isola os bits de escrita de grupo e outros | `checkOwnerAndMode` | [io/fs.FileMode](https://pkg.go.dev/io/fs#FileMode) |

## Testing

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `_test.go` | Arquivos de teste ficam ao lado do código e não entram no binário | `internal/platform/` | [testing](https://pkg.go.dev/testing) |
| Table-driven tests | Uma lista de casos e um único laço que executa todos | `driver_test.go` | [TableDrivenTests](https://go.dev/wiki/TableDrivenTests) |
| `t.Run` | Cada caso vira um subteste com nome próprio na saída | `driver_test.go` | [Subtests](https://go.dev/blog/subtests) |
| `t.TempDir`, `t.Setenv` | Diretório e variável de ambiente temporários, desfeitos ao fim do teste | `paths_linux_test.go` | [testing.T](https://pkg.go.dev/testing#T) |
| `t.Cleanup` | Registra uma limpeza que roda mesmo se o teste falhar | `procattr_unix_test.go` | [testing.T.Cleanup](https://pkg.go.dev/testing#T.Cleanup) |
| Race detector and coverage | `-race` procura acessos concorrentes inseguros; `-cover` mede as linhas executadas | `Makefile` (`test`) | [Data Race Detector](https://go.dev/doc/articles/race_detector) |

## Running External Programs

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `os/exec` | Executa um programa com argumentos separados, sem shell | `internal/lima/runner.go` | [os/exec](https://pkg.go.dev/os/exec) |
| `context.Context` | Carrega prazo e cancelamento; `context.WithoutCancel` ignora o cancelamento | `runAttached`, `runDetached` | [context](https://pkg.go.dev/context) |
| `defer` | Agenda uma chamada para quando a função terminar, mesmo em caso de erro | `runDetached` | [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover) |
| Named return values | `(result Result, err error)` dá nome aos retornos | `runDetached` | [Named results](https://go.dev/doc/effective_go#named-results) |
| `io.Writer` | Qualquer tipo com o método `Write` pode receber a saída de um processo | `cappedBuffer`, `tailBuffer` | [io.Writer](https://pkg.go.dev/io#Writer) |
| `SIGPIPE` | Escrever em um pipe de stdout ou stderr sem leitor encerra o processo | `runDetached` | [os/signal](https://pkg.go.dev/os/signal#hdr-SIGPIPE) |

## Interfaces and Types

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Interface | Descreve um comportamento; `Runner` permite testar sem o Lima instalado | `runner.go` | [Interfaces](https://go.dev/doc/effective_go#interfaces) |
| Methods and receivers | `func (e *Error) Error() string` liga uma função a um tipo | `errors.go` | [Methods](https://go.dev/tour/methods/1) |
| Custom error types | Um tipo com `Error()` é um erro; `errors.As` recupera os campos | `errors.go`, `ExitError` | [Working with Errors](https://go.dev/blog/go1.13-errors) |
| Struct tags | `json:"level"` liga um campo ao nome usado no JSON | `stderr.go` | [encoding/json](https://pkg.go.dev/encoding/json#Unmarshal) |
| Closures | Uma função que usa variáveis de fora dela, como `stopReset` | `internal/ui/copy_button.go` | [Closures](https://go.dev/tour/moretypes/25) |

## Concurrency

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `sync.Mutex` | Garante que uma goroutine por vez altere os dados protegidos | `internal/applog/rotate.go` | [sync.Mutex](https://pkg.go.dev/sync#Mutex) |
| `sync.WaitGroup.Go` | Inicia goroutines e espera todas terminarem | `rotate_test.go` | [sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup) |
| `fyne.Do` | Pede à goroutine da interface que execute uma alteração nos widgets | `copy_button.go` | [Using Goroutines](https://docs.fyne.io/started/goroutines/) |

## Text and Testing Techniques

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| `regexp` | Expressões regulares para validar nomes e ocultar dados sensíveis | `names.go`, `redact.go` | [regexp](https://pkg.go.dev/regexp) |
| Iterators | `for line := range bytes.Lines(...)` percorre as linhas | `stderr.go` | [bytes.Lines](https://pkg.go.dev/bytes#Lines) |
| `log/slog` | Log estruturado da biblioteca padrão | `internal/applog/applog.go` | [log/slog](https://pkg.go.dev/log/slog) |
| `TestMain` helper process | O próprio binário de teste finge ser o `limactl` | `runner_test.go` | [testing.Main](https://pkg.go.dev/testing#hdr-Main) |
| Injected dependencies | O teste fornece um agendador falso e não precisa esperar | `copy_button_test.go` | [testing](https://pkg.go.dev/testing) |
| Headless UI tests | `fyne.io/fyne/v2/test` testa widgets sem abrir janela | `internal/ui/` | [Testing Graphical Apps](https://docs.fyne.io/started/testing/) |

## Integration Tests

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Build tag | `//go:build integration` só compila o arquivo com `-tags integration` | `internal/lima/integration_test.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| `t.Skip` | Ignora o teste quando o ambiente não foi preparado | `integrationRunner` | [testing.T.Skip](https://pkg.go.dev/testing#T.Skip) |
| `-count=1` | Desliga o cache de testes, pois o Go não percebe mudanças em programas externos | `Makefile` | [Testing flags](https://pkg.go.dev/cmd/go#hdr-Testing_flags) |
| `map[string]any` | Decodifica um JSON sem definir um tipo antes | `listInstances` | [encoding/json](https://pkg.go.dev/encoding/json#Unmarshal) |

## Environment and Inventory

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Dependency injection with function fields | `Discoverer` recebe funções que acessam o sistema; o teste troca todas | `internal/environment/discovery.go` | [Function types](https://go.dev/ref/spec#Function_types) |
| Method value | `discoverer.Discover` passado como função, já ligado ao valor | `cmd/lima-desktop/main.go` | [Method values](https://go.dev/ref/spec#Method_values) |
| Pointers for optional values | `*int` diferencia "não informado" (`nil`) de zero | `internal/lima/list.go` | [Pointers](https://go.dev/tour/moretypes/1) |
| Slices | `slices.Clone` devolve uma cópia, para ninguém alterar o estado interno | `internal/inventory/store.go` | [slices](https://pkg.go.dev/slices) |
| Sorting | `slices.SortFunc` com `cmp.Or` ordena por mais de um critério | `compareByName` | [cmp.Or](https://pkg.go.dev/cmp#Or) |
| Generics | `pointer[T any]` funciona com qualquer tipo | `inventory_ui_test.go` | [Intro to generics](https://go.dev/doc/tutorial/generics) |

## Graphical Interface

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Struct embedding | `selectableList` contém `widget.List` e herda os métodos, substituindo `TypedKey` | `internal/ui/instance_list.go` | [Embedding](https://go.dev/doc/effective_go#embedding) |
| Custom widget | `widget.BaseWidget` e `CreateRenderer` criam um componente próprio | `instanceRow` | [Writing a Custom Widget](https://docs.fyne.io/extend/custom-widget/) |
| Goroutine lifecycle | `WaitGroup` e `context` garantem que o trabalho termina ao fechar | `internal/ui/window.go` | [Go Concurrency Patterns: Context](https://go.dev/blog/context) |
| Containers and layouts | `Border`, `VBox`, `Stack` e `HSplit` posicionam os componentes | `internal/ui/` | [Containers and Layout](https://docs.fyne.io/explore/layouts/) |

## Operations and Polling

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| State machine | Uma operação passa por estados definidos: `Requested`, `Running`, `Confirming` e um estado final | `internal/inventory/operations.go` | [Go constants](https://go.dev/ref/spec#Constant_declarations) |
| Pure function | `Check` só depende dos argumentos e não faz entrada ou saída, por isso é fácil de testar | `internal/inventory/availability.go` | [Effective Go: Functions](https://go.dev/doc/effective_go#functions) |
| Channels | Um canal entrega os "ticks" do relógio de uma goroutine para outra | `internal/inventory/poller.go` | [Channels](https://go.dev/doc/effective_go#channels) |
| `select` | Espera o primeiro de vários canais; com `default`, não bloqueia | `Poll` | [A Tour of Go: Select](https://go.dev/tour/concurrency/5) |
| `time.Ticker` | Emite um valor em intervalos regulares e deve ser parado com `Stop` | `internal/ui/app.go` | [time.Ticker](https://pkg.go.dev/time#Ticker) |
| `sync.Mutex.TryLock` | Tenta obter o bloqueio sem esperar; usado para pular um ciclo | `internal/ui/window.go` | [Mutex.TryLock](https://pkg.go.dev/sync#Mutex.TryLock) |
| `atomic.Pointer` | Troca um valor entre goroutines com segurança, sem mutex | `Window.polled` | [sync/atomic](https://pkg.go.dev/sync/atomic#Pointer) |
| Lock before callbacks | O mutex é liberado antes de chamar `onChange`, para evitar travamento | `Tracker.update` | [Share by communicating](https://go.dev/doc/effective_go#sharing) |

## Untrusted Text

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Runes | `rune` é um caractere Unicode; cortar por runas não quebra letras acentuadas | `internal/lima/guest.go` | [Strings, bytes, runes](https://go.dev/blog/strings) |
| `unicode.IsPrint` | Remove caracteres de controle de um texto vindo de fora | `sanitize` | [unicode](https://pkg.go.dev/unicode#IsPrint) |
| `atomic.Bool` | `CompareAndSwap` garante uma única rodada de consultas por vez | `Window.askGuests` | [sync/atomic](https://pkg.go.dev/sync/atomic#Bool.CompareAndSwap) |
| Maps | Um mapa guarda, em memória, o sistema de cada instância | `internal/inventory/guests.go` | [Go maps in action](https://go.dev/blog/maps) |

## Embedding

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Embedding | Um tipo inclui outro e herda os métodos dele, sem herança de classes | `confirmEntry`, `keyButton` | [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding) |
| Method override | Um método do tipo externo substitui o do tipo incluído, que ainda pode ser chamado | `keyButton.TypedKey` | [Spec: Selectors](https://go.dev/ref/spec#Selectors) |
| Custom widgets | `ExtendBaseWidget` avisa o Fyne de que o tipo externo é o widget | `newKeyButton` | [Extending widgets](https://docs.fyne.io/extend/extending-widgets/) |

## Local Sockets

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Unix domain socket | Canal entre processos do mesmo computador, identificado por um arquivo, sem rede | `internal/singleinstance` | [net](https://pkg.go.dev/net#ListenUnix) |
| Deadlines | `SetDeadline` impede que uma conexão parada prenda o servidor | `answer` | [net.Conn](https://pkg.go.dev/net#Conn) |
| `io.LimitReader` | Limita quantos bytes são lidos de uma fonte não confiável | `answer` | [io.LimitReader](https://pkg.go.dev/io#LimitReader) |
| `errors.Is` e `errors.As` | Reconhecem a causa de um erro mesmo depois de embrulhado | `notExecuted`, `Acquire` | [Working with errors](https://go.dev/blog/go1.13-errors) |
| Close intercept | A janela pergunta à aplicação antes de fechar | `Window.requestClose` | [fyne.Window](https://pkg.go.dev/fyne.io/fyne/v2#Window) |

