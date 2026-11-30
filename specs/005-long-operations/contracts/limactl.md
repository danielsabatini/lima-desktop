# Contract: limactl

**Feature**: [../spec.md](../spec.md)

## Watch

`limactl watch --json --history`, sem nomes, a partir do Lima 2.1.0. Processo de leitura: encerrado
ao fechar a janela e reiniciado 5 s depois se terminar. Cada linha é um objeto com `instance` e
`event.time`; de `event.status`, somente `running`, `exiting`, `degraded` e `requirementProgress`
(`step`, `total`, `description`, `done`). Linhas acima de 64 KiB ou ilegíveis são ignoradas.

## Stop

Etapas conforme a [pesquisa R7](../research.md).
