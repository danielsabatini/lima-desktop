# Quickstart: Instance Console

**Feature**: [spec.md](spec.md)

Use uma VM QEMU de teste (como `lab-1` ou uma instância descartável), nunca `smarkee-dev-1`.

1. Com a instância **Stopped**, confirme que **Console** está desabilitado e que **Instance
   information** explica o motivo. Abra **CLI** e confirme que o comando **Console** (`socat …`)
   aparece e pode ser copiado sem abrir nenhum terminal.
2. Inicie a instância com **Start**. Quando estiver **Running** (ou ainda durante o **Start**,
   assim que o socket serial aparecer), confirme que **Console** fica habilitado.
3. Clique em **Console**. Uma janela externa de terminal deve abrir mostrando o aviso
   `Connected to serial console of <name>. Press Ctrl+] to detach.`.
4. Pressione `Enter` no terminal e confirme o prompt serial da VM (`lima-<name> login:`).
5. Feche o Lima Desktop enquanto o console estiver aberto e confirme que o terminal continua
   ativo e respondendo a `Enter`.
6. Pressione `Ctrl+]` no terminal. O console deve desconectar e encerrar a janela, mantendo a VM
   em execução (`limactl list`).
7. Confira o layout em **800 × 600** e **1024 × 768** nos temas claro e escuro.

## Automated Integration

- `make test-integration` verifica presença/ausência de `serial.sock` e validações de segurança.
- `LIMA_DESKTOP_IT_LIFECYCLE=1 make test-integration` sobe uma VM Alpine descartável no Lima
  **2.0.0** e **2.3.0**, conecta ao `serial.sock` real, confirma a saída serial da VM, desconecta
  com `Ctrl+]` e confirma que a VM continua em execução.
