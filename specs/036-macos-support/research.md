# Research: macOS Support

Verificações realizadas em 2026-12-10 em um Mac Apple Silicon (`darwin/arm64`, macOS 27.2.1) com
Go 1.27.5, Lima 2.3.1 (Homebrew), QEMU 11.1.4 e Docker 29.10.1; no repositório (`internal/`,
`cmd/`, `scripts/`, `Makefile`, `.github/workflows/release.yml`); na documentação oficial do Lima
(`docs/config/vmtype/vz`, `docs/dev/internals`, template `default.yaml` instalado) e no código-fonte
do driver `vz` do Lima (`pkg/driver/vz/vz_driver_darwin.go`, `pkg/driver/vz/vm_darwin.go`).

## R1. Baseline on macOS

- **Finding**: `go build ./cmd/lima-desktop` gera um binário `darwin/arm64` que abre e responde a
  `--version`. `make fmt-check`, `make vet`, `make vet-portable` e `make vuln` são aprovados; os
  testes de `internal/ui` são aprovados. `make lint` reprova com 2 apontamentos e `make test` com 4
  testes de `internal/platform`; `make test-integration` recusa hosts que não sejam Linux x86_64
  (`scripts/fetch-lima.sh:20`).
- **Failing tests**: `TestValidateSerialSocket`, `TestRunSerialConsoleDetachesOnCtrlBracket`,
  `TestRunSerialConsoleEndsWhenPeerCloses` (o console está em `console_linux.go`) e
  `TestReadHostSample` (`host_metrics_other.go` não mede nada).
- **Decision**: Tratar cada falha pela causa (R4, R6), sem ignorar testes por plataforma.

## R2. Pre-existing Lint Finding (Out of Original Scope, Required)

- **Finding**: `revive` (`unexported-return`) aponta `ComputeInstanceHostConsumption`, exportada e
  retornando o tipo não exportado `hostProcBaseline`
  (`internal/inventory/monitoring_host_processes.go:64`). O apontamento também ocorre com
  `GOOS=linux` e `golangci-lint` 2.15.0, a versão do pipeline: não é específico do macOS.
- **Decision**: Corrigir nesta entrega, porque FR-014 exige `make lint` aprovado no macOS. A função
  só é usada dentro de `internal/inventory`; a correção preferida é deixá-la não exportada. A
  mudança é necessária para a corretude do gate e é registrada aqui como alteração fora do escopo
  funcional (`AGENTS.md` 4.1).
- **Follow-up**: O fato de o pipeline do Linux ter aprovado a `v0.1.0` com esse código deve ser
  investigado na validação (cache do linter ou diferença de configuração).

## R3. Locating `limactl` When Opened from Finder

- **Finding**: `lima.Locate` usa `LIMACTL` e depois `exec.LookPath("limactl")`. Um aplicativo aberto
  pelo Finder herda o `PATH` do `launchd` (`/usr/bin:/bin:/usr/sbin:/sbin`), sem
  `/opt/homebrew/bin` (Homebrew em Apple Silicon), `/opt/local/bin` (MacPorts) ou
  `/usr/local/bin` (instalação manual do pacote oficial).
- **Decision**: No macOS, quando `LookPath` não encontrar o `limactl`, procurar em uma lista fixa e
  explícita dos diretórios dos métodos oficiais de instalação (`/opt/homebrew/bin`,
  `/usr/local/bin`, `/opt/local/bin`, `~/.nix-profile/bin`, `/run/current-system/sw/bin`), com as
  mesmas validações atuais (caminho absoluto, arquivo regular, permissão de execução). A lista fica
  isolada em `internal/platform` (Princípio VII).
- **Child processes**: Para que o Lima encontre ferramentas instaladas junto com ele (por exemplo,
  `qemu-img` e `qemu-system-aarch64` em instâncias `qemu`), o `PATH` dos processos do Lima recebe o
  diretório do `limactl` encontrado, quando ausente.
