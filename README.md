# Lima Desktop

Aplicação desktop open source para administração de máquinas virtuais gerenciadas pelo
[Lima](https://lima-vm.io/).

## Status

Em desenvolvimento inicial, sem versão publicada. O gerenciamento, a criação, a edição, a clonagem e os
snapshots de instâncias e o gerenciamento de discos e de redes do Lima estão implementados.

## Features

- Diagnóstico do ambiente Lima, com orientação de instalação quando falta um pré-requisito. A
  aplicação não instala nada nem altera o sistema.
- Lista das instâncias, atualizada automaticamente, inclusive com as mudanças feitas pela CLI do
  Lima.
- Detalhes de cada instância: estado, cartões com CPUs, memória, disco e a rede conectada (a da
  conexão do Lima, com `+N` quando há outras; `Default` é a rede *user-mode* padrão), problemas
  reportados pelo Lima, os botões **Shell**, **Console**, **Display** e **CLI** logo abaixo dos
  cartões e um quadro em abas. **Overview** mostra sistema operacional, arquitetura, driver, usuário do
  convidado, acesso SSH gerenciado pelo Lima, proteção contra exclusão, diretório e tela;
  **Storage** mostra snapshots, discos adicionais (com o caminho no convidado) e pastas do
  computador compartilhadas, com o disco raiz; **Network** mostra cada interface da instância, a conexão
  do Lima (`eth0`) primeiro, com a rede, a sub-rede, o IP (lido do convidado enquanto ligada), o
  gateway, o acesso SSH, o *hostname* e, a partir do Lima 2.1.0, as portas encaminhadas ao vivo pelo
  Lima (**Forwarded ports**, com aviso em **Instance information** quando alguma porta está exposta
  fora de `127.0.0.1`). Os títulos informam quantos discos (com o raiz) e interfaces de rede (com a
  `eth0`) há.
- Ver acima da lista quantas instâncias há, em execução e paradas, e, com o monitoramento do
  computador habilitado, o uso de CPU, memória e disco de cada instância em execução abaixo do seu
  nome, medido pelo computador (sem acessar as VMs), com barras amarelas a partir de 80% e vermelhas
  a partir de 90%.
- Acompanhar o consumo atual de uma instância Linux pelo ícone de monitoramento da barra de ações
  (desabilitado por padrão): a tela **Instance monitoring** mostra nome, sistema, driver, vCPUs e
  estado, barras de uso de CPU, memória e sistema de arquivos raiz (com o espaço disponível), as
  taxas de leitura/escrita de disco e RX/TX de rede e o uptime.
- Acompanhar os recursos do computador pelo botão **Resources** da barra superior (disponível
  mesmo sem instâncias ligadas): o cartão **Host overview** mostra barras de uso de CPU, memória e
  armazenamento do Lima e, no Linux, as taxas de leitura/escrita dos discos físicos e de RX/TX das
  interfaces físicas. O monitoramento do computador e o das instâncias são habilitados, e o intervalo
  de coleta (`2`–`60 s`) é ajustado, em **Settings → Monitoring**; os botões de monitoramento ficam
  verde escuro enquanto habilitados
  (preferências persistidas, sem banco de dados e sem agentes nas VMs).
- Criar instâncias pelo botão **New instance**, a partir dos modelos do Lima que o computador pode
  executar, com nome e recursos editáveis. Os valores iniciais são 1 vCPU, 2 GiB de memória e
  10 GiB de disco; a memória inicial pode ser menor em computadores com pouca RAM. Por padrão a
  instância não acessa pastas do
  computador; a pasta pessoal pode ser compartilhada somente para leitura. O local da instância e o
  comando equivalente são mostrados antes de criar. Para modelos que exigem uma imagem local,
  como o Windows 11, **Installation image** permite escolher o arquivo no computador. A criação
  fica indisponível até que o arquivo seja legível. O diálogo informa a arquitetura exigida e,
  para Windows 11, indica o download oficial do ISO em inglês dos Estados Unidos.
- Editar nome, CPUs, memória, disco (sem diminuir) e o compartilhamento da pasta pessoal de
  instâncias desligadas pelo botão **Edit**, preservando pastas configuradas fora da aplicação
  quando o compartilhamento não é alterado. Para renomear uma instância protegida, desproteja-a
  antes.
- Clonar instâncias desligadas pelo botão **Clone**, escolhendo o nome da cópia e, se desejar,
  iniciando-a em seguida. A cópia leva o disco inteiro, com os snapshots, e nasce sem proteção
  contra exclusão; a original não é alterada, e há aviso quando o espaço livre pode não bastar.
  No Lima 2.3.0 ou posterior, cada disco adicional ganha uma cópia independente, com os dados e o
  mesmo ponto de montagem no convidado. Imagens que dependem de outros arquivos não são copiadas.
  O diálogo mostra os nomes, os pontos de montagem e os comandos equivalentes. A **Activity** acompanha as etapas e
  orienta como remover as cópias que ficaram após uma falha.
  Em convidados Linux, **Reset guest identity on first start** dá à cópia um novo identificador de
  máquina e novas chaves de host SSH. Não é um `sysprep` completo: usuários, arquivos e credenciais
  continuam copiados.
- Criar, aplicar e excluir snapshots de instâncias desligadas pelo botão **Snapshots** (recurso
  experimental do Lima). **Apply** e **Delete** pedem confirmação e exigem instância desprotegida.
  Snapshots ficam dentro do disco da instância e não são cópia de segurança. Os detalhes da
  instância desligada mostram, na aba **Storage**, quantos snapshots ela tem (**Snapshots**), e o botão fica destacado
  quando há algum.
- Gerenciar discos do Lima (`limactl disk`) pelo botão **Disks** da barra superior: listar, criar
  (em GiB inteiros), redimensionar (somente aumentar), excluir e destravar. Disco travado por uma
  instância não é redimensionado nem excluído; **Unlock** só vale para travas deixadas por uma
  instância parada, e **Delete** exige digitar o nome e é bloqueado enquanto alguma instância
  ainda anexa o disco. Anexar e desanexar discos adicionais é feito no **Edit** da instância
  desligada. **Disks** e a aba **Storage** da instância mostram o ponto de montagem configurado.
  O formato do disco é o que o Lima informa.
- Um disco pertence a uma instância por vez. **Clone** fica indisponível para instâncias com discos
  adicionais quando a versão do Lima é anterior à 2.3.0 ou desconhecida. Em versões anteriores à
  2.3.0, o nome de um disco é limitado a 11 caracteres, porque o convidado formataria um disco
  de nome maior a cada inicialização.
- Gerenciar redes do Lima (`limactl network`) pelo botão **Networks** da barra superior: listar e
  criar redes `user-v2` (VMs na mesma rede se alcançam como `lima-<nome>.internal`, sem root) e
  excluir. O gateway é validado e não
  pode sobrepor outra rede do Lima. As redes padrão e as redes ligadas a alguma instância não são
  excluídas; a exclusão exige digitar o nome. No **Edit** da instância desligada, **Lima connection
  (eth0)** escolhe entre a rede *user-mode* padrão e uma `user-v2`; redes de outros modos conectadas
  pela CLI só podem ser desconectadas. As outras entradas de `networks` não são alteradas.
- Proteger instâncias contra exclusão, na criação ou depois (**Protect** e **Unprotect**).
- Iniciar, desligar, reiniciar e excluir instâncias. A exclusão é confirmada pela digitação do nome
  e nunca é forçada.
- Área **Activity**, no rodapé, com as operações em andamento e as 50 mais recentes da sessão. A
  divisória ajusta a altura, também pelas setas quando tem o foco. Na criação, no início, no
  reinício e no desligamento, mostra cada etapa informada pelo Lima, como o download da imagem, as
  fases do boot e o desligamento forçado, com a sua duração; após o sucesso, **Show steps** as
  exibe de novo. A partir do Lima 2.1.0, também reconhece inícios e desligamentos em andamento ao
  abrir ou iniciados pelo terminal, e permite desligar uma instância que ainda está iniciando.
- Área **Instance information**, abaixo dos detalhes, com o que pode causar dúvidas sobre a
  instância selecionada: motivos das ações indisponíveis, problemas informados para ela, pastas do
  computador que ela alcança e avisos sobre recursos, recuperação e convidados Windows e FreeBSD. O
  que foi feito fica na **Activity**.
- Comandos equivalentes da CLI do Lima, prontos para copiar, no botão **CLI**.
- Abrir uma sessão interativa numa instância em execução com **Shell**. A sessão fica em uma
  janela externa e pode continuar depois que o Lima Desktop é fechado.
- Abrir o console serial (`serial.sock`) de instâncias QEMU em execução ou iniciando com
  **Console**, em uma janela externa independente de rede ou SSH (`Ctrl+]` desconecta sem
  desligar a VM), com o comando `socat` equivalente em **CLI**.
- Usar a interface gráfica de uma instância: a caixa **Graphical display (VNC)** do **Edit** liga a
  tela (instância desligada) e o botão **Display** abre o `remote-viewer` já autenticado, sem
  digitar endereço nem senha. O botão só é habilitado com a instância ligada, a tela ativa e o
  visualizador instalado, e os motivos aparecem em **Instance information**, com aviso quando o
  convidado não tem driver de vídeo. A resolução é escolhida dentro do convidado.
- Identidade visual própria, com tema claro, escuro ou o do sistema (escolhidos pelos três ícones
  na barra superior), diálogo **Settings** (engrenagem, reunindo o **Troubleshoot**) e diálogo
  **Help** (`?`) com legenda dos ícones e atalhos de teclado.
- Uma única cópia da aplicação por usuário. Fechá-la nunca interrompe uma máquina virtual.

## Requirements

| Requirement | Version |
|---|---|
| Linux AMD64 | Única plataforma suportada nesta versão |
| [Lima](https://lima-vm.io/docs/installation/) | 2.0.0 ou mais recente; validado até 2.3.0 |
| [QEMU](https://www.qemu.org/download/) | 6.2.0 ou mais recente (recomendado) |

macOS e Windows são considerados na arquitetura, mas ainda serão validados em especificações
próprias.

## Usage

Ainda não há pacote para instalação. Para executar a partir do código são necessários o Go 1.27 e os
[pré-requisitos do Fyne](https://docs.fyne.io/started/quick/):

```sh
go run ./cmd/lima-desktop
```

### Window Icon

Em sessões Wayland, o ícone da janela e da barra de tarefas vem de um atalho de aplicativo. O
comando abaixo é opcional e instala, somente para o seu usuário, o ícone e um atalho que não aparece
no menu, informando os arquivos gravados. Na primeira instalação, se a barra de tarefas mostrar um
ícone genérico, saia da sessão e entre novamente:

```sh
make install-icon     # remove com: make uninstall-icon
```

### Keyboard

| Key | Effect |
|---|---|
| Tab / Shift+Tab | Move o foco |
| Up / Down | Muda a instância selecionada na lista |
| Space | Aciona o botão com o foco |
| Enter / Esc | Confirma ou cancela um diálogo |
| Ctrl+R | Atualiza a lista |

Na exclusão e na edição, Enter nos campos não confirma: leve o foco ao botão **Delete** ou **Save**.

O botão **Settings** (ícone de engrenagem na barra superior) abre a seção **Troubleshoot**, com o
local do log, a última falha e a opção de verificar o ambiente novamente. O botão **Help** (`?`)
exibe a legenda dos ícones, os atalhos e o link da documentação do Lima. O log fica apenas no
computador, em `$XDG_STATE_HOME/lima-desktop/` ou `~/.local/state/lima-desktop/`.

## Known Limitations

- Sem suporte a leitor de tela: o recurso do Fyne ainda é experimental.
- Na edição de instâncias existentes, altera CPUs, memória, disco e compartilhamento da pasta
  pessoal; opções avançadas e modelos próprios continuam pela CLI do Lima.
- Discos: não importa discos existentes (`limactl disk import`), não escolhe o formato na criação
  e só anexa discos ao editar instâncias existentes, não ao criá-las.
- Redes: cria e conecta somente redes `user-v2`, uma por instância. Os modos `shared`, `host` e
  `bridged` exigem root e são configurados pela CLI do Lima (no Linux, Lima 2.3.0 ou posterior, onde
  são experimentais). O Lima não liga uma instância com duas redes `user-v2`. Não edita uma rede
  existente (o Lima não oferece o comando), só conecta redes ao editar instâncias existentes e não
  configura encaminhamento de portas. Se uma rede usada por uma instância for excluída fora da aplicação, o Lima deixa
  de informar a configuração dela, e a correção é feita pela CLI do Lima.
- Não escolhe o local das instâncias: elas ficam no diretório do Lima (`~/.lima`, ou o indicado pela
  variável `LIMA_HOME`).
- Com o pacote oficial do Lima 2.0.0, que vem incompleto, não é possível criar instâncias; atualize
  para o 2.0.1 ou posterior.
- Os modelos de FreeBSD e Windows são oferecidos, mas não são validados neste projeto.
- A abertura automática de **Shell** no Linux depende de `xdg-terminal-exec` com terminal
  configurado, GNOME Terminal ou Konsole. Sem um deles, copie o comando em **CLI**.
- O **Console** serial está disponível apenas para instâncias QEMU no Linux enquanto o socket
  `serial.sock` existir; fazer login na VM pelo console exige senha configurada previamente ou
  modo de recuperação.
- O sistema operacional detalhado aparece somente enquanto a instância está em execução.
- Encerrar o processo por um sinal, como `Ctrl+C` no terminal, não pede confirmação. As operações
  em andamento continuam no Lima.

## Project Rules

| Document | Content |
|---|---|
| [`.specify/memory/constitution.md`](.specify/memory/constitution.md) | Princípios obrigatórios de segurança, arquitetura, qualidade, documentação e governança |
| [`docs/architecture.md`](docs/architecture.md) | Estrutura vigente do repositório, responsabilidades e dependências entre pacotes |
| [`specs/`](specs/) | Especificações, planos e tarefas por funcionalidade |

## Development

Os pré-requisitos e o guia de preparação estão em
[`specs/001-instance-manager/quickstart.md`](specs/001-instance-manager/quickstart.md).

| Command | Content |
|---|---|
| `make check` | Formatação, análise, testes, integração com o Lima e vulnerabilidades |
| `make sonar` | Análise no SonarQube do projeto; exige `SONAR_TOKEN` no ambiente |
| `make verify` | `check` seguido de `sonar`; deve passar antes de integrar na `dev`, na `stg` ou na `main` |

## Branches

| Branch | Role |
|---|---|
| `NNN-nome` | Funcionalidade: sai da `dev` e volta para a `dev` |
| `dev` | Integração |
| `stg` | Homologação: recebe somente a `dev` |
| `main` | Produção: recebe somente a `stg` e guarda as tags de versão |

## License

Distribuído sob a [Apache License 2.0](LICENSE).
