# Quickstart: Long Operations

**Feature**: [spec.md](spec.md)

Use uma instância de teste, como `lab-1`, e nunca `smarkee-dev-1`.

### US1: Recognize Operations in Progress

1. Com a aplicação fechada, execute `limactl start lab-1` e abra a aplicação durante o boot.
   Esperado: "Start" em andamento na **Activity**, marcado como externo, com a etapa atual; ações
   indisponíveis, exceto **Stop**; ao terminar, "Started".
2. Com a aplicação aberta, execute `limactl stop lab-1`. Esperado: "Stop" externo até "Stopped".

### US2: Follow a Shutdown

1. Desligue `lab-1` pela aplicação. Esperado: as etapas do desligamento.

### US3: Stop an Instance That Is Starting

1. Inicie `lab-1` e acione **Stop** durante o boot. Esperado: confirmação própria; até 3 minutos
   depois, "Start" como **Interrupted** e "Stop" como alerta de desligamento forçado.
