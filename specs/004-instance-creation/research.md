# Research: Instance Creation

**Feature**: [spec.md](spec.md)

Verificações em 2026-11-30 com os binários oficiais do Lima 2.0.0 e 2.3.0, em `LIMA_HOME`
temporários.

## R1. Template list

- **Finding**: `limactl info` traz `templates` (`name` e `location`) nas duas versões. Nomes iniciados
  por `_` são internos, e os que contêm `experimental/` são experimentais.
- **Decision** (responsável, 2026-11-30): ler essa lista em segundo plano assim que o ambiente
  estiver pronto, com esses dois filtros, e guardá-la enquanto ele não mudar. Antes, a leitura era
  feita ao abrir a janela de criação, que ficava esperando.
- **Rationale**: Interface estruturada (princípio IV).
- **Alternatives considered**: `limactl create --list-templates` (texto).

## R2. Creation command

- **Decision**: `limactl --tty=false --log-format=json create --name=<name> --cpus=<n> --memory=<n>
  --disk=<n> (--mount-none | --mount-only=<home>) template:<template>`, em processo separado, sem
  prazo, como as demais operações.
- **Finding**: nas duas versões, `--mount-none` remove todos os compartilhamentos do modelo, e
  `--mount-only=<home>` deixa apenas a pasta pessoal, somente leitura. Sem essas opções, um modelo
  pode compartilhar pastas com escrita.
- **Security**: uma das duas opções é sempre usada (FR-007, FR-014). O valor de `--mount-only` é uma
  lista separada por vírgulas e aceita o sufixo `:w`; uma pasta pessoal contendo `,` ou `:` não é
  compartilhada. Nomes e modelos são validados e passados como argumentos separados, sem shell.

## R3. Existing names and failures

- **Finding**: criar com um nome existente falha nas duas versões ("already exists"). Uma criação que
  falha no download deixa a instância na listagem como `Stopped`, e a exclusão normal a remove.
- **Decision**: Verificar o nome em uma nova listagem antes de criar. O sucesso exige código zero e a
  instância listada. Após uma falha em que a instância exista, a mensagem sugere excluí-la.

## R4. Resources

- **Finding**: o Lima 2.0.0 aceita `--cpus=0`, `--memory=0` e `--disk=0`; o 2.3.0 recusa. Os 70
  modelos públicos do 2.3.0 resultam em 4 CPUs, 4 GiB de memória e 100 GiB de disco no host de
  referência.
- **Decision**: A aplicação valida os limites. Valores iniciais: CPUs = menor entre 4 e o host;
  memória = menor entre 4 GiB e metade do host, com mínimo 1; disco = 100 GiB. Não ler cada modelo.
- **Host**: CPUs pelo runtime do Go; memória por `/proc/meminfo`; espaço livre pelo sistema de
  arquivos do diretório do Lima. Em plataformas sem leitura implementada, o limite é desconhecido e
  não é imposto (princípio VII).

## R5. Lima 2.0.0 templates

