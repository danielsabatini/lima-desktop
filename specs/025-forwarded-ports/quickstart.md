# Quickstart: Forwarded Ports

**Feature**: [spec.md](spec.md)

Use uma instância Linux em execução (ex.: `lab-1`) no Lima **2.1.0** ou posterior.

1. **Sem serviço customizado**: selecione a instância em execução, abra a aba **Network** e confira
   os campos em sequência sem células vazias e a seção **Forwarded ports** (mostra `None` ou apenas
   serviços de sistema já encaminhados, como `5353:5353(udp)`, sem duplicatas IPv4/IPv6 e sem listar
   SSH `:22` ou DHCP `:68`).
2. **Subir serviço ao vivo**: no terminal da VM, inicie um servidor HTTP de teste:
   ```sh
   limactl shell lab-1 -- sh -c 'mkdir -p /tmp/http-test && echo ok > /tmp/http-test/index.html && python3 -m http.server 8080 --directory /tmp/http-test'
   ```
   Sem clicar em **Refresh**, confirme que `8080:8080(tcp)` aparece automaticamente em **Forwarded
   ports**.
3. **Parar serviço ao vivo**: encerre o `http.server` com `Ctrl+C` e confirme que `8080:8080(tcp)`
   desaparece automaticamente.
4. **Instância desligada**: selecione uma instância `Stopped` e confirme que **Forwarded ports**
   exibe `Not running`.
5. **Dimensões e temas**: valide a aba **Network** em `800 × 600` e `1024 × 768`, nos temas claro e
   escuro, confirmando que a altura do quadro de abas não muda.
