# Quickstart: Instance Access Details

**Feature**: [spec.md](spec.md)

Use uma VM de teste (como `lab-1`), nunca `smarkee-dev-1`.

1. Com `lab-1` **Stopped**, selecione a instância e confira nos detalhes:
   - `Guest user` mostra o usuário configurado no convidado.
   - `SSH access` mostra `Lima key` (sem porta).
   - `Instance information` (`Good to know`) mostra o aviso sobre chave SSH padrão e senha para
     o console serial.
2. Abra **CLI**, confira a seção **SSH** com `ssh -F <dir>/ssh.config lima-lab-1` e clique em
   **Copy**, verificando que o comando é copiado sem abrir nada.
3. Inicie `lab-1` com **Start** e aguarde **Running**. Confira que `SSH access` passa a mostrar
   `Lima key (127.0.0.1:<porta>)` e que o comando copiado de **CLI** funciona em um terminal
   externo (`ssh -F ... hostname`).
4. Confira nos tamanhos **800 × 600** e **1024 × 768** (claro e escuro) que todo o quadro de
   detalhes cabe sem rolagem acima de **Instance information**.
