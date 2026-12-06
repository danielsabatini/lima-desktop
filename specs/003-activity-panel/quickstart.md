# Quickstart: Activity Panel

**Feature**: [spec.md](spec.md)

```sh
make verify
go run ./cmd/lima-desktop
```

## Validation Scenarios

### US1: Follow What Is Happening

1. Inicie duas instâncias e abra **Activity**. Esperado: as duas, com tempo decorrido e o que o Lima
   informa; o painel de detalhes não se move.

### US2: Review Recent Results

1. Desligue as instâncias. Esperado: os resultados anteriores continuam na lista.
2. Feche e reabra. Esperado: "No activity yet".

### US3: Show or Hide the Area

1. Abra a área, arraste a divisória, feche e reabra a aplicação. Esperado: área aberta com a mesma
   altura.
2. Use Tab até a divisória e as setas. Esperado: a altura muda.
