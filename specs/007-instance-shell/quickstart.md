# Quickstart: Instance Shell

Use uma VM Linux descartável de teste e um terminal compatível. Repita em Lima 2.0.0 e 2.3.0.

1. Selecione a VM desligada e confirme que **Shell** está desabilitado, com o motivo em
   **Instance information**. Abra **CLI**, copie o comando **Shell** e verifique que copiar
   não abre um terminal nem inicia a VM.
2. Inicie a VM com **Start** e aguarde `Running`. Clique em **Shell**; outra janela deve abrir.
3. No terminal, digite `uname -s` e confira a saída `Linux`. Digite `sleep 30`, interrompa com
   `Ctrl+C` e confirme que o prompt volta.
4. Feche o Lima Desktop e confirme que o terminal ainda aceita comandos. Digite `exit` e
   confira pela CLI que a VM continua em execução.
5. Repita o fluxo visual em 800 × 600 e 1024 × 768. Confira **Shell**, **Edit** e **CLI**.
6. Cubra o cenário sem terminal compatível com serviços simulados, sem remover programas
   do host. A **Activity** deve explicar a falha e indicar **CLI**.

## Automated Integration

`make test-integration` verifica as duas versões e inclui o cenário da VM desligada.
Para incluir o teste interativo, execute `LIMA_DESKTOP_IT_LIFECYCLE=1 make test-integration`
em Linux AMD64 com QEMU e `script` do util-linux. Os testes de boot usam VMs descartáveis e
podem baixar a imagem de teste.
