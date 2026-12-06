# Contract: limactl (consumed interface)

**Feature**: [../spec.md](../spec.md) | **Research**: [../research.md](../research.md)

Interface do Lima **consumida** pela aplicação. É a única forma de integração (princípio IV). Toda
mudança neste contrato exige atualização do `research.md` e dos testes de contrato.

## General Rules

- Executável: `LIMACTL` (quando absoluto) ou `limactl` resolvido no `PATH` (R10).
- Execução via `exec.Command` com argumentos separados; nunca via shell (princípio I).
- Flags globais em toda chamada: `--tty=false` e `--log-format=json`.
- Nomes de instância validados (R9) e passados após `--`.
- Ambiente herdado do processo da aplicação (preserva `LIMA_HOME`).
- Versão mínima: Lima 2.0.0 (R4).

## Commands

| Purpose | Invocation | Timeout | Success |
|---|---|---|---|
| Descoberta | `limactl --tty=false --log-format=json info` | 15 s | Código 0 e JSON válido |
| Inventário | `limactl --tty=false --log-format=json list --json` | 15 s | Código 0; uma linha JSON por instância; saída vazia = nenhuma instância |
| Iniciar | `limactl --tty=false --log-format=json start -- <name>` | Do Lima (padrão 10 min) | Código 0 e estado `Running` confirmado |
| Desligar | `limactl --tty=false --log-format=json stop -- <name>` | Nenhum | Código 0 e estado `Stopped` confirmado |
| Reiniciar | `limactl --tty=false --log-format=json restart -- <name>` | Do Lima | Código 0 e estado `Running` confirmado |
| Sistema convidado | `limactl --tty=false --log-format=json shell --start=false --workdir=/ <name> cat /etc/os-release` | 15 s | Código 0; nunca inicia a instância (R25) |
| Excluir | `limactl --tty=false --log-format=json delete -- <name>` | Nenhum | Código 0 e instância ausente da listagem |

Flags **proibidas** nesta funcionalidade: `--force`/`-f` (desligamento e exclusão forçados estão
fora de escopo) e qualquer flag de criação ou edição em `start` e `restart`.

## User-facing equivalent commands (FR-058)

Comandos exibidos ao usuário, na forma que ele digitaria no terminal. Omitem as flags de automação
(`--tty=false`, `--log-format=json`) e o separador `--`, que não mudam o efeito; o nome exibido é
sempre um nome validado (R9), portanto seguro para colar em um shell.

| Action | Displayed command |
|---|---|
| Start | `limactl start <name>` |
| Stop | `limactl stop <name>` |
| Restart | `limactl restart <name>` |
| Delete | `limactl delete <name>` |

O comando exibido contém apenas `limactl`, a ação e o nome validado: nenhuma flag, variável de
ambiente, caminho ou dado sensível.

## Output: `info` (fields consumed)

| JSON field | Type | Use |
|---|---|---|
| `version` | string, ex.: `v2.3.0` | Compatibilidade (R15) |
| `limaHome` | string | Exibição (FR-003) |
| `vmTypes` | array de strings | Drivers disponíveis |
| `hostOS` | string | Exibição (FR-002) |
| `hostArch` | string | Exibição (FR-002) |

Campos explicitamente **ignorados**: `identityFile`, `templates`, `defaultTemplate`, `guestAgents`,
`shellEnvBlock`, `plugins`, `libexecPaths`, `sharePaths`, `vmTypesEx`.

## Output: `list --json` (fields consumed, one JSON object per line)

| JSON field | Type | Use |
|---|---|---|
| `name` | string | Identidade |
| `status` | string: `Running`, `Stopped`, `Broken`, `Installing`, `Uninitialized`, `""` | `ObservedState` |
| `dir` | string | Detalhes |
| `vmType` | string | Inventário e detalhes |
| `arch` | string | Inventário e detalhes |
| `cpus` | integer | Recursos alocados |
| `memory` | integer (bytes) | Recursos alocados |
| `disk` | integer (bytes) | Recursos alocados |
| `protected` | boolean | Disponibilidade de exclusão |
| `config.mounts` | lista | `location` e `writable` ([004](../../004-instance-creation/research.md)) |
| `message` | string, opcional | Diagnóstico |
| `errors` | array de strings, opcional | Diagnóstico e estado anômalo |
| `config.minimumLimaVersion` | string, opcional | Compatibilidade da instância |
| `config.os` | string, opcional, ex.: `Linux` | Tipo do sistema convidado |

**Parsing rules**:

- Saída vazia (ou só com linhas em branco) significa nenhuma instância.
- Cada linha não vazia MUST ser um objeto JSON válido; se qualquer linha for inválida, a listagem
  inteira é uma falha de observação e nada é aplicado parcialmente (princípio V).
- `memory` e `disk` ausentes ou `null` são indisponíveis; `0` é valor reportado.
- `minimumLimaVersion` ausente significa sem exigência; valor que não seja SemVer válido torna a
  instância incompatível (R4).
- `errors` não vazio é exibido como alerta na instância, sem alterar as regras de ações, que seguem
  o `status`; o resultado de uma ação é o reportado pelo Lima.

Todos os demais campos, incluindo o restante de `config` (provisionamento, parâmetros, imagens,
mounts, port forwards) e os campos de SSH, são **ignorados** (R5, FR-037).

## Output: stderr (`--log-format=json`)

Uma linha JSON por mensagem, produzida pelo `logrus.JSONFormatter` (`cmd/limactl/main.go`,
v2.3.0). Campos consumidos: `level` e `msg`. Mensagens de nível `warning`,
`error` e `fatal` alimentam o `Diagnostic`, após redação (R11). Linhas que não forem JSON válido são
tratadas como texto e também passam pela redação.

## Data Directory

A aplicação não cria, não verifica e não altera `LIMA_HOME`; o comportamento com diretório vazio
ou inexistente é o reportado pelo `limactl` (saída vazia resulta no estado `Empty`).

## Known Behaviors (Lima v2.3.0 source)

- `start` com nome inexistente **cria** uma instância; por isso a existência é revalidada antes
  (R8).
- `start` em instância `Running` termina com sucesso, sem efeito.
- `start` recupera automaticamente estados quebrados por encerramento sujo.
- `stop` sem `--force` exige `Running`.
- `delete` sem `--force` exige `Stopped` e recusa instâncias protegidas com a mensagem "instance is
  protected to prohibit accidental removal".

## Contract Tests

Os testes unitários de `internal/lima` validam o parsing contra fixtures em
`internal/lima/testdata/v2.0.0/` e `internal/lima/testdata/v2.3.0/`, derivadas da saída real dessas
versões e anonimizadas (R18). Os testes de integração (`//go:build integration`) executam o
`limactl` real das duas versões, com `LIMA_HOME` temporário, em toda execução do `make check`.
