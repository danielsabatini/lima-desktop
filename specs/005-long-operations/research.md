# Research: Long Operations

**Feature**: [spec.md](spec.md)

Verificações em 2026-11-30 com o Lima 2.0.0 e 2.3.0, em `LIMA_HOME` temporários.

## R1. What the listing tells

- **Finding**: durante o início, `limactl list --json` passa de `Stopped` a `Broken` em cerca de
  0,8 s e a `Running` em 1,2 s; o boot termina cerca de 60 s depois. Durante o desligamento, continua
  `Running` até `Stopped`. Nenhum campo da listagem indica a fase.
- **Decision**: a listagem não basta para reconhecer operações.

## R2. limactl watch

- **Finding**: no 2.3.0, `limactl watch --json --history` emite, por instância, os eventos do boot
  atual (`requirementProgress` com etapa e total), `running: true` quando pronta e `exiting: true` ao
  desligar, cada um com horário. Sem nomes, cobre todas as instâncias, inclusive as criadas depois.
  O histórico começa a cada início e permanece após o desligamento. O comando não termina sozinho.
  Não existe no 2.0.0; a [pesquisa da 001](../001-instance-manager/research.md) o indica a partir do
  2.1.
- **Finding**: no 2.1.0 e no 2.2.0 (binários oficiais, soma conferida), `watch --json --history`
  existe, mas o boot só emite um evento sem fase (`sshLocalPort`), depois `running` e, ao desligar,
  `exiting`. As fases numeradas são do 2.3.0. Depois de `running`, eventos de portas
  (`portForward`) também chegam sem `running`.
- **Decision**: com Lima 2.1.0 ou posterior, manter um `limactl watch --json --history` enquanto a
  janela estiver aberta, encerrado ao fechá-la e reiniciado se terminar. A fase de cada instância é
  uma máquina de estados: qualquer evento após `exiting`, ou sem histórico, inicia um boot;
  `running` o conclui; `exiting` inicia um desligamento; os demais eventos não mudam uma instância
  pronta. Somente `instance`, `time`, `running`, `exiting`, `degraded` e `requirementProgress` são
  lidos; a descrição passa pela redação.
- **Rationale**: única fonte do Lima que revela a fase (princípio IV); sem ler arquivos internos.
- **Alternatives considered**: `ha.stdout.log` (estrutura interna); listagem (R1); processos do
  sistema (frágil e dependente da plataforma).

## R3. Shutdown messages

- **Finding**: nas duas versões, `limactl stop` escreve na saída de erro: "Shutting down QEMU with the
  power button", "Sending QMP system_powerdown command", "QEMU did not exit in 3m0s, forcibly killing
  QEMU", "QEMU has exited" e "Waiting for the instance to shut down". No 2.0.0, a saída também repete
  as fases do boot anterior.

## R4. Stopping during the boot

- **Finding**: nas duas versões, um `stop` 10 s após o início é aceito (`Running`). O convidado ainda
  não atende ao botão de desligar; o Lima força o desligamento após 3 minutos, o `stop` termina com
  sucesso, e o `start` termina com código 1 ("exiting" no 2.3.0, "degraded" no 2.0.0).

## R5. Recognizing without guessing

- **Decision**: uma operação é reconhecida quando a fase e a listagem concordam em dois ciclos
  seguidos de atualização (até 4 s): boot com a instância `Running`, ou desligamento com a instância
  `Running`. Termina quando a fase fica pronta (sucesso), quando a listagem mostra `Stopped` (fim do
  desligamento, ou início interrompido) ou quando a instância deixa de ser listada.
- **Rationale**: o histórico chega de uma vez ao abrir; exigir dois ciclos evita reconhecer fases já
  superadas. Um boot que falhou deixa a instância `Broken` ou `Stopped` e não é reconhecido (FR-004).
- **Limit**: operações pedidas na própria janela não são reconhecidas de novo.

## R6. Stop during a start

- **Decision**: o rastreador passa a aceitar um `Stop` enquanto um `Start` da mesma instância está
  ativo, e somente esse caso. O `Start` que termina com falha depois desse pedido é registrado como
  `Interrupted`. As operações passam a ser atualizadas pelo número, não pelo nome.

## R7. Shutdown steps

| Message (2.0.0 e 2.3.0) | Step |
|---|---|
| `[hostagent] Shutting down QEMU with the power button` | "Asking the guest to shut down" |
| `[hostagent] QEMU did not exit in <prazo>, forcibly killing QEMU` (warning) | "The guest did not respond in <prazo>: Lima is forcing the shutdown" (alerta) |
| `Waiting for the instance to shut down` | "Waiting for the instance to shut down" |

- **Decision**: um desligamento com a etapa forçada termina em `Forced`, um alerta. As fases do boot
  que o 2.0.0 repete na saída do `stop` continuam ignoradas (004, R8).
