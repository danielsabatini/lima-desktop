# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

## Recognized Operations

Na **Activity**, como as demais operações, com a etapa atual e o horário de início informado pelo
Lima. O estado em andamento termina com " (outside Lima Desktop)", por exemplo "Starting… (outside
Lima Desktop)"; as linhas das etapas e o resultado seguem as demais operações.

## Lima Before 2.1.0

Nos avisos do ambiente, na barra superior: "Operations started outside Lima Desktop are followed
since Lima 2.1.0."

## Stop During a Start

"Stop" disponível durante um início. Confirmação: título "Stop instance <nome>?", texto "The
instance is still starting. Stopping interrupts the start and may take a few minutes: Lima forces the
shutdown if the guest does not respond." e o comando equivalente.

| Status | Text |
|---|---|
| Início interrompido | "Interrupted" (alerta) |
| Desligamento forçado | "Forced" (alerta); detalhe "Stopped, but Lima forced the shutdown because the guest did not respond" |
