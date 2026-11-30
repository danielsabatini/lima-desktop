# Data Model: Long Operations

**Feature**: [spec.md](spec.md)

Complementa os modelos da [001](../001-instance-manager/data-model.md) e da
[004](../004-instance-creation/data-model.md). Tudo em memória.

## Event

| Field | Description | Rule |
|---|---|---|
| `Instance` | Nome | Regra de nomes da 001; outros são descartados |
| `Time` | Horário do evento | Informado pelo Lima |
| `Running`, `Exiting`, `Degraded` | Sinais do estado | Falsos quando ausentes |
| `Step`, `Total`, `Description`, `Done` | Fase do boot (2.3.0) | `Description` redigida, até 120 caracteres |

## Phase

| Value | Entered on |
|---|---|
| `Booting` | Primeiro evento, ou evento após `Exiting` |
| `Ready` | `Running` |
| `Exiting` | `Exiting` |

`BootStartedAt` guarda o horário do primeiro evento do boot; `Steps`, as fases recebidas.

## Operation

| Field | Rule |
|---|---|
| `Recognized` | Verdadeiro quando não foi pedida nesta janela |
| `Interrupted` | Marcada em um `Start` ativo quando um `Stop` é pedido |

| State | Meaning |
|---|---|
| `Interrupted` | Início encerrado por um desligamento pedido pelo usuário; alerta |
| `Forced` | Desligamento concluído à força pelo Lima; alerta |