- **Alternatives considered**: Ler o `PATH` do shell de login (`$SHELL -l -c 'echo $PATH'`) —
  rejeitado: executa a configuração do shell do usuário e contraria o Princípio I. Exigir `LIMACTL`
  — rejeitado: piora a experiência sem ganho de segurança.

## R4. Serial Console on macOS

- **Finding**: O console embutido (`--serial-console`) usa somente `serial.sock`, `termios` e o dono
  do socket. `golang.org/x/sys/unix` oferece `IoctlGetTermios`/`IoctlSetTermios` no Darwin
  (`TIOCGETA`/`TIOCSETA`), e `syscall.Stat_t` expõe o `Uid` em todo Unix.
- **Lima**: `serial.sock`, `serialp.sock` e `serialv.sock` existem só no QEMU; no `vz` há apenas
  `serialv.log`, sem socket interativo (`docs/dev/internals`). O Lima 2.3.1 local confirma:
  a instância `vz` existente tem `serialv.log` e nenhum socket serial.
- **Decision**: Trocar a restrição `linux` do console por `unix` e manter a regra atual de
  disponibilidade, que já exige `vmType: qemu` (`internal/inventory/availability.go`). O console de
  instâncias `qemu` abre no Terminal (R5). `vz` e `krunkit` mantêm o motivo atual de
  indisponibilidade.
- **Alternatives considered**: Exibir `serialv.log` somente leitura — rejeitado pelo responsável
  (sem complexidade adicional).

## R5. Opening Terminal Sessions Without Shell Interpolation

- **Finding**: O Terminal do macOS não recebe argumentos de comando: `open -a Terminal` só abre
  arquivos, e AppleScript (`do script`) recebe uma linha de shell. Ao abrir um executável, o
  Terminal o executa em uma sessão nova pelo caminho do arquivo.
- **Decision**: Para **Shell** e **Console**, gravar uma requisição em um diretório privado do
  usuário (`0700`, arquivos `0600`, nome aleatório) com o vetor de argumentos já validado, em JSON
  (dado, não código), e um arquivo `.command` cujo único conteúdo é a chamada do próprio
  executável do Lima Desktop com uma flag interna e o caminho da requisição, ambos controlados pela
  aplicação e com aspas seguras. O Lima Desktop, nesse modo, lê a requisição, apaga os dois
  arquivos, valida de novo o vetor e o executa com `syscall.Exec`, sem shell. O arquivo é aberto
  com `open -a Terminal`.
- **Environment**: O Terminal inicia a sessão pelo `launchd`, então não herda o ambiente da aplicação
  (verificado no Mac em 2026-12-10). A requisição leva somente `LIMA_HOME`, quando absoluto, porque o
  Lima precisa dele para achar as instâncias; nenhuma outra variável é repassada.
- **Verified end to end** (2026-12-10, macOS 27.2.1): uma requisição real com o argumento
  ``web; touch pwned $(id) `id` 'q' "d"`` chegou ao programa como um único argumento literal, o
  arquivo `pwned` não foi criado, `LIMA_HOME` chegou à sessão e os arquivos foram apagados.
- **Rationale**: Nenhuma entrada do usuário (nome da instância, diretório) entra em linha de shell:
  a linha do `.command` só contém caminhos gerados pela aplicação (Princípio I, NON-NEGOTIABLE).
  Mesmo padrão do console serial atual, que já executa o próprio binário com flag interna.
- **Alternatives considered**: AppleScript `do script` com aspas — rejeitado: interpola argumentos
  em shell. Terminal de terceiros (iTerm2) — rejeitado: não nativo.

## R6. Native Host Metrics on macOS

- **Finding**: `golang.org/x/sys/unix` (já em `go.mod`) oferece no Darwin `SysctlUint64`
  (`hw.memsize`, `hw.logicalcpu`), `SysctlKinfoProcSlice` (`kern.proc.all`, com PID, PPID e
  início do processo) e `Statfs`. Uso de CPU do computador, memória disponível, taxas de disco e
  de rede e CPU/memória por processo só são expostos por APIs nativas em C: Mach
  (`host_statistics64`, `host_processor_info`), IOKit (`IOBlockStorageDriver` statistics),
  `getifaddrs` (`if_data`) e `libproc` (`proc_pid_rusage`, `ri_phys_footprint`).
