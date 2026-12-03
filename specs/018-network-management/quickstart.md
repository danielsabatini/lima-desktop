# Quickstart: Network Management

**Feature**: [spec.md](spec.md)

Use uma VM descartável de laboratório (ex.: `lab-1`) e uma rede de teste (ex.: `lab-net`).

1. **Top bar e abertura**: com o Lima pronto, confira o ícone **Networks** ao lado de **Disks** e antes
   de **Refresh**. Clique para abrir o modal **Networks** e verifique a listagem das 4 redes padrão
   (`bridged`, `host`, `shared`, `user-v2`), **Refresh** e fechamento por `Esc` (foco volta ao botão
   **Networks**).
2. **Proteção das redes padrão**: selecione `user-v2` ou `shared` e confira que são exibidas como
   `Default`, que **Delete** está desabilitado e que **Network information** explica o modo e por que
   redes padrão não podem ser excluídas.
3. **Criar rede `user-v2` (`New network`)**: clique em **New network**, tente um nome inválido (`-bad`,
   `lima:bad`) ou uma sub-rede sobreposta (`192.168.104.0/24`) ou que não seja endereço de rede
   (`192.168.42.1/24`) → confira a validação
   inline e **Create** desabilitado. Preencha `lab-net` e a sub-rede `192.168.42.0/24`, confira o
   gateway `192.168.42.2` preenchido e o comando copiável
   (`limactl network create lab-net --gateway 192.168.42.0/24`) e clique em
   **Create**. O modal fecha e a **Activity** mostra `Type: Network`, `Name: lab-net`, `Action: Create`,
   `Status: Created`.
4. **Conectar em instância desligada e ver aba `Network`**: selecione uma VM `Stopped`, abra **Edit**,
   marque `lab-net` na seção **Networks**, confira o comando `--set` copiável e salve. Confira a
   **Activity** (`Type: Instance`, `Action: Edit`, `Status: Edited`), a aba **Network (1)** no painel de
   detalhes mostrando `lima:lab-net`, a interface `lima0` e o endereço MAC, e a nota em **Instance
   information**.
5. **Bloqueio de exclusão por referência**: abra **Networks**, selecione `lab-net` e confira que
   `Configured on` lista a VM desligada e **Delete** está desabilitado com orientação para desconectar
   em **Edit**.
6. **Desconectar e excluir**: em **Edit** da VM desligada, desmarque `lab-net` e salve. Reabra
   **Networks**, selecione `lab-net`, clique em **Delete**, tente nome errado (botão bloqueado), digite
   `lab-net` e confirme. Verifique a remoção na **Activity** (`Type: Network`, `Action: Delete`,
   `Status: Deleted`) e na lista de redes.
7. **Trocar a conexão do Lima**: numa VM desligada, abra **Edit** e confira **Disks** com
   `Root disk (boot)` fixo. Em **Lima connection (eth0)**, troque entre `Default user-mode` e uma
   `user-v2` e confira o comando. Uma rede `bridged` conectada pela CLI aparece em **Other networks**,
   somente para ser desmarcada.
8. **Help e dimensões**: abra **Help** e confira a legenda atualizada com **Networks**; valide em
   `800 × 600` e `1024 × 768`, nos temas claro e escuro.
