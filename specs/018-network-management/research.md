# Research: Network Management

**Feature**: [spec.md](spec.md)

Verificações empíricas realizadas em 2026-12-03 com os binários oficiais do Lima **2.0.0** e **2.3.0**
(`bin/lima/2.0.0/bin/limactl` e `bin/lima/2.3.0/bin/limactl`) em diretórios `LIMA_HOME` temporários
isolados, complementadas pela documentação oficial do Lima (<https://lima-vm.io/docs/config/network/>).

## R1. Network Listing Contract (`limactl network list --json` vs `limactl network list` in 2.0.0 and 2.3.0)

- **Finding (Lima 2.3.0)**: `limactl network list --json` escreve um objeto JSON por linha (NDJSON) no
  `stdout` com os campos `name`, `mode`, `gateway`, `dhcpEnd`, `netmask` e `interface` (omitindo campos
  vazios como `gateway` no modo `bridged` ou `interface` nos demais modos):
  ```json
  {"name":"bridged","mode":"bridged","interface":"br0"}
  {"name":"host","mode":"host","gateway":"192.168.106.1","dhcpEnd":"192.168.106.254","netmask":"255.255.255.0"}
  {"name":"shared","mode":"shared","gateway":"192.168.105.1","dhcpEnd":"192.168.105.254","netmask":"255.255.255.0"}
  {"name":"user-v2","mode":"user-v2","gateway":"192.168.104.1","netmask":"255.255.255.0"}
  ```
- **Finding (Lima 2.0.0)**: `limactl network list --json` **omite o campo `name`** de todas as linhas
  (inclusive de redes criadas pelo usuário) e não aceita `--format`:
  ```json
  {"mode":"bridged","interface":"en0"}
  {"mode":"host","gateway":"192.168.106.1","dhcpEnd":"192.168.106.254","netmask":"255.255.255.0"}
  {"mode":"user-v2","gateway":"192.168.42.1","netmask":"255.255.255.0"}
  {"mode":"shared","gateway":"192.168.105.1","dhcpEnd":"192.168.105.254","netmask":"255.255.255.0"}
  {"mode":"user-v2","mode":"user-v2","gateway":"192.168.104.1","netmask":"255.255.255.0"}
  ```
  Em contrapartida, `limactl network list` (sem `--json`) no Lima 2.0.0 emite uma tabela ordenada pelo
  nome com cabeçalho `NAME MODE GATEWAY INTERFACE` na mesma ordem das linhas do `--json`:
  ```text
  NAME       MODE       GATEWAY             INTERFACE
  bridged    bridged    -                   en0
  host       host       192.168.106.1/24    -
  net1       user-v2    192.168.42.1/24     -
  shared     shared     192.168.105.1/24    -
  user-v2    user-v2    192.168.104.1/24    -
  ```
- **Decision**:
  1. Executar `limactl network list --json` e decodificar cada linha.
  2. Se todos os registros tiverem `name != ""` (Lima 2.3.0+), retornar diretamente (1 único processo).
  3. Se algum registro vier com `name == ""` (Lima 2.0.0), executar `limactl network list` (tabela) e
     reconciliar linha a linha exigindo mesma quantidade de entradas e correspondência exata de `mode`,
     IP de `gateway` (ou `-` quando vazio) e `interface` (ou `-` quando vazio). Se a contagem ou
     qualquer linha divergir, retornar erro estruturado de saída ilegível (fail-safe: nunca retornar
     lista parcial nem inventar nomes).
- **Alternatives considered**: Ler `$LIMA_HOME/_config/networks.yaml` diretamente (rejeitado: viola o
  Princípio IV de usar a CLI oficial `limactl` e exigiria parser YAML ou não enxergaria `user-v2`
  embutido que o Lima sintetiza fora do arquivo).

## R2. Input Validation, `yq` Lexer Injection and `--` Separator (`limactl network create`)

- **Finding**:
  - `limactl network create` constrói internamente uma expressão `yq` com o nome da rede. Nomes com
    espaços ou aspas quebram o lexer (`lexer: invalid input text`), `-bad` é interpretado como flag e
    `lima:bad` é gravado literalmente em `networks.yaml`.
  - `limactl network create` aceita qualquer valor em `--mode` quando `--gateway` é informado (por
    exemplo, `--mode foo --gateway 192.168.48.1/24` encerra com `exit 0` e grava `mode: foo`).
  - Tanto `limactl network create` quanto `limactl network delete` nas versões 2.0.0 e 2.3.0 aceitam o
    separador `--` antes do nome posicional (`limactl network create --mode=user-v2 --gateway=... --
    <name>` e `limactl network delete --force -- <name>`).
- **Decision**:
  - Validar `Name` com `lima.ValidateName` (`^[A-Za-z0-9]+(?:[._-][A-Za-z0-9]+)*$`, até 76 caracteres),
    bloqueando espaços, `:`, aspas, barras e `-` inicial.
  - Validar `Mode` contra o conjunto fechado `{NetworkModeUserV2, NetworkModeShared, NetworkModeHost,
    NetworkModeBridged}`.
  - Para `bridged`, exigir `Interface` vazia de espaços, satisfazendo `^[A-Za-z0-9][A-Za-z0-9._-]{0,14}$`
    (compatível com `IFNAMSIZ - 1` = 15 bytes no Linux e nomes como `br0` ou `en0`) e `Gateway == ""`.
  - Para `user-v2`, `shared` e `host`, exigir `Interface == ""` e `Gateway` validado via `net/netip`
    (ver R3).
  - Sempre passar `--` antes do nome da rede na execução.

## R3. Gateway CIDR Validation and Subnet Overlap Detection (`net/netip`)

- **Finding**: `limactl network create` aceita sub-redes duplicadas ou sobrepostas com redes já
  existentes e aceita o endereço de rede (`192.168.48.0/24`) como gateway, gerando configuração
  inválida para o daemon DHCP/bridge na subida da VM.
- **Decision**: Usar exclusivamente `net/netip` da biblioteca padrão do Go (Princípio II — sem novas
  dependências):
  1. `prefix, err := netip.ParsePrefix(gateway)`: deve ser válido e IPv4 (`prefix.Addr().Is4()`).
  2. Comprimento do prefixo (`prefix.Bits()`): entre `8` e `30` (`/8` a `/30`), garantindo que existam
     endereços de host utilizáveis para o gateway e para o DHCP das VMs.
  3. Endereço de host válido: `addr := prefix.Addr()` deve ser estritamente maior que o endereço de
     rede (`prefix.Masked().Addr()`) e estritamente menor que o endereço de broadcast da sub-rede.
  4. Detecção de sobreposição (`prefix.Overlaps(other)`): converter cada rede existente que possua
     `Gateway` e `Netmask` (ou CIDR) em `netip.Prefix` e bloquear a criação se `prefix.Overlaps(other)`
     for verdadeiro para qualquer rede existente ou para a sub-rede reservada `192.168.5.0/24` (usada
     pela rede *user-mode* padrão do Lima).

## R4. Network Modes, Privileges and Linux Lima 2.0.0 vs 2.3.0 Compatibility

- **Finding**:
  - **`user-v2`**: 100% em espaço de usuário, sem `sudo`, disponível e estável no Linux e macOS em
    ambas as versões (2.0.0 e 2.3.0). Permite comunicação VM-a-VM por `lima-<instância>.internal.` e
    desabilita a rede *user-mode* padrão (`192.168.5.0/24`).
  - **`shared`, `host`, `bridged`**: exigem `/etc/sudoers.d/lima` gerado por `limactl sudoers` (que faz
    *whitelist* explícita de cada rede e do `sha256` do helper; portanto precisa ser atualizado sempre
    que `networks.yaml` muda).
  - **Diferença crítica no Linux entre 2.0.0 e 2.3.0**: no Lima **2.3.0**, `shared`, `host` e `bridged`
    são suportados no Linux (como recurso experimental para QEMU via `lima-privileged-net` +
    `dnsmasq`). Porém, no Lima **2.0.0** em Linux, conectar uma instância a `lima: shared`, `lima: host`
    ou `lima: bridged` faz a validação do Lima falhar com:
    `field networks[i].lima is only supported on macOS right now`, impedindo até `limactl edit` e faz
    `limactl list --json` reportar erro na instância.
- **Decision**:
  - No **Network Manager**, permitir criar redes nos 4 modos (`user-v2` padrão, `shared`, `host`,
    `bridged`) e exibir notas operacionais claras para cada modo, incluindo a necessidade de atualizar
    `/etc/sudoers.d/lima` com `limactl sudoers` nos modos privilegiados e, no Linux com Lima < 2.3.0, o
    aviso de que esses modos só podem ser conectados a instâncias Linux a partir do Lima 2.3.0.
  - No diálogo **Edit** de uma instância em host Linux com Lima anterior à **2.3.0** (ou versão
    desconhecida), desabilitar a marcação de redes `shared`, `host` e `bridged` não conectadas (com o
    motivo explícito `"requires Lima 2.3.0 or later on Linux"`), mantendo redes já conectadas
    desmarcáveis para permitir correção.

## R5. Delete Safety (`--force` Required by Lima; Built-in and Referenced Networks Protected)

- **Finding**: Em 2.0.0 e 2.3.0, `limactl network delete` sem `--force` sempre falha com
  `` `limactl network delete` currently always requires `--force` ``. Com `--force`, o Lima:
  1. permite excluir as redes padrão (`user-v2`, `shared`, `host`, `bridged`);
  2. permite excluir uma rede que está conectada a uma instância (`Running` ou `Stopped`);
  3. quando uma rede referenciada por uma instância é excluída, `limactl list --json` passa a emitir
     `level=warning msg="instance 'vm1' has errors" errors="[network 'net1' is not defined]"` no
     `stderr` e **zera todo o campo `config` da instância** no JSON (`config.os == ""` e
     `config.networks == null`)!
- **Decision**:
  - Passar `--force` no `limactl network delete --force -- <name>` somente porque a CLI do Lima o exige
    incondicionalmente, compensando com 4 barreiras na aplicação (Princípio I e V):
    1. **Redes padrão protegidas**: `IsBuiltInNetwork(name)` (`user-v2`, `shared`, `host`, `bridged`)
       bloqueia `Delete` permanentemente.
    2. **Inventário completo e conhecido**: `Delete` exige `InstancesKnown == true` **e** que todas as
       instâncias observadas tenham `NetworksKnown == true` (pois uma instância cuja configuração não
       pôde ser lida pode referenciar a rede).
    3. **Sem referências nem edições ativas**: `Delete` é bloqueado se qualquer instância referenciar
       `lima: <name>` em `Networks` ou se qualquer operação ativa estiver anexando `<name>`
       (`RequireNetworks`), listando as instâncias e orientando a desconectar em **Edit** antes.
    4. **Confirmação e revalidação**: exigir digitação exata do nome da rede no diálogo de confirmação e
       revalidar novas listagens de redes e de instâncias imediatamente antes de executar o comando.
- **Pillar resolution**: Segurança e Robustez prevalecem; como excluir uma rede referenciada faz o Lima
  invalidar o `config` inteiro da instância, bloquear a exclusão enquanto houver qualquer referência ou
  incerteza no inventário impede quebra silenciosa de VMs.

## R6. Attaching and Detaching Networks via `config.networks` and `limactl edit --set`

- **Finding**:
  - Em 2.0.0 e 2.3.0, `limactl list --json` decodifica `config.networks` como uma lista de objetos:
    ```json
    [
      {
        "lima": "net1",
        "macAddress": "52:55:55:00:02:16",
        "interface": "lima0",
        "metric": 100
      }
    ]
    ```
    Entradas configuradas fora do `limactl network` podem trazer `socket`, `vzNAT` (`true`) ou `vnl`
    (depreciado) em vez de `lima`.
  - `limactl edit --tty=false --set` e `limactl rename --tty=false --set` aceitam:
    - conectar: `.networks = (.networks // []) + [{"lima": "<network>"}]`
    - desconectar: `del(.networks[] | select(.lima == "<network>"))`
  - Testado em 2.0.0 e 2.3.0 com YAML contendo outra rede com `macAddress`, `interface` e `metric`
    personalizados: os campos personalizados das redes não alteradas são preservados integralmente.
- **Decision**:
  - Decodificar `config.networks` em `lima.Instance.Networks` (`[]InstanceNetwork`) e
    `NetworksKnown` (`entry.Config.OS != ""`).
  - Estender `lima.EditRequest` com `AttachNetworks []string` e `DetachNetworks []string`, validando
    todos os nomes com `ValidateName` e sem interseção/duplicatas.
  - Diferente de discos (regra "um disco, uma instância" da `020`), **uma mesma rede pode ser conectada
    a múltiplas instâncias**; portanto `Edit` não bloqueia redes já usadas por outras VMs.

## R7. Third Details Tab (`Network`) and Top Bar Layout

- **Finding**:
  - A especificação `019-instance-tabs` criou `detailTabs` em `internal/ui/details_tabs.go` com
    **Overview** e **Storage**, deixando registrado que a especificação `018` acrescentaria a aba
    **Network**.
  - A barra de abas usa `container.NewHBox()` com botões compactos (`Overview`, `Storage (N)`).
    Adicionar a terceira aba `Network` (ou `Network (N)` quando a instância possui redes adicionais em
    `Networks`) soma ~`90 px` na linha de abas, cabendo com folga nos ~`420 px` do painel direito em
    `800 × 600` e mantendo exatamente a mesma altura de `heightOf{reference: overview}` (zero mudança na
    altura vertical do quadro).
  - Na barra superior (`internal/ui/environment_bar.go`), o botão **Networks** (` topBarButtonSize =
    32 px`) ao lado de **Disks** adiciona apenas ~`36 px` ao cabeçalho, mantendo folga ampla em
    `800 × 600`.
- **Decision**:
  - Estender `detailTabs` para 3 abas (`Overview`, `Storage`, `Network`) e criar
    `internal/ui/details_network.go` (`networkView`) exibindo em duas colunas: à esquerda `Networks`
    (cada rede configurada em `instance.Networks` com `lima:<name>` ou tipo, interface no convidado e
    MAC, ou `Default user-mode (192.168.5.0/24)` quando nenhuma rede adicional está configurada) e à
    direita `Host SSH access` e `Guest hostname`.
  - Adicionar `TargetNetwork TargetType = "Network"` no `Tracker` e na **Activity**, isolando operações
    de rede de instâncias e discos de mesmo nome.

## R8. Network Modes for the Details Panel (found during implementation)

- **Finding**: `config.networks` informa somente o nome da rede (`lima: <name>`), não o modo. Sem o
  modo não é possível cumprir o FR-015 (avisos de `user-v2` e de modos privilegiados) nem dizer o que
  acontece com a rede *user-mode* padrão em redes personalizadas.
- **Decision**: O modo das 4 redes padrão é o próprio nome e não exige leitura. Somente quando a
  instância selecionada usa uma rede personalizada, a janela executa `limactl network list` uma vez,
  sob demanda e fora da goroutine da interface, no padrão da contagem de snapshots (`013`). A leitura
  é descartada ao trocar de instância, no **Refresh**, após uma operação de rede e na redescoberta do
  ambiente. Falha de leitura não é repetida pelo polling e não gera afirmação sobre o modo.
- **Alternatives considered**: Ler as redes a cada ciclo de polling (rejeitado: viola o FR-003);
  omitir os avisos de redes personalizadas (rejeitado: descumpre o FR-015).

## R9. Defense in Depth for Deletion

- **Decision**: `lima.NetworkRequest` também recusa excluir as redes padrão, além da regra de
  `inventory`, porque a execução usa `--force`.

## R10. Lima Connection (eth0), Default Route and Root Disk (validation)

- **Finding**: No código-fonte do Lima 2.0.0 e 2.3.0 (`pkg/driver/qemu/qemu.go`,
  `pkg/cidata/cidata.go`, `pkg/limayaml/defaults.go`):
  - a `net0` do QEMU, que é a `eth0` do convidado, é sempre a rede *user-mode* padrão ou, se houver, a
    **primeira** rede `user-v2` de `networks` (`FirstUsernetIndex`). Ela recebe o MAC derivado do
    diretório da instância e a métrica 200; a interface e o MAC informados em `config.networks` para
    essa entrada não são usados;
  - as demais redes (`shared`, `host`, `bridged` como `tap` no Linux 2.3.0, `user-v2` extras,
    `socket`) entram como `net1` em diante, com métrica 100 por padrão, e por isso levam a rota padrão;
  - não há opção para remover a `eth0`: é por ela que o Lima faz SSH e encaminhamento de portas.
  - `limactl edit` aceita duas `user-v2` na mesma instância nas duas versões (verificado em
    `LIMA_HOME` isolado); só a primeira vira `eth0`.
- **Decision**: O **Edit** oferece a escolha única **Lima connection (eth0)** e as **Additional
  networks**. Trocar de `user-v2` para a rede padrão é desconectar a `user-v2`; a nova `user-v2` é
  acrescentada ao fim da lista, e por isso a troca é recusada enquanto outra `user-v2` continuar
  conectada. A aba **Network** mostra a `eth0` primeiro, com métrica 200, e a métrica das demais. O
  disco raiz é exibido como item fixo, pois o Lima não tem instância sem ele.
- **Alternatives considered**: Chamar a escolha de "rede primária" (rejeitado: a `bridged` leva a rota
  padrão, então "primária" seria ambíguo); reordenar `networks` para pôr a nova `user-v2` em primeiro
  (rejeitado: reescreveria entradas configuradas fora da aplicação, contra o Princípio IV).

## R11. Scope Review: user-v2 Only (validation)

- **Finding**: Na validação, a `lab-1` com `bridged` não ligou. No computador do responsável faltavam
  três pré-requisitos, todos com root: o helper `lima-privileged-net` (e o restante da instalação em
  `/usr/local`) pertencia a outro uid, `/etc/sudoers.d/lima` não existia, e a *bridge* `br0` não
  existia. O `sudoers` lista cada rede explicitamente, então cada rede privilegiada criada pela
  aplicação o deixaria desatualizado. Os modos `shared`, `host` e `bridged` são experimentais no
  Linux (Lima 2.3.0) e não podem ser testados sem `sudo`.
- **Decision**: A aplicação cria e conecta somente redes `user-v2`, que não exigem root e são estáveis
  desde o Lima 2.0.0. As redes privilegiadas criadas pela CLI continuam listadas e detalhadas, podem
  ser excluídas quando sem uso (excluir não exige root) e, no **Edit**, apenas desconectadas.
- **Pillar resolution**: Segurança e Simplicidade prevalecem: verificar a preparação exigiria código
  específico por sistema operacional (dono de arquivos, `sudoers`, *bridges*, `dnsmasq`), sem poder ser
  validado automaticamente, para um recurso experimental.
- **Alternatives considered**: Manter os quatro modos com verificação prévia (`limactl sudoers
  --check` e existência da *bridge*) — rejeitado pela complexidade e por não ser testável; remover todo
  o gerenciamento de redes — rejeitado porque `user-v2` entrega comunicação entre VMs sem root.
- **Removed**: `ValidateInterfaceName`, `CheckNetworkInterface`, o seletor de modo e o campo de
  interface do formulário, e a lista **Additional networks** para conectar redes privilegiadas.

## R12. A Second user-v2 Network Keeps the Instance from Starting

- **Finding**: Em `pkg/driver/qemu/qemu.go` (2.0.0, 2.3.0 e `master` em 2026-12-03), uma rede
  `user-v2` que não é a primeira recebe o `-device` dentro do ramo de `usernet` e de novo ao fim do
  laço. Com o Lima 2.3.0, uma instância com `user-v2` e outra `user-v2` não liga:
  `qemu-system-x86_64: -device virtio-net-pci,netdev=net2,...: Property 'virtio-net-device.netdev'
  can't take value 'net2', it's in use`. No 2.0.0, a criação da instância de teste falhou antes, pelo
  pacote incompleto já registrado em *Known Limitations*; o trecho de código é o mesmo.
- **Decision**: A aplicação conecta uma só `user-v2`, como `eth0`. Uma segunda, configurada pela CLI,
  é apontada em **Instance information** e oferecida no **Edit** para ser desconectada.
- **Topologia proxy + rede privada sem root**: todas as VMs na mesma `user-v2` personalizada (a
  "privada", com `eth0` nela); o proxy é exposto pelo encaminhamento de portas do Lima, inclusive para a
  rede local com `hostIP: 0.0.0.0`, e as demais VMs não têm portas encaminhadas. Duas interfaces
  separadas no proxy exigem hoje uma rede privilegiada (`bridged` ou `shared`) pela CLI. O
  encaminhamento de portas está fora desta especificação.

## R13. The Gateway of a user-v2 Network Is Set by Lima (validation)

- **Finding**: Em `pkg/networks/usernet/config.go` e `gvproxy.go` (2.0.0 e 2.3.0), o Lima tira de
  `gateway` + `netmask` somente a sub-rede: o gateway e o DNS são sempre o 2º endereço
  (`GatewayIP`), e o 1º vai para uma instância. Comprovado com o Lima 2.3.0 em `LIMA_HOME` isolado:
  - com `--gateway=192.168.42.1/24`: VM `192.168.42.1/24`, `default via 192.168.42.2`, DNS
    `192.168.42.2`;
  - com `--gateway=10.0.0.0/24` (o endereço da própria sub-rede): a VM ligou com `10.0.0.1/24`,
    `default via 10.0.0.2`, DNS `10.0.0.2`, `lima-gw.internal` → `10.0.0.1`, `host.lima.internal` →
    `10.0.0.2` e acesso à internet (HTTP 200). O Lima 2.0.0 também cria a rede assim.
- **Decision**: O formulário pede **Subnet (CIDR)**, com o endereço da rede (ex.: `10.0.0.0/24`), e
  mostra **Gateway and DNS (set by Lima)** preenchido com o 2º endereço, sem edição. O comando usa a
  própria sub-rede (`--gateway 10.0.0.0/24`). Lista e detalhes mostram a sub-rede e o gateway real; o
  valor `gateway` informado pelo Lima, que não é o gateway da instância, não é exibido.
- **Alternatives considered**: Campo de gateway editável (rejeitado: o Lima ignora o valor) e
  `--gateway` com o 1º endereço (rejeitado: parece o gateway e é o IP da primeira instância).
- **Superseded**: a validação de "endereço de host" do R3 vale agora para a sub-rede: o endereço MUST
  ser o da rede, com prefixo de `/8` a `/30`.

## R14. Race Detector in the Interface Tests (quality gate)

- **Finding**: Em 2026-12-03, `internal/ui` levava 75 s sem `-race` e 633 s com ele (545 s antes
  desta funcionalidade), passando do limite padrão de 10 minutos do `go test`. São 325 testes que
  abrem 281 janelas do Fyne, em sequência: o estado global do Fyne impede `t.Parallel`. Só
  `TestNewWindowRunsInTheBackground` usa goroutines reais; os demais usam o despachante dos testes,
  que executa tudo na goroutine do teste.
- **Decision** (aprovada pelo responsável em 2026-12-03): `make test` roda com `-race` todos os
  pacotes, exceto `internal/ui`; em `internal/ui`, roda com `-race` os testes que usam goroutines
  reais (`UI_RACE_TESTS`) e o restante sem ele. A cobertura das duas execuções é unida em
  `coverage.out`.
- **Constitution**: O Princípio VI exige `-race` nos testes de concorrência; eles continuam com ele.
  Um teste novo de interface que use goroutines reais MUST entrar em `UI_RACE_TESTS`.
- **Alternatives considered**: Aumentar o timeout (não reduz o tempo); dividir `internal/ui` em
  vários pacotes para paralelizar (reorganização grande sem requisito).

## R15. Address of the Instance (validation)

- **Finding**: `limactl list --json` (2.3.0) tem um campo `network` no nível da instância, mas ele
  repete `config.networks` (nome, MAC da configuração, interface e métrica) e não traz o IP. O IP da
  `eth0` é dado por DHCP (`user-v2`) ou fixo (`192.168.5.15` na rede padrão), e só o convidado sabe o
  de cada interface. `ip -4 addr` funciona no Debian (iproute2) e no Alpine (BusyBox, que não tem
  `ip -o`).
- **Decision**: `lima.Client.GuestAddresses` executa `limactl shell --start=false --workdir=/ <name>
  ip -4 addr` (somente leitura, nunca inicia a instância) e aceita apenas linhas bem formadas, sem o
  loopback. A janela pergunta uma vez por seleção de uma instância Linux ligada, de novo no
  **Refresh** e quando o estado muda; nunca no polling. Sem resposta, mostra `IP not available`.
- **Gateway**: o da rede padrão é `192.168.5.2` e o de uma `user-v2` é o 2º endereço da sub-rede
  (research R13), calculados sem perguntar ao convidado.
