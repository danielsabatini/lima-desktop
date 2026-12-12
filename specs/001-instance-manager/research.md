# Research: Instance Manager

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md) | **Date**: 2026-11-29

Fontes primárias consultadas: documentação oficial do Lima (<https://lima-vm.io/docs/>), código-fonte
oficial do Lima na tag `v2.3.0` (<https://github.com/lima-vm/lima>), saída real do `limactl` 2.3.0
no host de referência, documentação oficial do Fyne (<https://docs.fyne.io/>), notas de release do
Fyne (<https://github.com/fyne-io/fyne/releases>), página oficial de download do QEMU
(<https://www.qemu.org/download/>) e lista oficial de versões do Go (<https://go.dev/dl/>).

## R1. Language, toolchain and GUI toolkit

- **Decision**: Go 1.27 (versão estável mais recente em <https://go.dev/dl/>, `go1.27.4`) e Fyne
  `v2.8.3` (`fyne.io/fyne/v2`, release de 2026-11-27).
- **Rationale**: Exigidos pelo princípio III. O Fyne 2.8 exige Go ≥ 1.22 (`go.mod` da tag
  `v2.8.3`), suporta Linux, macOS e Windows (princípio VII) e, desde a 2.8.0, seleciona Wayland
  automaticamente em runtime. Não usa motor web, o que reduz a superfície de ataque (princípio I).
- **Alternatives considered**: GTK4 via gotk4 (bindings C extensos e API grande; perde em
  simplicidade); Gio (modo imediato de baixo nível; difícil para iniciantes em Go); Wails, Tauri e
  Electron (motor web; vetados pelo princípio III).
- **Consequência**: O build exige CGO, um compilador C e os headers gráficos do sistema
  (documentação "Getting Started" do Fyne). O binário final não exige dependências de
  desenvolvimento no host do usuário.

## R2. Concurrency model of the GUI

- **Decision**: Toda atualização de widgets feita a partir de goroutines próprias MUST passar por
  `fyne.Do`. Callbacks de eventos do Fyne já executam na goroutine da interface.
- **Rationale**: Desde o Fyne 2.6.0, todos os eventos e callbacks ocorrem na mesma goroutine, e
  chamadas à API do Fyne a partir de outras goroutines devem usar `fyne.Do` (documentação "Using
  Goroutines"). O Fyne 2.8.0 emite aviso na inicialização para apps que não migraram.
- **Alternatives considered**: Data binding do Fyne como único mecanismo (insuficiente para
  diálogos e estados compostos; pode ser usado pontualmente).

## R3. Integration surface with Lima

- **Decision**: Usar exclusivamente a CLI oficial `limactl`, com estes comandos: `info`, `list
  --json`, `start`, `stop`, `restart` e `delete`, sempre com as flags globais `--tty=false` e
  `--log-format=json`. Detalhes no contrato [contracts/limactl.md](contracts/limactl.md).
- **Rationale**: Princípio IV (CLI oficial e interfaces documentadas). `--tty=false` é a flag
  documentada para automação ("Set to false for automation"); `--yes` está deprecated desde a
  v2.0.0. `--log-format=json` torna as mensagens de erro do `limactl` estruturadas e legíveis
  para diagnóstico (R11).
- **Alternatives considered**: Importar pacotes Go do Lima (`pkg/store`, `pkg/limatype`): vetado,
  pois não têm contrato público de estabilidade (princípio IV); ler arquivos de `${LIMA_HOME}`
  diretamente: vetado, pois a documentação os classifica como "Internal data structure".

## R4. Minimum supported Lima version

- **Decision**: Lima **2.0.0**.
- **Rationale**: Segundo o ciclo de vida oficial, a linha 1.x saiu de suporte em 2026-02-06 e a
  2.x é a única com correções de segurança. Na tag `v2.0.0` existem todos os comandos necessários
  (`cmd/limactl`: `info.go`, `list.go`, `start.go`, `stop.go`, `restart.go`, `delete.go`,
  `protect.go`), o campo `Protected` no modelo de instância e o campo `limaHome` em `info`.
- **Version parsing**: A versão de `info.version` é comparada como SemVer (R15). Pré-releases da
  2.0.0 (por exemplo, `v2.0.0-rc.1`) são inferiores a 2.0.0 e, portanto, incompatíveis. Builds de
  desenvolvimento (`v2.3.0-12-gabc`) são tratados como pré-release da versão base. Uma versão que
  não seja SemVer válida torna o ambiente `LimaIncompatible`, com a mensagem "Unrecognized Lima
  version" (pilar 1: na dúvida, não operar).
- **Alternatives considered**: 2.1.0 (introduz `limactl watch`, adicionado em 2026-01-19), rejeitada
  porque `watch` não é necessário nesta funcionalidade (R6); 1.x, rejeitada por estar sem suporte.

## R5. Data decoding and sensitive information

- **Decision**: Decodificar a saída JSON do `limactl` em structs que declaram **somente** os campos
  usados pela aplicação. De `list --json`: `name`, `status`, `dir`, `vmType`, `arch`, `cpus`,
  `memory`, `disk`, `protected`, `message`, `errors` e `config.minimumLimaVersion`. De `info`:
  `version`, `limaHome`, `vmTypes`, `hostOS` e `hostArch`. Campos numéricos usam ponteiros para
  distinguir "ausente" de zero (FR-015).
- **Rationale**: `encoding/json` ignora campos não declarados; assim, provisionamento, parâmetros,
  imagens, `identityFile`, portas SSH e demais dados sensíveis nunca entram na memória da aplicação
  como dado utilizável (FR-037, princípio I). A saída real do 2.3.0 confirma que `list --json`
  inclui a configuração completa e que `info` inclui `identityFile`.
- **Size limits**: Leituras de processos são limitadas: stdout de `list` até 16 MiB, stdout de
  `info` até 1 MiB e stderr até 1 MiB (mantidas as últimas linhas). Saída acima do limite torna a
  chamada uma falha, com erro estruturado (princípio V), e o processo é encerrado. Para cerca de 20
  instâncias, a saída real do 2.3.0 fica bem abaixo desses limites.
- **Alternatives considered**: Decodificar em `map[string]any` e filtrar depois (permite vazamento
  por engano); formato `--format` com template Go (mais frágil e menos testável).

## R6. Detection of external changes (SC-006: up to 5 seconds)

- **Decision**: Polling de `limactl list --json` a cada **2 segundos** enquanto a janela estiver
  aberta, com no máximo uma execução em andamento por vez (um ciclo é pulado se o anterior ainda
  não terminou) e timeout de 15 segundos por execução. A atualização manual dispara um ciclo
  imediato.
- **Ordering**: Cada listagem recebe um número de sequência crescente no momento em que é iniciada.
  Um resultado só é aplicado se sua sequência for maior que a do último resultado aplicado; caso
  contrário, é descartado como obsoleto (princípio V). Ao término do `limactl` de uma operação, a
  aplicação registra a maior sequência já atribuída; a confirmação (R12) só considera listagens com
  sequência maior que esse valor, ou seja, iniciadas depois do término.
- **Staleness indicator**: Se não houver listagem bem-sucedida aplicada nos últimos 10 segundos, o
  inventário é marcado como desatualizado ("Outdated") até a próxima listagem bem-sucedida.
- **Observation failure**: Uma listagem com falha (código ≠ 0, timeout ou JSON inválido) **não**
  remove instâncias: o último inventário aplicado é mantido e marcado como desatualizado, e a
  presença de cada instância passa a "unknown" até a próxima listagem bem-sucedida (princípio V,
  FR-020). Somente uma listagem bem-sucedida pode declarar uma instância ausente.
- **Timeout**: 15 segundos por listagem. No host de referência, `list --json` termina em menos de
  1 segundo; o timeout dá margem a hosts carregados sem deixar a interface sem informação por
  tempo indefinido. Após o timeout, a listagem é uma falha de observação.
- **SC-006**: A meta de 5 segundos vale em condições normais de carga, como a spec declara; com o
  host sobrecarregado, o indicador "Outdated" informa o atraso em vez de exibir estado antigo como
  atual.
- **Rationale**: Intervalo de 2 s + duração de uma listagem cabe no limite de 5 s com folga. É a
  solução mais simples e correta (princípio II: corretude antes de desempenho; otimizações só com
  medição). Cobre criação, exclusão, alteração de estado e início automático, porque compara a
  lista completa.
- **Alternatives considered**: `limactl watch --json` (exige Lima ≥ 2.1, mantém um subprocesso de
  longa duração e não documenta eventos de exclusão; pode ser adotado no futuro mediante medição);
  observar o sistema de arquivos de `${LIMA_HOME}` (estrutura interna; vetado pelo princípio IV).

## R7. Lifecycle rules confirmed in Lima source (v2.3.0)

- **Decision**: Regras de disponibilidade de ações (detalhadas em [data-model.md](data-model.md)):
  iniciar em `Stopped` ou `Broken`; desligar e reiniciar em `Running`; excluir em `Stopped` e não
  protegida; nenhuma ação em `Installing`, `Uninitialized` ou status desconhecido.
- **Rationale**: Valores de status em `pkg/limatype/lima_instance.go`: `""` (unknown),
  `Uninitialized`, `Installing`, `Broken`, `Stopped`, `Running`. `pkg/instance/stop.go`
  (`StopGracefully`) exige `Running`. `pkg/instance/delete.go` recusa instâncias protegidas e exige
  `Stopped` sem `--force`. `cmd/limactl/start.go` recupera automaticamente estados quebrados por
  encerramento sujo (host agent obsoleto, driver órfão) e trata `Running` como "já em execução".
  `restart` é documentado como "Restart a running instance".
- **Alternatives considered**: Permitir exclusão de `Broken` (exigiria `--force`, fora de escopo).

## R8. Start command creates instances when the name does not exist

- **Decision**: Antes de `start`, revalidar com `list --json` que a instância existe e está em
  estado elegível (FR-026); passar o nome após o separador `--`; validar o nome com a mesma regra
  de identificadores do Lima (R9).
- **Rationale**: `cmd/limactl/start.go` usa `loadOrCreateInstance`: se o nome não existir,
  `limactl start NOME` **cria** uma instância a partir do template padrão. Criar instâncias está
  fora de escopo, e isso consumiria rede e disco sem intenção do usuário. Risco residual: uma
  exclusão externa entre a revalidação e o `start` (janela de milissegundos); aceito e documentado.
- **Alternatives considered**: Nenhuma flag documentada impede a criação implícita.

## R9. Instance name validation and argument injection

- **Decision**: Aceitar como nome somente strings que correspondam à regra de identificadores do
  Lima: alfanuméricos separados por um único `.`, `_` ou `-`, sem separador no início ou no fim, até
  76 caracteres. Todo argumento de nome é passado depois de `--`, via `exec.Command` com argumentos
  separados, sem shell.
- **Rationale**: Princípio I (validação de entrada externa, argumentos explícitos). Origem da regra:
  `pkg/identifiers/validate.go` do Lima, por sua vez derivado do containerd (Apache-2.0). Somente a
  regra é reproduzida, não o código; a origem fica registrada aqui (AGENTS.md 3.5).
- **Alternatives considered**: Confiar no nome vindo do `limactl` (entrada externa; viola o
  princípio I).

## R10. Locating limactl and the Lima data directory

- **Decision**: Usar a variável `LIMACTL` quando definida e absoluta (documentada pelo Lima como
  caminho do binário); caso contrário, `exec.LookPath("limactl")`, que resolve `limactl.exe` no
  Windows. O ambiente do processo é herdado, preservando `LIMA_HOME`. O diretório de dados exibido
  vem de `info.limaHome`.
- **Rationale**: FR-003 (respeitar a configuração do usuário). Distinção das condições de FR-001:
  binário não encontrado → ausente; encontrado, mas falha ao executar `info` (permissão, saída
  inválida, timeout de 15 s) → inacessível; `version` < 2.0.0 → incompatível.
- **Invalid `LIMACTL`**: Se `LIMACTL` estiver definida, mas não for um caminho absoluto para um
  arquivo executável, o ambiente é `LimaInaccessible`, com a orientação "LIMACTL points to an
  invalid path"; não há fallback silencioso para o `PATH` (decisão explícita, pilar 1).
- **Trust assumption**: O `limactl` encontrado é tratado como confiável, porque executa com os
  privilégios do próprio usuário; sua saída, porém, é validada como entrada externa (R5, R9, R22).
- **Re-discovery**: Quando uma listagem falha porque o executável não foi encontrado ou não pôde
  ser executado (Lima removido ou atualizado com a aplicação aberta), a aplicação repete a
  descoberta do ambiente automaticamente. A versão do Lima é relida em toda descoberta.
- **Alternatives considered**: Caminhos fixos (`/usr/local/bin`); vetado pelo FR-003.

## R11. Diagnostics of failed operations

- **Decision**: O diagnóstico de uma falha combina o código de saída, as mensagens de nível
  `warning`, `error` e `fatal` emitidas pelo `limactl` em JSON no stderr (`--log-format=json`) e os
  campos `message` e `errors` de `list --json`. Antes da exibição e do registro em log, o texto
  passa por redação: caminhos sob `${LIMA_HOME}/_config` e o caminho da chave de identidade são
  substituídos por um marcador, o prefixo do diretório home do usuário é substituído por `~`, e o
  diagnóstico é limitado a 50 linhas. A redação cobre também credenciais embutidas em URLs
  (`usuario:senha@`) e atribuições cujo nome contenha `token`, `password`, `secret` ou `api_key`
  (FR-037).
- **Rationale**: FR-042 (interfaces suportadas) e FR-037 (sem informações sensíveis). Os arquivos
  `ha.stderr.log` e `serial.log` são estrutura interna do Lima e não são lidos.
- **Alternatives considered**: `limactl watch --verbose` (exige 2.1); leitura direta de logs
  internos (vetada pelo princípio IV).

## R12. Operation success, timeouts and application shutdown

- **Decision**:
  - Uma operação é **bem-sucedida** quando o `limactl` termina com código 0 **e** o estado
    observado confirma o resultado esperado (FR-029). Após o código 0, a aplicação executa ciclos
    de listagem imediatos até a confirmação, por no máximo 10 segundos; se o estado não for
    confirmado, a operação é exibida como "completed, but Lima reports <estado>".
  - A aplicação não impõe timeout às operações de ciclo de vida; o `limactl start` aplica o seu
    (padrão de 10 minutos, flag `--timeout`).
  - Limiares do aviso de demora (FR-039): iniciar e reiniciar, 3 minutos; desligar e excluir, 1
    minuto. São valores iniciais de UX, não metas de desempenho, e ficam em constantes nomeadas para
    calibração futura com medição.
  - Processos `limactl` de ciclo de vida são iniciados sem cancelamento por contexto e em grupo de
    processos próprio (Unix: `Setpgid`; Windows: `CREATE_NEW_PROCESS_GROUP`), isolado em
    `internal/platform`. Assim, o encerramento da aplicação não envia sinais a eles (FR-047).
- **Output of lifecycle processes**: A saída desses processos vai para arquivos temporários
  privados, e não para pipes. Em Go, escrever em um pipe de stdout ou stderr cujo leitor encerrou
  gera `SIGPIPE` e termina o processo (documentação do pacote `os/signal`), o que interromperia a
  operação quando a aplicação fosse fechada (FR-047). Em Unix os arquivos são removidos logo após a
  criação e permanecem utilizáveis enquanto abertos; no Windows são removidos ao final da operação.
- **Rationale**: Princípio V (sucesso pelo resultado efetivo e pelo estado observado; recuperação
  a partir do Lima). O Go não encerra processos filhos ao sair, desde que nenhum contexto os
  cancele.
- **Alternatives considered**: Timeout próprio da aplicação (contradiz a decisão da spec de não
  falhar apenas pelo tempo).

## R13. Single application instance (FR-057)

- **Decision**: Socket de domínio Unix local, privado ao usuário. Na inicialização, a aplicação
  tenta conectar: se conectar, envia a mensagem `focus`, informa no terminal que a aplicação já está
  aberta e encerra; se a conexão for recusada, remove o socket obsoleto e passa a escutar. Ao
  receber `focus`, a cópia em execução chama `Window.RequestFocus()` (documentado pelo Fyne como
  "attempts to raise and focus") e exibe na própria janela o aviso "Lima Desktop is already
  running", o que cobre o caso em que o compositor recusa o foco. Protocolo em
  [contracts/single-instance.md](contracts/single-instance.md).
- **Locais do socket** (isolados em `internal/platform`): Linux, `$XDG_RUNTIME_DIR/lima-desktop/`
  (fallback: diretório temporário por usuário); macOS, `os.TempDir()` (por usuário); Windows,
  `os.UserCacheDir()/lima-desktop/`. Diretório com permissão `0700`.
- **Filesystem safety**: Em Unix, o diretório do socket é criado com `0700`; se já existir, só é
  usado quando pertence ao usuário corrente, não é link simbólico e não concede escrita a grupo ou
  outros. Caso contrário, a aplicação segue sem instância única e exibe um aviso no Troubleshoot. O
  servidor atende uma conexão por vez e encerra conexões ociosas no prazo de 1 segundo. No Windows,
  o diretório fica no perfil do usuário, cujas ACLs padrão restringem o acesso ao próprio usuário; a
  aplicação não altera ACLs, e a validação dessa plataforma virá com a spec do Windows.
- **Rationale**: O Fyne não oferece instância única. O Go suporta sockets Unix em Linux, macOS e
  Windows 10+. Não é servidor HTTP, banco, mensageria nem daemon (princípio II): o socket só existe
  enquanto a aplicação está aberta, não é acessível pela rede e aceita uma única mensagem fixa,
  validada, com limite de 16 bytes e prazo de 1 segundo (princípio I).
- **Alternatives considered**: Apenas arquivo de lock (não consegue pedir foco à cópia existente);
  D-Bus (só Linux); porta TCP local (exposta a outros usuários do host).

## R14. Application log (FR-043a–c)

- **Decision**: `log/slog` da biblioteca padrão, com `TextHandler`, escrevendo em um writer próprio
  com rotação por tamanho: arquivo atual de até 1 MiB e 2 arquivos anteriores (total ≤ 3 MiB).
  Permissões: arquivo `0600`, diretório `0700`. Locais (em `internal/platform`): Linux,
  `$XDG_STATE_HOME/lima-desktop/` (padrão `~/.local/state/lima-desktop/`); macOS,
  `~/Library/Logs/lima-desktop/`; Windows, `%LocalAppData%\lima-desktop\logs\`. Todo texto vindo do
  `limactl` passa pela redação de R11 antes de ser registrado.
- **Filesystem safety and failure**: As mesmas verificações do diretório do socket (R13) valem
  para o diretório de log. Se o diretório for inseguro ou o arquivo não puder ser criado ou escrito
  (sem permissão, disco cheio), a aplicação continua funcionando, registra no stderr e exibe no
  Troubleshoot o aviso "Log file unavailable", com o motivo.
- **Rationale**: A biblioteca padrão não oferece rotação; um writer de rotação simples tem poucas
  linhas e evita dependência (princípio II). Os locais seguem as convenções de cada sistema.
- **Alternatives considered**: `gopkg.in/natefinch/lumberjack.v2` (dependência externa para
  funcionalidade pequena).

## R15. Version comparison

- **Decision**: `golang.org/x/mod/semver`.
- **Rationale**: As versões do Lima incluem pré-releases (`v2.3.0-rc.0`, `-beta.1`) e builds de
  desenvolvimento; a comparação correta segue o SemVer, que não existe na biblioteca padrão. O
  módulo é mantido pelo projeto Go e não tem dependências transitivas. É a única dependência além
  do Fyne nesta funcionalidade.
- **Alternatives considered**: Parser próprio (risco de erro em pré-releases, contrário a
  "corretude antes de desempenho").

## R16. Guided setup content (FR-005–FR-009)

- **Decision**:
  - **Lima** (Linux): `brew install lima` (Homebrew) e `nix-env -i lima` (Nix), mais o link para
    <https://lima-vm.io/docs/installation/>, que inclui o binário oficial. Os comandos de download
    com `curl | tar` não são exibidos: exigem escrita em `/usr/local` e a página oficial já os
    apresenta com contexto.
  - **QEMU** (driver padrão no Linux): comando por distribuição conforme a página oficial de
    download do QEMU, escolhido a partir de `ID` e `ID_LIKE` de `/etc/os-release` (padrão
    freedesktop): Arch `pacman -S qemu`; Debian/Ubuntu `apt-get install qemu-system`; Fedora
    `dnf install @virtualization`; Gentoo `emerge --ask app-emulation/qemu`; RHEL/CentOS `yum install
    qemu-kvm`; SUSE `zypper install qemu`. Distribuição não identificada: somente o link
    <https://www.qemu.org/download/>.
  - Detecção do QEMU: binário `qemu-system-<arquitetura do host>` (ou o primeiro token da variável
    `QEMU_SYSTEM_<ARCH>`, documentada pelo Lima) e versão de `--version`; aviso abaixo de 6.2.0
    (recomendação oficial do Lima para Linux).
  - **Orientação por condição**:

    | Prerequisite | Condition | Guidance |
    |---|---|---|
    | Lima | Ausente | Comandos Homebrew e Nix, link oficial de instalação |
    | Lima | Inacessível | Motivo (permissão, `LIMACTL` inválida, falha ao executar `info`) e link oficial |
    | Lima | Incompatível | Versão instalada, versão mínima 2.0.0 e link oficial de instalação |
    | QEMU | Ausente | Comando da distribuição e link oficial de download |
    | QEMU | Abaixo do recomendado | Versão detectada, versão recomendada 6.2.0 e link oficial |

  - Comandos que exigem privilégios de administrador (por exemplo, `apt-get`) são exibidos com o
    rótulo "Run in a terminal. Requires administrator privileges."; a aplicação apenas os exibe e
    nunca os executa (FR-009).
  - **Aceleração por hardware (KVM)**: fora desta funcionalidade. A documentação do Lima não trata
    do tema e a página do QEMU não descreve permissões de acesso; fica como candidata à spec
    `002-environment-setup`.
  - macOS e Windows: a estrutura de orientação é por plataforma e isolada; o conteúdo dessas
    plataformas virá com a spec de validação de cada uma.
- **Rationale**: FR-007 exige documentação oficial como fonte única; o host de referência confirma
  QEMU 8.2.2 instalado e `vmTypes: ["qemu"]`.
- **Alternatives considered**: Orientação genérica sem comandos (menos acionável).

## R17. Accessibility and keyboard operation

- **Decision**: Garantir operação completa por teclado (FR-054): navegação por Tab entre áreas,
  setas na lista de instâncias, Enter e Esc nos diálogos e o atalho Ctrl+R para atualizar. O
  suporte a leitor de tela do Fyne **não** é habilitado nesta funcionalidade.
- **Rationale**: Nas notas da v2.8.0, o suporte a acessibilidade do Fyne está "currently off by
  default, use -tags accessibility to test", ou seja, experimental. Habilitá-lo agora prejudicaria a
  robustez (pilar 3). Isso é registrado como limitação conhecida, documentada no `README.md`, a ser
  reavaliada quando o recurso se estabilizar.
- **Contrast and scaling**: Cores, contraste e escala de exibição (inclusive HiDPI e escala
  fracionária) são delegados ao tema padrão do Fyne. A interface usa apenas as cores semânticas do
  tema (sucesso, aviso, erro), sem paleta própria nesta funcionalidade.
- **Alternatives considered**: Compilar com `-tags accessibility` (experimental).

**Tooltips (2026-11-29)**: o Fyne v2.8.3 não oferece tooltips em seus widgets. Em vez de adicionar
uma dependência ou um widget próprio (princípio II), o nome completo aparece no painel de detalhes
e o motivo de uma ação indisponível aparece em texto auxiliar.

**Dialog keys (2026-11-29)**: os diálogos do Fyne v2.8.3 não tratam Esc e Enter. A aplicação trata
essas teclas no canvas enquanto o diálogo está aberto e devolve o foco ao controle que o abriu.

## R18. Testing strategy

- **Decision**:
  - **Unitários** (`go test ./...`, sem Lima instalado): o pacote `internal/lima` define a interface
    `Runner` (executa um comando e devolve stdout, stderr e código de saída), com uma implementação
    real baseada em `os/exec` e um fake nos testes. Fixtures em `internal/lima/testdata/`,
    derivadas da saída real do Lima **2.3.0** e da versão mínima **2.0.0** (binário oficial dos
    GitHub Releases, executado com `LIMA_HOME` temporário), **anonimizadas** (nomes de usuário e
    caminhos pessoais substituídos). As fixtures mitigam o risco de mudança do formato JSON entre
    versões 2.x; uma divergência quebra os testes de contrato. Regras de disponibilidade, operações conflitantes, poller e redação são
    testados com tabelas (table-driven tests). A interface é testada com o pacote
    `fyne.io/fyne/v2/test`, sem exibir janelas.
  - **Integração** (`//go:build integration`): executam o `limactl` real com `LIMA_HOME` apontando
    para um diretório temporário criado pelo teste (isolamento explícito) e **sempre** nas duas
    versões: a mínima suportada (**2.0.0**) e a mais recente validada (**2.3.0**). O
    `scripts/fetch-lima.sh` baixa os arquivos oficiais dos GitHub Releases para `bin/lima/<versão>`
    (ignorado pelo git), com checksum SHA-256 fixado, sem instalar nada no sistema. `make
    test-integration` faz parte do `make check`. Os testes criam uma instância a partir de uma
    imagem local vazia, sem download, e verificam campos consumidos, proteção, recusas de `stop` e
    `delete` e exclusão. Sem `LIMA_DESKTOP_IT_VERSION`, os testes são ignorados, para nunca usar um
    `limactl` por acaso. O teste de ciclo de vida completo, que baixa uma imagem, só roda com
    `LIMA_DESKTOP_IT_LIFECYCLE=1`. Quando uma nova versão do Lima for validada, ela substitui a
    2.3.0 em `LIMA_TEST_VERSIONS` e no script.
  - **Teste de ciclo de vida**: declara a própria imagem (Alpine 3.24, endereço e checksum fixos),
    porque a distribuição 2.0.0 do Lima não traz os modelos de imagem (`templates/_images` vazio).
  - **Diferença observada entre versões**: as mensagens de erro citam nomes com `"nome"` na 2.0.0
    e com crases na 2.3.0; comparações usam apenas o trecho estável.
  - **Race detector**: `go test -race ./...` no Linux AMD64.
- **Rationale**: Princípio VI (lógica do Lima testável sem interface gráfica; testes unitários sem
  Lima real; integração isolada). A interface `Runner` existe por necessidade concreta: permitir
  testes sem Lima.
- **Alternatives considered**: Script falso de `limactl` no `PATH` (lento e dependente de
  plataforma).

## R19. Quality pipeline

- **Decision**:
  - **`make check`** executa, nesta ordem: `gofmt -l` (falha se houver saída), `go vet ./...`,
    `golangci-lint run`, `go test -race -coverprofile=coverage.out ./...`, `make test-integration`
    (R18) e `govulncheck ./...`.
  - **`make sonar`** gera os relatórios (`coverage.out`, `govet-report.out` e
    `golangci-lint-report.xml` com `--output.checkstyle.path`) e executa o scanner oficial
    (imagem `sonarsource/sonar-scanner-cli`) contra o SonarQube do projeto, com
    `SONAR_HOST_URL` (padrão `http://localhost:9000`) e `SONAR_TOKEN` lidos do ambiente, nunca de
    arquivo versionado. O scanner aguarda o resultado do quality gate e falha se ele for reprovado.
  - **`sonar-project.properties`** declara: chave do projeto `lima-desktop`; fontes `.`; testes
    `**/*_test.go`; exclusões `**/testdata/**` e os diretórios que não são código do produto
    (`.specify/`, `.opencode/`, `.workspace/`, `specs/`); `sonar.go.coverage.reportPaths=coverage.out`;
    `sonar.go.govet.reportPaths=govet-report.out`;
    `sonar.go.golangci-lint.reportPaths=golangci-lint-report.xml`. Os relatórios gerados ficam
    fora do controle de versão.
  - **Quality gate**: "Sonar way" (padrão e nativo da instância, verificado em 2026-11-29 na
    versão 26.11.0.134175), aplicado ao código novo. Reprova quando: `new_violations > 0` (zero
    issues novos de qualquer severidade), `new_coverage < 80`, `new_duplicated_lines_density > 3`
    ou `new_security_hotspots_reviewed < 100` (todo security hotspot revisado).
  - **Quality profile de Go**: "Sonar way comprehensive" (23 regras ativas), atribuído ao projeto
    `lima-desktop` no lugar do padrão "Sonar way core" (6 regras). Decisão pelo pilar 1: o perfil
    padrão cobriria pouco além do que o `golangci-lint` já verifica.
  - **Credenciais**: o `make sonar` usa em `SONAR_TOKEN` um **Project Analysis Token** com escopo
    restrito ao projeto `lima-desktop` (somente análise). Tokens de usuário administrador não são
    usados na análise; ficam reservados à administração da instância, como criar o projeto e
    atribuir o perfil (princípio I, menor privilégio).
  - **`.golangci.yml`** (formato `version: "2"`): conjunto `standard` (errcheck, govet,
    ineffassign, staticcheck, unused) mais `gosec` (segurança, pilar 1), `errorlint` (uso correto
    de erros encadeados), `revive` (convenções idiomáticas), `misspell` e `nolintlint` (toda
    supressão exige justificativa); formatadores `gofmt` e `goimports`.
  - **Vulnerabilidades**: o `govulncheck` executa em todo `make check`. Uma vulnerabilidade
    alcançável pelo código bloqueia a integração até a atualização da dependência ou até uma
    avaliação registrada no `research.md` da funcionalidade afetada, aprovada pelo responsável.
  - **Pipeline de qualidade**: para o princípio VI, o pipeline de qualidade é o alvo **`make
    verify`**, que executa `make check` e depois `make sonar`. Ele MUST passar antes de cada
    integração nas branches `dev`, `stg` e `main` (constituição 1.7.0).
  - **Portabilidade**: o `make check` executa também `go vet` com `GOOS=darwin` e `GOOS=windows`
    sobre os pacotes que não usam o Fyne (`internal/lima`, `internal/environment`,
    `internal/inventory`, `internal/platform`, `internal/applog` e `internal/singleinstance`),
    verificando que nenhuma decisão impede a execução nessas plataformas (princípio VII).
  - **Limitação conhecida**: sem repositório remoto, o bloqueio da integração por falha de gate é
    procedimental (execução do `make verify`). Quando o repositório for publicado, as branches
    `dev`, `stg` e `main` MUST ter proteção que exija o CI aprovado.
  - **CI**: `.github/workflows/ci.yml` executa `make check` em `ubuntu-latest`, após instalar as
    dependências de desenvolvimento do Fyne listadas na documentação oficial. O CI roda em pull
    requests e em envios a `dev`, `stg` e `main`. A análise do SonarQube é executada com `make
    sonar` antes dessas integrações, porque o servidor do projeto é self-hosted e não é exposto ao
    CI público.
  - **Supersessão do CI** (nota de 2026-12-11,
    [038](../038-docs-consistency-review/spec.md)): o commit `22df13e` ("ci: remove GitHub Actions
    workflow", 2026-11-30) removeu o `.github/workflows/ci.yml` sem spec. Os gates vigentes são o
    `make verify` local (`CONTRIBUTING.md` e `Makefile`) antes de cada integração e o job de
    validação do `.github/workflows/release.yml`, que executa `make check` nas tags
    ([034](../034-release-management/spec.md)).
- **Rationale**: Princípio VI (lint explícito, SonarQube, cobertura e quality gates) e AGENTS.md
  5.3 (sequência fixa vira script versionado). O SonarQube Community Build suporta Go e importa
  relatórios externos de `go vet`, `golangci-lint` (checkstyle) e `gosec`, além da cobertura do `go
  test` (documentação oficial "External analyzer reports" e "Test coverage parameters"). Um
  servidor self-hosted mantém o código local, sem envio a serviço externo. O `Makefile` é o padrão
  do ecossistema Go e do próprio Lima.
- **Alternatives considered**: SonarQube Cloud (plano OSS gratuito, mas exige repositório público e
  envio do código a serviço externo; pode ser adotado quando o repositório for publicado); script
  shell no lugar do `Makefile` (equivalente; preterido pela convenção); `golangci-lint` com todos os
  linters (`default: all`), rejeitado por gerar ruído sem requisito.

## R20. UX references and Lima Desktop identity

- **Decision**: Docker Desktop, Podman Desktop e Rancher Desktop são **fontes de consulta**, não
  modelos a seguir. Cada decisão de UX abaixo é justificada primeiro por um requisito ou princípio do
  Lima Desktop; a referência externa entra apenas como evidência de que o padrão é familiar ao
  público-alvo (princípios VII e VIII). Nenhum código, asset, ícone, texto ou identidade visual de
  terceiros é reproduzido (princípio VII; AGENTS.md 3.5). O Docker Desktop é proprietário; o Podman
  Desktop e o Rancher Desktop são Apache-2.0.
- **Fontes consultadas**: Docker Docs, "Explore Docker Desktop", "Containers view" e "Troubleshoot
  Docker Desktop" (repositório `docker/docs`); Podman Desktop Docs, "Creating a Podman machine" e
  "Access logs" (repositório `podman-desktop/podman-desktop`, `website/docs`); Rancher Desktop
  Docs, "Troubleshooting" (<https://docs.rancherdesktop.io/ui/troubleshooting>).

### Lima Desktop identity

O que distingue o Lima Desktop e orienta suas decisões próprias:

- **Interface do Lima, não substituto**: o Lima é a fonte da verdade, e a CLI continua sendo um
  caminho de primeira classe (princípio IV).
- **Ensina a CLI em vez de escondê-la**: cada ação mostra o comando `limactl` equivalente, pronto
  para copiar (FR-058). Une a autonomia do usuário (princípio VII) ao propósito de aprendizado do
  projeto.
- **Transparência de estado**: a interface separa visivelmente o que o Lima reporta do que o Lima
  Desktop solicitou (FR-029, princípio V).
- **Máquinas virtuais Linux completas**, não containers: vocabulário e fluxos tratam instâncias e
  seu ciclo de vida, sem conceitos de imagens ou containers.

### Pattern decisions

| Pattern | Lima Desktop justification | Consulted reference | Decision |
|---|---|---|---|
| Comando `limactl` equivalente em cada ação | FR-058; princípio VII (autonomia pela CLI) | Nenhuma: ideia própria | **Adotado** |
| Ações rápidas na linha da lista (Start, Stop, Restart) | Operações mais frequentes (US2) sem abrir detalhes | Docker: quick actions e coluna Actions | **Adotado** |
| Delete na linha da lista | Pilar 1: evitar exclusão acidental | Docker: delete na linha e em massa | **Não adotado**: Delete só no painel de detalhes, com confirmação por nome (FR-032) |
| Status com indicador e texto | Princípio VII: estado nunca comunicado só por cor | Docker e Podman: indicador junto ao nome | **Adotado** |
| Estado do ambiente sempre visível | FR-002, FR-003 | Podman: barra de status; Docker: rodapé | **Adotado** como barra de ambiente |
| Área Troubleshoot com log e diagnóstico | FR-042, FR-043c | Docker: Troubleshoot; Podman: aba Logs; Rancher: Show Logs | **Adotado** |
| Ações em massa e seleção múltipla | Sem requisito; ampliaria regras de conflito (princípio II) | Docker | **Rejeitado** |
| Filtro e busca rápida | Sem requisito para cerca de 20 instâncias | Docker | **Rejeitado** |
| Modo debug | Exige preferência persistida; sem requisito | Rancher | **Rejeitado** nesta funcionalidade |
| Reset do motor e factory reset | O Lima não tem motor global; reset fora de escopo | Docker, Rancher | **Rejeitado** |
| Bandeja, estatísticas ao vivo, atualização automática, login, extensões | Fora de escopo da spec | Docker, Podman, Rancher | **Rejeitado** |

- **Alternatives considered**: Não consultar referências (perderia evidência sobre o que o
  público-alvo já conhece); buscar paridade com essas ferramentas (vetado pelo princípio VII e
  contrário ao princípio II).

## R21. Fyne application identity

- **Decision**: Usar `app.New()` nesta funcionalidade, sem ID de aplicação.
- **Rationale**: O ID do Fyne é necessário para preferências, armazenamento e notificações, que não
  são usados aqui. Definir um ID em DNS reverso exige um domínio ou repositório público, a ser
  decidido na spec de empacotamento e distribuição.
- **Alternatives considered**: Inventar um ID agora (seria uma decisão sem requisito concreto).

## R25. Guest operating system

- **Decision**: Exibir `config.os` de `list --json` (tipo, por exemplo `Linux`) e, para instâncias
  Linux em execução, o `PRETTY_NAME` (ou `NAME` e `VERSION_ID`) do arquivo os-release, obtido com
  `limactl --tty=false --log-format=json shell --start=false --workdir=/ <name> cat /etc/os-release`,
  com timeout de 15 s e limite de 64 KiB.
- **Rules**: consultar somente instâncias `Running`, Linux, com nome válido, compatíveis e sem
  operação ativa; uma consulta por vez; resultado mantido em memória enquanto a instância continuar
  em execução e descartado quando ela deixa esse estado ou recebe uma operação; após falha (por
  exemplo, convidado ainda iniciando), nova tentativa depois de 10 s.
- **Security**: comando fixo e somente de leitura; `--start=false` impede iniciar a instância;
  `--workdir=/` evita depender do diretório do host; a resposta tem caracteres de controle removidos
  e é limitada a 80 caracteres (FR-061).
- **Rationale**: o Lima não informa a distribuição na listagem; o arquivo os-release (padrão
  freedesktop.org) é a fonte do próprio sistema. `limactl shell` é interface documentada
  (princípio IV).
- **Alternatives considered**: deduzir pelo nome do arquivo de imagem (não é contrato e pode estar
  desatualizado; rejeitado); somente o tipo `Linux` (não atende à necessidade).

## R22. External input validation

| Input | Validation | On failure |
|---|---|---|
| Nome de instância (saída do `limactl`) | Regra de identificadores do Lima (R9) | Instância exibida como anômala, sem ações |
| JSON de `info` e `list` | Decodificação tipada só dos campos usados (R5); limites de tamanho (R5) | Falha de descoberta ou de observação, com erro estruturado |
| Versões (`info.version`, `minimumLimaVersion`) | SemVer (R4, R15) | Ambiente incompatível; instância incompatível |
| `LIMACTL` | Caminho absoluto de arquivo executável (R10) | Ambiente inacessível |
| `QEMU_SYSTEM_<ARCH>` | Primeiro token; caminho executável | QEMU tratado como ausente |
| `/etc/os-release` | Somente `ID` e `ID_LIKE`, comparados a uma lista fixa (R16) | Somente o link oficial é exibido |
| stderr do `limactl` | JSON por linha; redação (R11); limite de tamanho (R5) | Tratado como texto, também com redação |
| Mensagem do canal de instância única | Igual a `focus\n`, até 16 bytes, prazo de 1 s (R13) | Conexão fechada e evento registrado |
| os-release do convidado | Somente `PRETTY_NAME`, `NAME` e `VERSION_ID`; sem caracteres de controle; até 80 caracteres; até 64 KiB lidos (R25) | Exibido apenas o tipo do sistema |
| Nome digitado na exclusão | Igualdade exata com o nome validado (FR-032) | Confirmação desabilitada |

## R23. Dependency evaluation

| Dependency | Need | Maintenance | License | Attack surface |
|---|---|---|---|---|
| `fyne.io/fyne/v2` v2.8.3 | Toolkit gráfico exigido pelo princípio III | Release de 2026-11-27; projeto ativo | BSD-3-Clause | Sem rede nesta funcionalidade; CGO para drivers gráficos; dependências transitivas verificadas pelo `govulncheck` e fixadas no `go.sum` |
| `golang.org/x/mod` (`semver`) | Comparação SemVer correta (R15) | Mantido pelo projeto Go | BSD-3-Clause (The Go Authors) | Funções puras, sem I/O |

Ambas as licenças são permissivas e compatíveis com a licença do projeto, Apache-2.0, escolhida
pelo responsável em 2026-11-29 (AGENTS.md 4.15). Nenhum código dessas dependências é copiado para o repositório.

**Transitive updates (2026-11-29)**: o `govulncheck` encontrou quatro vulnerabilidades alcançáveis
em `golang.org/x/image` v0.24.0, exigido pelo Fyne. Conforme R19, o módulo foi atualizado para
v0.48.0. O `golang.org/x/net` foi atualizado de v0.35.0 para v0.63.0, por conter vulnerabilidades
não alcançáveis (pilar 1). `golang.org/x/sys` e `golang.org/x/text` subiram como consequência. Os
quatro módulos são mantidos pelo projeto Go, sob BSD-3-Clause. Após a atualização, o `govulncheck`
não relata vulnerabilidades.

**Transitive module (2026-11-29)**: o pacote de diálogos do Fyne importa
`github.com/FyshOS/fancyfs` v0.0.1, mantido pela organização FyshOS, ligada ao projeto Fyne, e
distribuído sob licença permissiva. É uma dependência transitiva, fixada no `go.sum` e verificada
pelo `govulncheck`.

## R24. Threat model

- **Assets**: máquinas virtuais do usuário, dados de instâncias e credenciais do Lima (chave de
  identidade, configuração SSH), integridade das operações de ciclo de vida.
- **Trust boundary**: a aplicação executa com os privilégios do usuário; o `limactl` é confiável
  (R10), mas sua saída e todo conteúdo de `LIMA_HOME` são entradas externas (R22).
- **Threats considered**:
  - Outro usuário local tentando interagir com o canal de instância única ou ler o log:
    mitigado por diretórios privados, verificação de dono e de links simbólicos (R13, R14).
  - Nome de instância ou saída manipulados para injetar argumentos ou comandos: mitigado por
    validação de nomes, separador `--` e ausência de shell (R8, R9).
  - Vazamento de dados sensíveis pela interface, diagnóstico ou log: mitigado por decodificação
    tipada e redação (R5, R11, FR-037).
  - Exclusão ou criação acidental de instâncias: mitigado por confirmação por nome, revalidação e
    ausência de flags forçadas (R8, FR-032).
  - Vulnerabilidades em dependências: mitigado por `govulncheck` e SonarQube (R19, R23).
  - Convidado comprometido respondendo conteúdo manipulado: mitigado por limite de tamanho,
    remoção de caracteres de controle e uso apenas como texto exibido (R25).
- **Out of scope**: um atacante com os mesmos privilégios do usuário (pode executar o próprio
  `limactl`), comprometimento do sistema operacional e da instalação do Lima.
