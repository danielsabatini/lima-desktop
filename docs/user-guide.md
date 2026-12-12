# User Guide

Guia completo de uso do **Lima Desktop** para administrar máquinas virtuais gerenciadas pelo
[Lima](https://lima-vm.io/) sem perder autonomia na linha de comando.

## Features

### Environment and Instance List

- **Diagnóstico do ambiente:** verifica se o Lima e o driver de virtualização estão disponíveis e
  orienta a instalação oficial quando falta um pré-requisito. A aplicação não instala pacotes nem
  altera o sistema.
- **Lista automática:** atualizada periodicamente em segundo plano, refletindo inclusive mudanças
  feitas pela CLI do Lima (`limactl`).
- **Resumo de inventário e uso:** mostra acima da lista quantas instâncias existem, estão em
  execução e paradas (`N instances | R running | S stopped`). Quando o monitoramento do computador
  está habilitado, exibe abaixo de cada VM em execução o uso de **CPU**, **Memory** e **Storage**
  medido pelo computador (sem acessar as VMs), com barras amarelas a partir de 80% e vermelhas a
  partir de 90%.

### Instance Details

Ao selecionar uma instância, o painel direito mostra estado, cartões de **Allocated CPUs**,
**Allocated memory**, **Allocated disk** e **Connected network** (rede da conexão do Lima `eth0`,
com `+N` quando há outras; `Default` indica a rede *user-mode* padrão), os botões **Shell**,
**Console**, **Display** e **CLI**, e um quadro em abas:

- **Overview:** sistema operacional, arquitetura, driver de virtualização, usuário do convidado,
  acesso SSH gerenciado pelo Lima, proteção contra exclusão, diretório e tela gráfica.
- **Storage:** disco raiz (`Boot | /`), quantidade de snapshots, pastas compartilhadas e discos
  adicionais com seus pontos de montagem no convidado.
- **Network:** cada interface da instância (`eth0` primeiro), rede, sub-rede, IP lido do convidado
  enquanto ligada, gateway, acesso SSH, *hostname* e, a partir do Lima 2.1.0, **Forwarded ports**
  (com aviso em **Instance information** quando alguma porta está exposta fora de `127.0.0.1`).

Abaixo do quadro de abas, a área **Instance information** exibe motivos de ações indisponíveis,
problemas reportados pelo Lima, pastas compartilhadas e avisos operacionais.

### Lifecycle, Creation, Editing, Cloning and Snapshots

Estados da instância e operações disponíveis em cada estado (fonte em
[`diagrams/instance-lifecycle.mmd`](diagrams/instance-lifecycle.mmd)):

```mermaid
stateDiagram-v2
    [*] --> Stopped: Create / Clone
    Stopped --> Running: Start
    Running --> Stopped: Stop
    Running --> Running: Restart
    Broken --> Running: Start (recovery)
    Stopped --> [*]: Delete (unprotected + name typed)

    state Stopped {
        [*] --> Idle
        note right of Idle
            Allowed: Start, Edit, Rename*,
            Clone, Snapshots*, Protect/Unprotect,
            Delete* (*requires unprotected)
        end note
    }

    state Running {
        [*] --> Active
        note right of Active
            Allowed: Stop, Restart, Shell,
            Console (QEMU Linux), Display (VNC),
            Instance monitoring, Protect/Unprotect
        end note
    }
```

- **Ciclo de vida:** iniciar, desligar, reiniciar, proteger/desproteger contra exclusão
  (**Protect** / **Unprotect**) e excluir instâncias (mediante digitação do nome, nunca forçada).
- **Criar instâncias (New instance):** a partir dos modelos suportados pelo computador, com nome e
  recursos editáveis (padrão inicial: `1` vCPU, `2 GiB` de memória — ajustado ao limite de RAM do
  computador — e `10 GiB` de disco). Por padrão, não compartilha pastas do computador; a pasta
  pessoal pode ser compartilhada apenas para leitura. Para modelos com imagem local (como Windows
  11), **Installation image** permite selecionar o arquivo no computador.
- **Editar (Edit):** organizado nos submenus **General**, **Storage**, **Networks** e
  **CLI command**, altera nome, CPUs, memória, disco (somente aumento), tela gráfica VNC,
  compartilhamento da pasta pessoal, discos adicionais e redes de instâncias desligadas,
  preservando pastas customizadas configuradas fora da aplicação quando o compartilhamento não é
  alterado. Renomear uma instância protegida exige desprotegê-la antes. A opção **Graphical display**
  é **VNC** em instâncias QEMU e a **janela nativa do Lima** em instâncias `vz` (macOS); instâncias
  `krunkit` não a oferecem.
- **Clonar (Clone):** copia instâncias desligadas escolhendo o nome da cópia e opcionalmente
  iniciando-a em seguida, levando o disco inteiro e snapshots (e discos adicionais no Lima 2.3.0+).
  Em convidados Linux, **Reset guest identity on first start** gera novo identificador de máquina e
  chaves SSH de host (usuários, arquivos e credenciais continuam copiados).
- **Snapshots:** criar, aplicar e excluir snapshots de instâncias desligadas (recurso experimental
  do Lima; requer instância desprotegida para aplicar ou excluir).

### Disks and Networks

- **Disks:** listar, criar (em GiB inteiros), redimensionar (somente aumentar), excluir (exige
  digitar o nome e desconectar antes) e destravar travas órfãs de instâncias paradas (**Unlock**).
  Em versões do Lima anteriores à 2.3.0, o nome do disco é limitado a 11 caracteres.
- **Networks:** listar, criar e excluir redes `user-v2` (VMs na mesma rede se alcançam como
  `lima-<nome>.internal`, sem root), com validação de sub-rede e gateway. Redes padrão ou em uso
  não são excluídas.

### Monitoring, Activity and External Access

- **Resources e Instance monitoring:** **Resources** (barra superior) exibe o resumo do computador
  (**Host overview**) com barras de uso de CPU, memória e armazenamento do Lima e taxas de
  leitura/escrita e RX/TX. O ícone de monitoramento da instância abre **Instance monitoring** com
  métricas ao vivo de convidados Linux (sem agentes nas VMs). O monitoramento e o intervalo de
  coleta (`2`–`60 s`) são habilitados em **Settings → Monitoring**.
- **Activity:** painel no rodapé com operações em andamento e as 50 mais recentes da sessão, etapas
  em tempo real e duração. A partir do Lima 2.1.0, acompanha também operações iniciadas fora da
  aplicação.
- **Shell, Console, Display e CLI:** **Shell** abre sessão interativa em terminal externo (no macOS,
  o Terminal); **Console** abre o console serial (`serial.sock`) de instâncias QEMU Linux (`Ctrl+]`
  desconecta sem desligar a VM); **Display** abre o `remote-viewer` no Linux e o Compartilhamento de
  Tela no macOS quando o VNC está ativo; **CLI** exibe os comandos equivalentes prontos para copiar.
  Em instâncias `vz` do macOS, **Display** indica que a tela está na janela aberta pelo Lima (ver
  **Edit**) e **Console** fica indisponível, porque o Lima só oferece console serial no QEMU.

### Application Lifecycle, Settings and Help

- Apenas uma cópia da aplicação executa por usuário. Fechar o Lima Desktop nunca interrompe VMs ou
  terminais abertos.
- **Settings** reúne **Troubleshoot** (local do log, última falha e verificação do ambiente) e
  **Monitoring**. Logs ficam apenas localmente: no Linux, em `$XDG_STATE_HOME/lima-desktop/` ou
  `~/.local/state/lima-desktop/`; no macOS, em `~/Library/Logs/lima-desktop/`.
- **Help** exibe legenda dos ícones, atalhos de teclado, **About Lima Desktop** (versão, commit,
  data UTC do build e plataforma) e link para a documentação oficial do Lima.
- **CLI `--version`:** imprime versão, commit, build UTC e plataforma sem abrir a interface gráfica
  e sem interferir em uma instância já aberta.

## Window Icon on Wayland

Em sessões Wayland, o ícone da janela e da barra de tarefas vem de um atalho de aplicativo. Ao
executar a partir do código-fonte (em vez de um AppImage integrado ao desktop), o comando abaixo
instala — somente para o usuário corrente, sem privilégios administrativos — o ícone e um atalho
oculto no menu:

```sh
make install-icon     # remove com: make uninstall-icon
```

Na primeira instalação, se a barra de tarefas mostrar um ícone genérico, saia da sessão e entre
novamente.

## Keyboard Shortcuts

| Key | Effect |
|---|---|
| `Tab` / `Shift+Tab` | Move o foco |
| `Up` / `Down` | Muda a instância selecionada na lista |
| `Space` | Aciona o botão com o foco |
| `Enter` / `Esc` | Confirma ou cancela um diálogo |
| `Ctrl+R` (`Command+R` no macOS) | Atualiza a lista |
| `Ctrl+]` | Desconecta do **Console** serial sem desligar a VM |

Na exclusão e na edição, `Enter` dentro dos campos de texto não confirma: leve o foco ao botão
**Delete** ou **Save**.

## Known Limitations

- Sem suporte a leitor de tela: o recurso do Fyne ainda é experimental.
- Na edição de instâncias existentes, altera nome, CPUs, memória, disco, tela gráfica VNC,
  compartilhamento da pasta pessoal, discos adicionais e redes; opções avançadas e modelos próprios
  continuam pela CLI do Lima.
- Discos: não importa discos existentes (`limactl disk import`), não escolhe o formato na criação e
  só anexa discos ao editar instâncias existentes, não ao criá-las.
- Redes: cria e conecta somente redes `user-v2`, uma por instância. Os modos `shared`, `host` e
  `bridged` exigem root e são configurados pela CLI do Lima (no Linux, Lima 2.3.0 ou posterior, onde
  são experimentais). O Lima não liga uma instância com duas redes `user-v2`, não edita redes
  existentes e não configura encaminhamento de portas.
- Não escolhe o diretório das instâncias: elas ficam no diretório do Lima (`~/.lima`, ou o indicado
  por `LIMA_HOME`).
- Com o pacote oficial do Lima 2.0.0, que vem incompleto, não é possível criar instâncias; atualize
  para o 2.0.1 ou posterior.
- Os modelos de FreeBSD, Windows e macOS são oferecidos, mas não são validados neste projeto.
- A abertura automática de **Shell** no Linux depende de `xdg-terminal-exec` com terminal
  configurado, GNOME Terminal ou Konsole. Sem um deles, copie o comando em **CLI**. No macOS ela usa
  o Terminal do sistema.
- O **Console** serial está disponível apenas para instâncias QEMU enquanto `serial.sock` existir
  (Linux e macOS); login pelo console exige senha configurada ou modo de recuperação.
- O sistema operacional detalhado do convidado aparece somente enquanto a instância está ligada.
- Encerrar o processo por um sinal (`Ctrl+C` no terminal) não pede confirmação; operações em
  andamento continuam no Lima.

### macOS

- Somente Apple Silicon, macOS 13.5 ou posterior (validado no macOS 27). O QEMU não é necessário; uma
  instância `qemu` precisa dele instalado por você, e a aplicação mostra o problema reportado pelo
  Lima.
- **Console** só existe em instâncias QEMU: o Lima não cria `serial.sock` nos drivers `vz` e
  `krunkit`. **Display** de instâncias `krunkit` não está disponível para a aplicação.
- A tela de instâncias `vz` é a janela que o próprio Lima abre quando a instância inicia, com a opção
  **Graphical display** em **Edit**; a aplicação não a abre nem a controla. **Fechar essa janela
  encerra a VM** (observado manualmente com o Lima 2.3.1, fora da faixa validada, que vai até o
  2.3.0: o processo do Lima que mantém a VM termina junto com a janela), sem passar pelo
  desligamento do convidado que o **Stop** faz. Para desligar com segurança, use **Stop**; para não
  correr o risco, deixe a tela gráfica desligada e acesse por **Shell**.
- **Display** de instâncias QEMU abre o Compartilhamento de Tela com um arquivo `.vncloc` privado, que
  guarda a senha da sessão por cerca de 30 segundos e depois é apagado.
- **Shell** e **Console** abrem o Terminal do sistema por um arquivo de requisição privado, sem
  passar o comando por shell; da variável de ambiente da aplicação, só `LIMA_HOME` chega à sessão.
- Monitoramento do computador: a memória em uso é a do Monitor de Atividade (App Memory + Wired +
  Compressed); o consumo de memória de uma instância é o *footprint* do processo (no Linux, o PSS);
  as taxas de rede somam apenas as placas `en*`, e as de disco, apenas dispositivos físicos. Uma
  leitura que falha aparece como **Not available**, nunca como zero.
- O `.dmg` oficial usa assinatura *ad-hoc* sem Apple Developer ID nem notarização: ao baixar por
  navegador, o Gatekeeper pode bloquear a primeira abertura (siga as
  [orientações da Apple](https://support.apple.com/pt-br/102445), sem desativar a proteção global).
  Atualizar ou remover **Lima Desktop** em **Aplicativos** preserva `~/.lima`, instâncias, discos
  e redes.