- **Decision**: Implementar as métricas em arquivos `darwin && cgo` de `internal/platform`,
  chamando somente frameworks do sistema (Mach, IOKit, CoreFoundation, `libproc`), com arquivos
  `darwin && !cgo` que retornam estado desconhecido (mantém `make vet-portable`, que verifica o
  Darwin sem cgo). O Fyne já exige cgo no macOS, então o build do aplicativo não muda de
  requisito.
- **Memory measure**: Por processo, `ri_phys_footprint` (o valor do Monitor de Atividade) no lugar do
  PSS do Linux; o rótulo da métrica não muda, e a documentação registra a diferença.
- **PID validation**: A atribuição de processos continua validando os arquivos de PID do Lima
  (`ha.pid`, `vz.pid`, `qemu.pid`, `<driver>.drv.pid`) contra o horário de início do processo lido
  em `kern.proc` (equivalente ao `/proc/<pid>/stat` do Linux), para não atribuir PIDs reutilizados.
- **Implemented with** (verificado no Mac): CPU com `host_statistics(HOST_CPU_LOAD_INFO)`; memória em
  uso com `host_statistics64` como o Monitor de Atividade (app + wired + compressed); rede com a
  tabela de rotas `NET_RT_IFLIST2` (contadores de 64 bits, ao contrário do `getifaddrs`, que dá 32 bits
  e volta a zero após 4 GiB), só nas interfaces `en*`; disco com `IOBlockStorageDriver`, só os de
  interconector físico; processos com `kern.proc.uid` e `proc_pid_rusage`; o identificador do boot é o
  `kern.bootsessionuuid`, que é o que o Lima grava em `boot-session.tmp`. CPU do computador e dos
  processos são comparados em microssegundos.
- **Unavailable**: Métricas sem equivalente nativo ou cuja leitura falha ficam com estado
  desconhecido, exibido como `Not available` (FR-010).
- **Dependencies**: Nenhum módulo novo. Frameworks do sistema não são dependências de terceiros;
  `golang.org/x/sys` passa a ser usado também no Darwin (atualizar `docs/architecture.md`).
- **Alternatives considered**: Executar `vm_stat`, `top`, `iostat`, `netstat` e `ps` e interpretar
  a saída — rejeitado: formato sem contrato estável, mais processos por coleta e parsing frágil.
  Biblioteca externa (`gopsutil`) — rejeitado: dependência nova grande para o que as APIs do
  sistema fazem diretamente (Princípio II).

## R7. Native Display of `vz` Instances

- **Finding**: O driver `vz` do Lima aceita `video.display` igual a `vz`, `default` ou `none`. Com
  `vz` ou `default`, o Lima anexa um dispositivo gráfico e o hostagent abre a janela nativa da VM
  (`RunGUI` → `StartGraphicApplication`, título com o nome da instância). VNC não existe no `vz`.
- **Decision**: Em instâncias `vz`, a opção de tela gráfica de **Edit** grava `video.display: "vz"`
  ou `"none"` com `limactl edit --set` (mesmo caminho da opção VNC atual). **Display** não abre
  programa: com a tela habilitada e a instância ligada, informa que a tela está na janela aberta
  pelo Lima; com a tela desabilitada, fica indisponível com a orientação para habilitá-la em
  **Edit**. As regras ficam em funções puras de `internal/inventory/availability.go`.
- **Read in the Lima source** (branch `master`, 2026-12-10): com a tela habilitada, `limactl start`
  inicia o hostagent com `--run-gui`; o hostagent roda `RunGUI` (`StartGraphicApplication`) na
  thread principal e as demais rotinas em uma goroutine (`pkg/hostagent/hostagent.go`,
  `cmd/limactl/hostagent.go`). Quando a janela fecha, `RunGUI` retorna e `Run` termina.
