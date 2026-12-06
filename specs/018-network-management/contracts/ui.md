# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos da interface em inglês. Sem tooltips. Compatível com `800 × 600` e `1024 × 768`, nos temas
claro e escuro.

## Top Bar

- Novo botão somente ícone **Networks** (SVG original de nós conectados) à direita, ao lado de
  **Disks** e antes de **Refresh**:
  `[System][Light][Dark] | [Disks] [Networks] | [Refresh] [Settings] [Help]`.
- Habilitado somente quando `env.Readiness == environment.Ready`; desabilitado no carregamento e na
  tela de setup.
- Acionar com o modal **Networks** já aberto não abre segunda cópia.

## Network Manager Modal (`Networks`)

- Diálogo modal sobre a janela principal (`700 × 480`, mesmo porte de `Disks`, cabendo em `800 × 600` e
  `1024 × 768`).
- Título: `Networks`.
- Rodapé do modal: botão `Close` (`Esc` fecha e devolve o foco ao botão **Networks**).
- **Painel esquerdo (`190 px`)**:
  - Ações no topo: botão primário `New network` e botão compacto `Refresh` (ícone de atualização).
  - Lista de redes (ou `Reading networks…`, `No networks yet.`, ou erro redigido com `Try again`).
  - Somente redes `user-v2`; cada linha mostra o nome e a sub-rede (ex.: `192.168.104.0/24`). Se houver
    redes de outros modos, a nota `"Networks of other modes are managed with the Lima CLI."` fica no
    fim da lista; elas continuam valendo na validação de nome e sub-rede.
- **Painel direito** (alterna entre Details e CreateForm):
  1. **Details** (padrão quando há rede selecionada; sem seleção mostra
     `"Select a network to see its details"`):
     - Cabeçalho: nome da rede em negrito + classificação (`Default` para `user-v2`, `shared`, `host`,
       `bridged`; `Custom` para redes criadas pelo usuário).
     - Barra de ações: `Delete` (importância de perigo) e `CLI` (comandos copiáveis:
       `limactl network list` e, nas redes personalizadas, a exclusão).
     - Grade de detalhes: `Subnet` (ex.: `192.168.104.0/24`), `Gateway and DNS` (ex.:
       `192.168.104.2`) e `Configured on` (instâncias que a referenciam
       em `networks`, ou `None`). A classificação fica no título.
     - Quadro `Network information`:
       - descrição do `user-v2` e a orientação `"To use it, choose it as the Lima connection in Edit while the instance is stopped."`;
       - motivo quando `Delete` estiver indisponível (rede padrão do Lima, ou conectada a instâncias
         com orientação de desconectar em **Edit** primeiro).
  2. **CreateForm** (acionado por `New network`), somente redes `user-v2`:
     - Título `New user-v2 network`, campos `Name` e `Subnet (CIDR)` (ex.: `10.0.0.0/24`, endereço da
       rede), com validação inline e detecção de sobreposição; abaixo, `Gateway and DNS (set by Lima)`
       desabilitado, preenchido com o 2º endereço quando a sub-rede é aceita.
     - Nota com a descrição do `user-v2` e:
       `"Lima Desktop creates and connects user-v2 networks only. The shared, host and bridged modes need root privileges set up outside the application (limactl sudoers); use the Lima CLI for them."`
     - Comando equivalente copiável, botões `Cancel` (volta aos detalhes) e `Create` (primário; Enter
       nos campos não submete).

## Confirmation (Single Overlay Above Networks Modal)

| Action | Title | Content | Buttons |
|---|---|---|---|
| Delete | `Delete network <name>?` | Aviso de remoção permanente da rede, nota explicando que `limactl network delete` exige `--force`, campo para digitar exatamente `<name>` (Enter não confirma), comando `limactl network delete --force <name>` copiável | `Cancel` (foco inicial), `Delete` (perigo, habilitado somente com nome exato) |

Ao confirmar `Create` ou `Delete`, a confirmação (se houver) e o modal **Networks** fecham para
acompanhamento na **Activity**.

## Instance Details Tabs (`Network` Tab)

- O quadro do meio do painel de detalhes passa a ter 3 abas acessíveis por teclado:
  `Overview`, `Storage (N)` (disco raiz + discos adicionais) e `Network (N)` (`eth0` + demais redes,
  sem contar duas vezes a `user-v2` que é a `eth0`). Sem número enquanto a configuração ou o modo de
  uma rede for desconhecido.
