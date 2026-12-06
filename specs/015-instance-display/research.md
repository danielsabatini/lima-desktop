# Research: Instance Graphical Display

**Feature**: [spec.md](spec.md)

Verificações de 2026-12-01: instância `debian-13-gui` (Debian 13, KDE Plasma 6.3, Lima 2.3.0) e
instâncias Alpine temporárias no Lima **2.0.0** e **2.3.0** (sondas em `.workspace/spec-015/` e
`.workspace/gui/`, fora do controle de versão), mais o código-fonte das duas versões.

## R1. Display Modes

| Modo | Resultado | Decisão |
|---|---|---|
| `vnc` | Servidor somente em `127.0.0.1`, senha nova a cada início; fechar o visualizador não afeta a VM | **Escolhido** |
| `default`/`gtk` (`--video`) | Janela criada com a VM; não pode ser reaberta; encerrar a janela pelo menu do QEMU derrubou a VM; resolução inicial 640 × 480 | Rejeitado |
| `gtk,window-close=off` | Funciona, mas é valor repassado ao QEMU e não documentado pelo Lima | Rejeitado |
| `spice-app` | Funciona e reconecta, mas abre o visualizador a cada início, não é valor documentado e o Lima não cria o canal do agente SPICE | Rejeitado |

O consumo do QEMU com a área de trabalho parada ficou entre 2% e 3% de um núcleo; a tela de login
animada, 24% a 38% em todos os modos. Sem aceleração 3D (`virtio-vga`), o convidado desenha pela CPU.

## R2. Configuration and Listing

- **Finding**: Nas duas versões, `limactl edit --set '.video.display="vnc"' -- <name>` e
  `'.video.display="none"'` funcionam com a instância desligada, e `limactl list --json` informa
  `config.video.display` (`none` por padrão, `vnc`, `default`).
- **Decision**: `EditRequest.Display` (`"vnc"` ou `"none"`, ou vazio para não alterar) gera
  `--set=.video.display="<valor>"`, também em `limactl rename`; a confirmação compara o valor listado.
  `Instance.Display` guarda o valor listado.

## R3. Display Session

- **Finding**: Nas duas versões, ao iniciar com VNC o Lima grava `vncdisplay` (`127.0.0.1:0`) e
  `vncpassword` (modo 0600) no diretório da instância e os remove ao parar.
- **Decision**: `Instance.DisplayActive` = os dois arquivos existem como arquivos regulares (sem
  seguir links), verificado na listagem como `serial.sock`. Endereço e senha são lidos só no clique,
  com tamanho limitado e validação (`127.0.0.1:<0-99>`, senha imprimível).
- **Justification (Constitution IV)**: os dois arquivos são a forma documentada pelo próprio Lima de
  obter a sessão VNC (o `limactl start` imprime os caminhos); não há comando que os informe.

## R4. Viewer and Password

- **Finding**: `remote-viewer <arquivo.vv>` com `type=vnc`, `host`, `port`, `password` e
  `delete-this-file=1` conecta autenticado e apaga o arquivo ao lê-lo (2.0.0 e 2.3.0; o QEMU mostrou
  o cliente conectado). No 2.0.0 a conexão levou mais de 6 s.
- **Decision**: O arquivo é escrito com modo 0600 num diretório privado (0700) do diretório de
  execução do usuário; o visualizador roda como processo separado, sem a senha nos argumentos; o
  diretório é removido quando o visualizador termina e ao fechar a aplicação. A **Activity** registra
  `Viewer launched`.
- **Alternatives considered**: `vnc://` com a senha digitada pelo usuário (rejeitado: atrito); senha
  na linha de comando (rejeitado: visível a outros processos).

## R5. Guest Graphics Driver

- **Finding**: O kernel `cloud` do Debian não tem `virtio_gpu`: sem `/dev/dri`, o VNC mostra só o
  console de texto. Com o kernel genérico aparece `/dev/dri/card0`. `limactl shell --start=false
  --workdir=/ <name> test -d /dev/dri` termina com 0 ou 1.
- **Decision**: Para instâncias Linux ligadas com VNC, perguntar uma vez por execução (como a
  distribuição) e avisar quando o código for 1; outros códigos não geram aviso.

## R6. Resolution

- **Finding**: O VNC começa em 1280 × 800; o convidado oferece de 640 × 480 a 5120 × 2160, e a escolha
  em **Configurações do sistema → Tela** é guardada por usuário. Um parâmetro `video=` no boot não
  mudou a tela de login.
- **Decision**: Nota em **Instance information**; nenhuma alteração pela aplicação.