- **Not verified**: o que acontece com a VM quando a janela é fechada (a VM do `vz` vive dentro do
  processo do hostagent) não está claro no código e exige uma VM real e o clique de fechar a janela.
  Tarefa T028 continua aberta; o resultado vai para este item, para `validation.md` e para as
  limitações conhecidas do `docs/user-guide.md`. A aplicação só reflete o estado observado
  (Princípio V).

## R8. Native VNC Viewer for `qemu` Instances

- **Finding**: O macOS traz o **Compartilhamento de Tela** (`Screen Sharing.app`), que abre URLs
  `vnc://` e arquivos `.vncloc` (plist com a chave `URL`). O Lima grava a senha do VNC em
  `vncpassword`, com permissão restrita ao usuário.
- **Decision**: Gravar um `.vncloc` com `vnc://:<senha>@127.0.0.1:<porta>` em diretório privado
  (`0700`, arquivo `0600`), abri-lo com `open`, e apagá-lo depois da abertura, como o arquivo
  `display.vv` atual do `remote-viewer`. A senha não aparece em argumentos de processo nem em logs.
- **Verified** (2026-12-10, macOS 27.2.1, QEMU 11.1.4): contra um servidor VNC do QEMU com senha
  (`-vnc 127.0.0.1:N,password=on`), o Compartilhamento de Tela abriu o `.vncloc` e autenticou: o
  `info vnc` do QEMU listou o cliente (`Auth: vnc`) e a conexão TCP permaneceu estabelecida. Com uma
  senha errada, o QEMU não listou cliente algum e não houve conexão. O código de produção
  (`OpenViewer`) foi exercitado com `Zx9secrT` e com `p@ss:w/%`; as duas autenticaram, então o
  Compartilhamento de Tela decodifica o escape da URL. O conteúdo da janela não foi inspecionado.
- **File lifetime**: `open` retorna antes de o aplicativo ler o arquivo, então o diretório privado é
  removido 30 s depois da abertura; sobras (aplicativo fechado nesse intervalo) são apagadas na
  abertura seguinte quando passam de 10 minutos. Limite: nesse intervalo o arquivo, `0600` em
  diretório `0700`, guarda a senha da sessão, que o Lima também mantém em `vncpassword`.
- **CLI command**: o diálogo **CLI** mostra `open vnc://127.0.0.1:<porta>` no macOS (o Compartilhamento
  de Tela pede a senha, lida do arquivo que o Lima mantém) e `remote-viewer vnc://…` no Linux.
- **Alternatives considered**: Senha na URL passada a `open` — rejeitado: expõe a senha nos
  argumentos do processo. `remote-viewer` via Homebrew — rejeitado: programa de terceiros.

## R9. Keyboard Shortcuts

- **Finding**: Os atalhos usam `fyne.KeyModifierShortcutDefault`, que já vira `Command` no macOS
  (`internal/ui/window.go`); os textos da ajuda e do `docs/user-guide.md` mostram `Ctrl`.
- **Decision**: Gerar o rótulo do modificador pela plataforma em um único ponto da UI e atualizar
  a documentação. `Ctrl+]` do console continua igual, porque é lido pelo console no Terminal.

## R10. Application Bundle

- **Finding**: O macOS exige um `.app` (`Info.plist`, executável em `Contents/MacOS`, ícone `.icns`
  em `Contents/Resources`) para nome, ícone e Dock corretos. `iconutil`, `sips` e `codesign` fazem
  parte do macOS. Em Apple Silicon, todo executável precisa de assinatura, e a assinatura *ad-hoc*
  (`codesign --sign -`) não exige credenciais.