- A aba **Network** (`internal/ui/details_network.go`) mantém a mesma altura fixa de **Overview** (com
  rolagem interna quando necessário), usando grade de 3 colunas lida da esquerda para a direita
  (mesmo padrão de **Overview** e **Storage**):
  - Um bloco por interface (separados por linha divisória quando há mais de uma), cada bloco em
    duas linhas de 3 colunas:
    - Linha 1: `NIC` (`eth0`, `lima1`), `Network name` (`Default user-mode`, `vnet1`, `vzNAT`) e
      `Network address` (`192.168.5.0/24`, `10.0.0.0/24`, oculto quando não aplicável);
    - Linha 2: `IP address` (`Not running`, `Reading…`, endereço IPv4 informado pelo convidado ou
      `Not available`), `Gateway` (2º endereço da sub-rede quando o Lima o define, oculto nas demais) e
      `Route` (`Default route` na interface de menor métrica quando há mais de uma, oculto nas demais);
  - Abaixo das interfaces: `Host SSH access` (`127.0.0.1:<port>` quando em execução, `Not running` ou
    `Not available`) e `Guest hostname` (`lima-<name>` ou valor informado pelo Lima);
  - Enquanto o modo de uma rede personalizada não foi lido, exibe `eth0 · Reading the networks…`; sem a
    configuração, exibe `Not available`.

## Instance Edit Dialog (`Networks`)

- A seção `Disks` começa com `Root disk (boot) | <tamanho>`, marcado e desabilitado, e a nota
  `"Always attached. Change its size in Disk GiB above."`, seguida da legenda `Additional disks`. A
  aba **Storage** mostra `Root disk` → `Boot | <tamanho>`.
- Nova seção `Networks` abaixo de `Disks` em **Edit** (instância `Stopped`):
  - Estado de carregamento: `Reading networks…`.
  - Estado de falha: `"The networks could not be read. The networks of the instance stay as they are."`.
  - Estado de configuração desconhecida (`!instance.NetworksKnown`):
    `"The networks of this instance are unknown, so they cannot be changed here."`.
  - Estado carregado:
    - Lista `Lima connection (eth0)` com `Default user-mode (192.168.5.0/24)` e cada rede `user-v2`
      (ex.: `user-v2 (192.168.104.0/24)`, só nome e sub-rede), selecionando a atual, e a nota
      `"Used by Lima for SSH and port forwarding. The default user-mode network or a user-v2 network."`.
    - Legenda `Other networks (connected with the Lima CLI)`, mostrada só quando há alguma: as demais
      redes conectadas (`<name> (shared)`, `<name> (bridged)`, `<name> (missing)` ou
      `<name> (another user-v2: Lima cannot start with it)`), marcadas, somente para desmarcar. A
      aplicação não conecta redes desses modos.
    - Nota informativa: `"Instances on the same user-v2 network reach each other. Other networks are connected with the Lima CLI and are only listed here to be disconnected."`.
    - Trocar a conexão com uma `user-v2` extra marcada mostra
      `"Disconnect the other user-v2 networks to change the Lima connection: Lima uses the first one."`
      e desabilita `Save`.
  - Alterar seleções atualiza imediatamente o comando equivalente copiável e habilita `Save`.

## Instance Details / Notes (`Good to know`)

- Quando a instância possui uma rede `user-v2`: nota informando que instâncias na mesma rede `user-v2`
  se alcançam por `lima-<name>.internal.` e que a rede *user-mode* padrão fica desabilitada.
- Quando a instância possui uma rede `shared`, `host` ou `bridged`: nota de que ela exige preparação
  com root fora da aplicação (`limactl sudoers`) e pode ser desconectada em **Edit** se a instância não
  ligar (e, se em Linux com Lima < 2.3.0, aviso de incompatibilidade).
- Quando a instância possui mais de uma rede `user-v2`: aviso de que o Lima não a liga assim
  (research R12), orientando a desconectar as extras em **Edit**.

## Activity Panel & Help Dialog

- `Type` na **Activity** exibe `Network` para operações de rede (`Action`: `Create` ou `Delete`).
- Resumo recolhido (`activitySummary`): prefixa `"Network "` (ex.: `"Network net1 Created"`).
- **Help**:
  `Top bar: System / Light / Dark theme  |  Disks (hard disk), Networks (connected nodes)  |  Refresh, Settings (gear) with Troubleshoot, Help (?)`.
