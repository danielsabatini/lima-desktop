# Changelog

Todas as mudanças visíveis ao usuário são registradas neste arquivo.

O formato segue [Keep a Changelog 1.1](https://keepachangelog.com/en/1.1.0/), e o projeto adota
[Semantic Versioning 2.0](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Todos os diálogos próprios do aplicativo (**Settings**, **Help**, **CLI commands**, detalhes
  da **Activity**, confirmações, **Edit**, **New instance**, **Clone**, **Snapshots**, **Disks**,
  **Networks**, **Resources** e **Instance monitoring**) seguem o padrão Flat Editorial, com botão
  de fechar no cabeçalho, ações alinhadas à direita no rodapé e comandos/caminhos em faixa suave.
  **Settings**, **Edit**, **New instance**, **Disks** e **Networks** usam submenus ou listas na
  barra lateral esquerda.
- **New instance** começa com 1 vCPU, 2 GiB de memória e 10 GiB de disco. A sugestão de memória
  continua sujeita ao limite de RAM do computador.
- O painel **Activity** exibe selos suaves tingidos com pictogramas originais para cada estado
  (em execução, concluído, aviso e falha), e o estado sem seleção de instâncias, discos e redes
  compartilha o mesmo layout centralizado com ícone neutro.
- Os detalhes da instância ganham o cartão **Connected network**, e **Shell**, **Console**,
  **Display** e **CLI** passam a ficar entre os cartões e as abas, visíveis com qualquer aba. Em
  janelas estreitas os cartões ocupam duas linhas.
- Na aba **Storage**, o disco raiz aparece como `Boot | /`, no formato dos discos adicionais, e
  **Shared folders** fica na primeira linha, ao lado de **Snapshots**.
- A contagem acima da lista usa o separador ` | ` das linhas, e a **Activity** vazia mostra
  `No activity yet` somente na barra do painel.
- Os blocos da janela principal ficam a 8 px uns dos outros e das margens, os botões de acesso à
  instância alinham-se às colunas dos cartões, e os textos dos cartões ficam menores.
- No Lima 2.3.0 ou posterior, **Clone** copia também os discos adicionais e seus dados. As cópias
  usam nomes próprios e mantêm os pontos de montagem no convidado.
- **Disks** mostra o ponto de montagem configurado na instância e identifica o caminho padrão
  quando não há configuração disponível.
- O monitoramento usa telas simples com cartões e barras de uso: **Resources** mostra o cartão
  **Host overview** (**CPU**, **Memory** e **Storage** do Lima) e o novo ícone de monitoramento da
  barra de ações da instância abre **Instance monitoring**, com nome, sistema, driver, vCPUs e
  estado, **CPU**, **Memory**, **Storage**, taxas de disco e rede e uptime. O monitoramento é
  habilitado somente em **Settings → Monitoring**: com ele desabilitado, cada tela mostra uma nota e
  o botão **Open Settings**, e os botões de monitoramento ficam verde escuro quando habilitados.
- Os botões de ícone da barra de ações da instância seguem o padrão da barra superior: sem fundo,
  cinza quando indisponíveis e verde escuro quando a função está ligada (snapshots, monitoramento).

### Removed

- A aba **Monitoring** dos detalhes da instância, substituída pela tela **Instance monitoring**.
- Os gráficos de histórico ao clicar nas métricas e o campo **History retention** de
  **Settings → Monitoring**.
- **Host CPU**, **Host memory** e **Host disk used** da instância, **Load average**, **Swap**,
  **Kernel**, **Network total**, **Last updated** e o cartão **Instances summary** de **Resources**.

### Fixed

- O checkbox **Enable host monitoring** / **Enable instance monitoring** passou a marcar no primeiro
  clique, e os títulos das métricas não ficam mais sobrepostos aos valores.
- Os detalhes de uma operação de disco não mostram mais o estado de uma instância de mesmo nome.
- Um disco só pode ser anexado a uma instância pelo **Edit**; discos já compartilhados são
  sinalizados e podem ser desanexados.
- Com Lima anterior à 2.3.0, a aplicação não cria nem anexa discos com mais de 11 caracteres no
  nome, que o convidado formataria a cada inicialização, e avisa sobre os já anexados.
- **Clone** fica indisponível para instâncias com discos adicionais: a cópia compartilharia os
  discos da original.

### Added

- A lista de instâncias mostra acima `<N> instances · <R> running · <S> stopped` e, com **Host
  monitoring** habilitado, **CPU**, **Memory** e **Storage** de cada instância em execução,
  medidos pelo computador sem acessar as VMs, com barras amarelas a partir de 80% e vermelhas a
  partir de 90%.

- No Linux, o cartão **Host overview** de **Resources** mostra **Disk read**, **Disk write**,
  **Network RX** e **Network TX** do computador, somando só discos físicos e interfaces físicas
  (sem partições, dispositivos virtuais, bridges, VMs, containers e VPN).
- Consumo no computador hospedeiro atribuível por instância na aba **Monitoring** (**Host CPU** em
  `% of host · CPUs` e **Host memory** via PSS sem dupla contagem de páginas compartilhadas, com
  gráficos sob demanda e classificação explícita `Exact`/`Partial`/`Estimated`/`Not available` a
  partir de arquivos PID validados do Lima e da árvore de processos do usuário, inclusive em
  convidados não-Linux em execução) e consumo agregado efetivo das instâncias em execução em
  **Resources** (identificado como `Partial` quando alguma VM em execução não possuir medição
  completa).
- Atividade de disco e rede na aba **Monitoring** (**Storage I/O** em `B/s`–`GiB/s` sem dupla contagem
  de partições, **Network I/O** em `bps`–`Gbps` e **Network total** desde o boot sem loopback nem
  interfaces de containers/bridges), histórico limitado em memória sem persistência entre execuções,
  abertura de gráficos temporais sob demanda ao clicar ou acionar por teclado em métricas da VM
  (incluindo uso por vCPU em **Guest CPU**) e do computador (**Host CPU** e **Host memory** sobre
  **Resources**), com lacunas reais sem interpolação e retenção consultável após desligar a instância;
  e configuração validada de intervalo (`2`–`60 s`, padrão `5 s`) e retenção (`5`–`60 min`, padrão
  `15 min`) em **Settings → Monitoring**.
- Monitoramento local de recursos somente leitura (desabilitado por padrão, sem agentes nas VMs e
  sem privilégios elevados): botão **Resources** na barra superior com consumo do computador (CPU,
  memória e armazenamento do Lima) e resumo consolidado dos recursos configurados nas instâncias em
  execução; aba **Monitoring** nos detalhes da instância com uso atual da VM Linux selecionada (CPU %,
  load average, memória, swap, sistema de arquivos raiz, kernel, uptime e espaço real ocupado no
  disco do computador); e seção **Monitoring** em **Settings** com persistência de preferências.
- Exibição ao vivo das portas encaminhadas pelo Lima (**Forwarded ports**) na aba **Network** de
  instâncias em execução (a partir do Lima 2.1.0, usando `limactl watch`), em formato compacto
  (`8080:8080(tcp), 5353:5353(udp)`), com falhas de encaminhamento e aviso em **Instance information**
  quando uma porta está exposta para a rede local (`0.0.0.0` / `[::]`).
- Gerenciamento de redes do Lima pelo botão **Networks** da barra superior: lista, cria redes `user-v2`
  (sem sobreposição de sub-redes, sem root) e exclui redes de `limactl network`, com comando equivalente da CLI. As redes padrão e as redes em uso não são
  excluídas.
- Seção **Networks** no **Edit** de instâncias desligadas: **Lima connection (eth0)** escolhe entre
  a rede *user-mode* padrão e uma `user-v2`; redes de outros modos conectadas pela CLI podem ser
  desconectadas. As outras entradas e opções de `networks` não são alteradas.
- O disco raiz aparece fixo na seção **Disks** do **Edit** e na aba **Storage**.
- Aba **Network** no painel de detalhes, com cada interface da instância (a conexão do Lima, `eth0`,
  primeiro), a rede, a sub-rede, o IP informado pelo convidado, o gateway e o acesso à instância, e avisos sobre redes em **Instance information**.
- Operações de rede na área **Activity**, com o tipo Network.
- Abas **Overview** e **Storage** no painel de detalhes da instância. **Storage** reúne snapshots,
  discos adicionais (inclusive os anexados sem montagem) e pastas compartilhadas, e o título informa
  a quantidade de discos. As abas funcionam pelo teclado.
- Gerenciamento de discos do Lima pelo botão **Disks** da barra superior: lista, cria, redimensiona
  (somente para aumentar), exclui e destrava (somente travas deixadas por uma instância parada)
  discos de `limactl disk`, com comando equivalente da CLI. Discos em uso ou ainda anexados a uma
  instância não são excluídos, e a exclusão nunca é forçada.
- Seção **Additional disks** no **Edit** de instâncias desligadas, para anexar e desanexar discos
  sem alterar as outras entradas e opções de `additionalDisks`. Os discos anexados também aparecem
  em **Instance information**.
- Colunas da área **Activity** passam a ser Time, Type, Name, Action, Status e Duration, com o tipo
  do alvo (Instance ou Disk) separando a instância e o disco que tenham o mesmo nome.
- Botão **Settings** (ícone de engrenagem na barra superior, no lugar da chave inglesa), que abre
  o diálogo modal **Settings** organizado por seções, tendo o **Troubleshoot** como primeira seção
  com o diagnóstico, o local do log e a verificação do ambiente.
- Diagnóstico do ambiente Lima: versão instalada, sistema, arquitetura e diretório de dados.
- Orientação de instalação, com base na documentação oficial, quando o Lima ou o QEMU estão
  ausentes, inacessíveis ou desatualizados.
- Nova verificação do ambiente quando o Lima é removido ou substituído com a aplicação aberta.
- Lista das instâncias do Lima, com estado, recursos alocados e detalhes da instância selecionada.
- Sistema operacional de cada instância: o tipo informado pelo Lima e, nas instâncias Linux em
  execução, a distribuição e a versão informadas pelo próprio sistema.
- Atualização automática da lista, que reflete mudanças feitas pela CLI do Lima, e atualização
  manual, também pelo atalho Ctrl+R.
- Aviso quando a instância selecionada deixa de existir.
- Criação de instâncias a partir dos modelos do Lima, com escolha de recursos, sem acesso a pastas
  do computador por padrão, compartilhamento opcional da pasta pessoal somente para leitura e início
  opcional após criar.
- Seletor **Installation image** na criação de instâncias com modelos que exigem imagem local,
  como o Windows 11. Permite usar o ISO sem movê-lo ou renomeá-lo e explica antes de criar se o
  arquivo está ausente ou inacessível.
- Acompanhamento de inícios e desligamentos em andamento ao abrir a aplicação ou iniciados fora
  dela, a partir do Lima 2.1.0, marcados como "(outside Lima Desktop)".
- Etapas do desligamento na área **Activity**, com aviso e resultado **Forced** quando o Lima
  força o encerramento porque o convidado não respondeu.
- Possibilidade de desligar uma instância que ainda está iniciando, com confirmação própria e
  resultado **Interrupted** para o início.
- Etapas das operações na área **Activity**: download ou uso em cache dos arquivos, preparação do
  disco e fases do boot, com a duração de cada uma e a atual no resumo.
- Edição de instâncias desligadas pelo botão **Edit**: altera CPUs, memória, disco (somente para
  aumentar) e o compartilhamento da pasta pessoal somente leitura, com comando equivalente da CLI e
  acompanhamento na **Activity**.
- Botão **CLI commands** renomeado para **CLI**, com a mesma largura de **Edit**.
- Ação **Shell** abre o terminal externo em uma instância em execução e oferece o comando em
  **CLI**; a **Activity** indica se o pedido de abertura foi entregue ao lançador.
- Renomeação de instâncias desligadas pelo campo **Name** no diálogo **Edit instance** (sozinha ou
  combinada com alterações de recursos/compartilhamento, via `limactl rename`), exigindo
  **Unprotect** antes em instâncias protegidas para evitar perda silenciosa de proteção, com
  acompanhamento **Renaming…** / **Renamed** na **Activity** e seleção automática do novo nome.
- Clonagem de instâncias desligadas pelo botão **Clone** (via `limactl clone`), com nome sugerido,
  aviso sobre disco, snapshots, proteção e espaço livre, opção **Start after cloning**,
  acompanhamento **Cloning…** / **Cloned** na **Activity** e seleção automática da cópia.
- Opção **Reset guest identity on first start** na clonagem de convidados Linux: novo identificador
  de máquina e novas chaves de host SSH no primeiro início da cópia.
- Snapshots de instâncias desligadas pelo botão **Snapshots** (via `limactl snapshot`, experimental
  no Lima): listar, criar, aplicar e excluir, com confirmação para as ações destrutivas, bloqueio em
  instâncias protegidas e acompanhamento na **Activity**. Os detalhes mostram quantos snapshots a
  instância desligada tem, e o botão **Snapshots** fica destacado quando há algum.
- Tela gráfica das instâncias: a caixa **Graphical display (VNC)** no **Edit** e o botão **Display**,
  que abre o `remote-viewer` autenticado por um arquivo de conexão privado (a senha nunca aparece na
  interface, no log nem nos argumentos), habilitado só com os pré-requisitos e com aviso de
  convidado sem driver de vídeo. O campo **Snapshots** passou a mostrar `When stopped` com a
  instância ligada.
- Barra superior redesenhada com o ícone e título **Lima Desktop** à esquerda e controles compactos
  somente ícone à direita (tema **System** / **Light** / **Dark** | **Refresh**, **Troubleshoot**
  com chave inglesa e **Help** com `?`); resumo do ambiente movido para o canto direito da barra da
  **Activity** (`Lima <versão> | <os>/<arch> | ~/.lima`) e valores do quadro de detalhes em negrito
  (`12 pt`).
- Lista de instâncias atualizada com botões compactos (`28 × 28`) somente ícone (`Start`, `Stop` e
  `Restart`, mantendo apenas os aplicáveis habilitados), ícones de estado em formato de VM
  (`Running` preenchido verde-azulado e `Stopped` vazado cinza) e estado exibido na 2ª linha; na
  barra superior dos detalhes, os grupos foram invertidos (`Protect`/`Edit`/`Delete` à esquerda e
  `Start`/`Stop`/`Restart` à direita).
- Detalhes de acesso da instância: exibe **Guest user** e **SSH access** (chave gerenciada pelo
  Lima e endereço/porta quando em execução), acrescenta o comando `ssh -F` copiável em **CLI** e
  informa em **Instance information** que o login pelo **Console** exige senha definida via
  **Shell**.
- Removida a faixa superior redundante `"Instance <name> was deleted"` após exclusão feita pela
  aplicação (o resultado permanece registrado na **Activity**).
- Ação **Console** abre o console serial (`serial.sock`) de instâncias QEMU em terminal externo
  (inclusive durante `Start`, `Restart` ou `Stop` em andamento), com saída limpa em `Ctrl+]` e
  comando `socat` equivalente em **CLI**.
- Barra superior de ações reorganizada para botões somente ícone com cores semânticas (`Start`
  verde-azulado, `Stop` âmbar, `Restart` amarelo, `Delete` vermelho, `Protect`/`Unprotect` e
  `Edit` neutros), e barra dedicada abaixo de **Directory** para **Shell**, **Console** e **CLI**.
- Proteção contra exclusão, na criação ou pelos botões **Protect** e **Unprotect**.
- Área **Instance information** com os motivos das ações indisponíveis, os problemas da instância e
  avisos sobre as pastas alcançadas, os recursos, a recuperação e os convidados Windows e FreeBSD,
  sem mover o restante do painel.
- Explicação no aviso de lista desatualizada quando o Lima não responde.
- Iniciar, desligar e reiniciar instâncias, com confirmação para desligar e reiniciar, tempo
  decorrido, aviso de demora e resultado confirmado pelo Lima.
- Exclusão de instâncias desligadas e não protegidas, confirmada pela digitação do nome. A
  aplicação nunca força a exclusão.
- Indicação de proteção contra exclusão e dos problemas reportados pelo Lima nos detalhes.
- Área **Activity** recolhível e ajustável, com as operações em andamento, o histórico da sessão e o
  diagnóstico das que falharam, no lugar da faixa do painel de detalhes.
- Janela inicial de 1024 × 768, com mínimo de 800 × 600.
- Comandos equivalentes da CLI do Lima para cada ação, prontos para copiar.
- Identidade visual própria: paleta com contraste verificado e ícone original.
- Escolha entre o tema do sistema, claro ou escuro, mantida ao reabrir.
- Painel de detalhes com recursos em destaque, sem necessidade de rolagem.
- Instalação opcional do ícone da janela para o usuário (`make install-icon`).
- Área de solução de problemas, com o local do log e o diagnóstico da última falha.
- Aviso ao fechar a janela com operações em andamento, que continuam sendo executadas pelo Lima.
- Uma única cópia da aplicação por usuário: abrir de novo traz a janela existente para frente.