- **Decision**: `scripts/package-macos-app.sh` monta o `.app` a partir do binário de
  `scripts/build-release.sh`, gera o `.icns` a partir de `internal/ui/assets/icon.svg` com
  ferramentas nativas, grava o `Info.plist` (`CFBundleIdentifier`, versão SemVer,
  `LSMinimumSystemVersion`) e assina *ad-hoc*. `scripts/validate-macos-app.sh` confere estrutura,
  arquitetura (`file`), assinatura (`codesign --verify`) e `--version`. Alvos `make package-macos-app`
  e `make validate-macos-app`. O pipeline de release não publica o `.app` (FR-016).
- **Minimum version**: `LSMinimumSystemVersion` 13.5, o mínimo em que o `vz` é o padrão do Lima
  (template `default.yaml`) e acima do mínimo do Go 1.27. A documentação declara a validação no
  macOS 27.
- **Alternatives considered**: `fyne package` — rejeitado: ferramenta nova sem necessidade, já que
  as ferramentas nativas cobrem o empacotamento.
- **To validate**: Gerar `.icns` a partir de SVG com `sips` depende do suporte a SVG do sistema; se
  não houver, a fonte do ícone passa a ser um PNG versionado gerado do SVG.

## R11. Integration Tests and Pipeline on macOS

- **Finding**: Os pacotes oficiais `lima-2.0.0-Darwin-arm64.tar.gz` e
  `lima-2.3.0-Darwin-arm64.tar.gz` existem (HTTP 200) e constam do `SHA256SUMS` de cada release.
  Os testes de integração não ligam VMs; as fixtures usam `vmType: qemu`.
- **Decision**: `scripts/fetch-lima.sh` aceita `Darwin-arm64` com checksums fixados por versão e
  arquitetura. As fixtures passam a usar o driver padrão do computador, para não depender de QEMU
  no macOS; onde o teste exige `qemu` (console), ele declara o requisito e é ignorado com motivo
  registrado quando o QEMU não existe. O `release.yml` ganha um job em runner macOS Apple Silicon
  que executa `make check` e o empacotamento local, sem publicar; a release só prossegue se ele for
  aprovado.
- **Verified on the Mac** (2026-12-10): `make test-integration` passa com Lima `2.0.0` e `2.3.0`
  (Darwin arm64) com e sem QEMU no `PATH`. Três causas, todas de suposição de Linux nos testes,
  apareceram e foram tratadas: o caminho do socket Unix (`/var/folders/…/T` já gasta metade dos 104
  caracteres, então o `LIMA_HOME` dos testes fica em `/tmp`); `/tmp` e `/var` são links, e o Lima
  informa o caminho resolvido; e um teste de criação com arquitetura `x86_64`, cujo guest agent não
  vem no pacote do macOS (o teste usa a arquitetura do computador). Os modelos oferecidos incluem
  `macos` no Mac, porque o Lima executa convidados macOS ali.
- **Limit**: Runners macOS Apple Silicon hospedados pelo GitHub não oferecem virtualização
  aninhada; por isso os testes que ligariam VMs continuam fora do pipeline, como no Linux.

## R12. SonarQube on macOS

- **Finding**: `make sonar` executa o scanner em Docker com `--network host`; no Docker Desktop para
  macOS, `localhost` dentro do contêiner não é o Mac. O SonarQube local do responsável responde em
  `http://localhost:9000` (versão 26.10) e ainda não tem o projeto `lima-desktop`.
- **Decision**: No macOS, o `Makefile` usa `http://host.docker.internal:9000` como padrão de
  `SONAR_HOST_URL` dentro do contêiner, mantendo o comportamento atual no Linux. A criação do
  projeto e do token no SonarQube local é passo manual do contribuidor, documentado no
  `CONTRIBUTING.md`; tokens nunca são versionados.

## R13. Pillar Conflicts

- **Security × Simplicity** (R5): a requisição em arquivo privado é mais complexa que AppleScript,
  mas é a única forma encontrada de abrir o Terminal sem interpolar entradas do usuário em shell;
  prevalece a segurança.
- **Simplicity × Robustness** (R6): cgo acrescenta código nativo, mas evita interpretar a saída de
  ferramentas sem contrato estável; prevalece a robustez, sem dependência nova.
