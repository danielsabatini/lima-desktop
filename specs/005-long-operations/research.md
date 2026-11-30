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
- **Decision**: pendente do planejamento; candidata para FR-001.

## R3. Shutdown messages

- **Finding**: nas duas versões, `limactl stop` escreve na saída de erro: "Shutting down QEMU with the
  power button", "Sending QMP system_powerdown command", "QEMU did not exit in 3m0s, forcibly killing
  QEMU", "QEMU has exited" e "Waiting for the instance to shut down". No 2.0.0, a saída também repete
  as fases do boot anterior.

## R4. Stopping during the boot

- **Finding**: nas duas versões, um `stop` 10 s após o início é aceito (`Running`). O convidado ainda
  não atende ao botão de desligar; o Lima força o desligamento após 3 minutos, o `stop` termina com
  sucesso, e o `start` termina com código 1 ("exiting" no 2.3.0, "degraded" no 2.0.0).