- **Finding**: o pacote oficial do Lima 2.0.0 não contém os arquivos de `templates/_images`, e a
  criação a partir da maioria dos modelos oficiais falha com `template "_images/<image>.yaml" not
  found`. Corrigido no 2.0.1
  (<https://github.com/lima-vm/lima/releases/tag/v2.0.1>).
- **Decision**: Manter o mínimo 2.0.0. Quando a falha ocorrer, apresentar a mensagem do Lima com a
  ação sugerida de atualizar para 2.0.1 ou posterior. Os testes de integração criam, nas duas
  versões, a partir de um modelo local escrito pelo teste; modelos oficiais são verificados no 2.3.0.

## R6. Guest systems of the templates

- **Finding**: há modelos com sistema convidado FreeBSD, Windows e macOS. Os de macOS exigem o driver
  `vz`, que só existe em host macOS.
- **Decision** (responsável, 2026-11-30): oferecer todos os modelos que o computador pode executar.
- **Finding**: `limactl info` informa os virtualizadores disponíveis (`vmTypes`), e
  `limactl template copy --fill template:<name> -` mostra o virtualizador que um modelo exige. A
  maioria não declara nenhum, e o Lima escolhe ao criar; no 2.3.0, os de Linux (exceto
  `debian-11`) são assim.
  `limactl template validate` aceita no Linux os modelos de macOS e não serve para o filtro. Cada
  consulta leva cerca de 0,2 s no host de referência.
- **Decision**: Consultar os modelos em paralelo (8 por vez) e excluir os que exigem um
  virtualizador indisponível. Ler apenas a chave `vmType` de nível superior, que não se confunde com o conteúdo
  indentado dos scripts do modelo.
- **Alternatives considered**: lista fixa de modelos incompatíveis (desatualiza); filtrar pelo nome
  (frágil).
- **Limit**: modelos de FreeBSD e Windows são oferecidos porque usam o QEMU, mas não são validados
  neste projeto.

## R7. Instance location

- **Finding**: `limactl create` não tem opção de diretório nas duas versões. Disco e configuração
  ficam em `${LIMA_HOME}/<nome>`, com `LIMA_HOME` igual a `~/.lima` por padrão e em disco local
  (<https://lima-vm.io/docs/dev/internals/>).
- **Decision** (responsável, 2026-11-30): mostrar o local, sem permitir alterá-lo.
- **Alternatives considered**: escolher o `LIMA_HOME` na aplicação (vale para todas as instâncias e
  esconde as existentes); links simbólicos por instância (dependem da estrutura interna do Lima,
  princípio IV).

## R8. Progress of an operation

Verificado com `limactl` 2.0.0 e 2.3.0 em `LIMA_HOME` e cache temporários, em 2026-11-30.

- **Finding**: a saída de erro de `create` e `start`, em JSON, informa o andamento:

| Message | Meaning |
|---|---|
| `Attempting to download the <artifact>` | Um arquivo é necessário (mesmo se estiver em cache) |
| linha de texto `Downloading the <artifact> (<file>)` | Está sendo baixado |
| `Using cache …` | Veio do cache |
| `Resize instance …` | Preparação do disco (2.3.0) |
| `[hostagent] Starting QEMU …` | Boot da máquina |
| `( 1/5) 🕐 <descrição> (essential)` | Fase do boot (2.3.0) |
| `[hostagent] Waiting for the essential requirement 1 of 3: "<descrição>"` | Fase do boot (2.0.0), repetida enquanto dura |
| `[hostagent] Waiting for the guest agent to be running` | Fase do boot (2.0.0) |

  Sem terminal, não há porcentagem.
- **Decision**: Ler essas mensagens enquanto o comando roda, a partir do mesmo arquivo temporário que
  já recebe a saída, com leitura por posição, que não altera a escrita do `limactl`.
- **Rationale**: Saída do próprio comando (princípio IV); o processo continua independente da
  aplicação.
- **Alternatives considered**: pipe (encerraria o `limactl` se a aplicação fechasse);
  `ha.stdout.log` e arquivos do cache (estrutura interna); `limactl watch` (não existe no 2.0.0);
  `--progress` (repassa a saída dos scripts do convidado, extensa e não confiável).
- **Limit**: o texto das mensagens não é um contrato do Lima; uma mudança apenas oculta etapas.
  Versões entre 2.0.0 e 2.3.0 não foram verificadas.
- **Finding**: no 2.0.0, o reinício repete, antes do boot, as últimas fases do boot anterior. As fases
  só são consideradas depois da mensagem de boot.

## R9. Disk format and removal

Verificado no 2.0.0 e no 2.3.0, em 2026-11-30.

- **Finding**: com o driver QEMU, o disco do sistema é `qcow2` e cresce conforme o uso. `limactl
  create` define só o tamanho; a escolha de formato do modelo (`vmOpts.vz.diskImageFormat`) vale
  apenas para o macOS. `limactl delete` não tem opção para preservar o disco. Discos adicionais
  (`limactl disk`) sobrevivem à exclusão (<https://lima-vm.io/docs/config/disk/>).
- **Decision** (responsável, 2026-11-30): não implementar escolha de formato nem exclusão que
  preserve o disco, por não serem opções nativas do Lima.
- **Alternatives considered**: manipular os arquivos da instância (dependeria da estrutura interna,
  princípio IV).

## R10. Deletion protection

Verificado no 2.0.0 e no 2.3.0, em 2026-11-30.

- **Finding**: `limactl protect` e `limactl unprotect` terminam com código zero, também quando nada
  muda. Uma instância protegida recusa `delete`, `delete --force` e `factory-reset`. O estado aparece
  no campo `protected` da listagem.
- **Decision**: Tratar como operações, em qualquer estado da instância, confirmadas pela listagem.
  "Unprotect" pede confirmação.
- **Rationale**: Sem "Unprotect" na aplicação, uma instância protegida por ela só seria excluída pelo
  terminal.

## R11. Tooltips

Verificado em 2026-11-30.

- **Finding**: o Fyne 2.8.3, versão estável mais nova, não oferece tooltips. A proposta está aberta em
  <https://github.com/fyne-io/fyne/issues/1650>, sem data. Há a biblioteca de terceiro
  <https://github.com/dweymouth/fyne-tooltip> (0.5.0, BSD-3-Clause), não revisada nem testada aqui.
- **Decision** (responsável, 2026-11-30): sem tooltips no momento.
- **Alternatives considered**: a biblioteca de terceiro; um tooltip próprio.

## R12. Notes of the instance information

- **Finding**: o Lima documenta como experimentais os convidados
  [Windows](https://lima-vm.io/docs/usage/guests/windows) e
  [FreeBSD](https://lima-vm.io/docs/usage/guests/freebsd/). No 2.3.0, o desligamento pelo QEMU aperta
  o botão de energia e, sem resposta em 3 minutos, encerra o QEMU (observado em um convidado Windows
  em 2026-11-30 e confirmado no código `pkg/driver/qemu/qemu_driver.go`). O disco é `qcow2` e cresce
  conforme o uso (R9).
- **Decision** (responsável, 2026-11-30): três avisos: disco, recursos alocados e, para Windows e
  FreeBSD, suporte experimental e desligamento demorado. O prazo é descrito como "alguns minutos",
  pois só foi verificado no 2.3.0.

## R13. More notes of the instance information

Verificado no 2.0.0 e no 2.3.0, em 2026-11-30.

- **Finding**: `limactl list --json` traz `config.mounts[]`, com `location` e `writable`; a chave
  falta quando não há pastas, e no modo simples (`plain`) a lista fica vazia. `limactl edit` aceita
  `--cpus`, `--memory` e `--disk` com a instância desligada ("cannot edit a running instance") e
  recusa reduzir o disco. O Lima aceita `start` em instâncias `Broken` (001, R7).
- **Decision** (responsável, 2026-11-30): avisos sobre as pastas alcançadas, a recuperação de
  instâncias `Broken`, a distribuição visível somente em execução e a alteração de recursos. Sem
  repetir o que outras telas informam.
- **Security**: somente o caminho e a permissão de cada pasta são lidos, com a pasta pessoal escrita
  como "~".

## R14. Differences between releases

- **Finding**: o Lima documenta os convidados FreeBSD desde o 2.1.0 e Windows desde o 2.2.0, ambos
  experimentais. Os demais avisos valem igualmente no 2.0.0 e no 2.3.0: pastas compartilhadas,
  `limactl edit` somente com a instância desligada e sem reduzir o disco, `start` em `Broken` e o
  encerramento forçado do QEMU após 3 minutos (`pkg/driver/qemu/qemu_driver.go` nas duas versões).
- **Decision** (responsável, 2026-11-30): informar a versão somente nos avisos que dependem dela.
