# Research: Instance Shell

## R1. Lima Shell and VM State

**Decision**: `limactl shell --start=false -- <name>`, em um terminal com pseudoterminal.

**Rationale**: Tanto a [versão 2.0.0](https://github.com/lima-vm/lima/blob/v2.0.0/cmd/limactl/shell.go)
quanto a [2.3.0](https://github.com/lima-vm/lima/blob/v2.3.0/cmd/limactl/shell.go) podem perguntar
se o usuário quer iniciar uma instância quando `--start` é omitido. Com `--start=false`, a 2.0.0
retorna sem abrir shell e a 2.3.0 informa que a VM está desligada. A verificação pelo app e o retorno
da CLI são proteções distintas. O shell aloca terminal SSH quando a saída é um terminal; o executor
de operações por pipes não atende a esse requisito.

**Alternatives considered**: `--tty=false` não substitui `--start=false` nas duas versões. Não
invocar `ssh` diretamente: o Lima resolve usuário, host, porta e opções da conexão.

## R2. External Terminal on Linux

**Decision**: Preferir `xdg-terminal-exec` quando resolver um terminal e oferecer adaptadores de
argumentos para Konsole e GNOME Terminal. Executar somente programas resolvidos pelo host, com
argumentos separados, sem interpretar `$TERMINAL` como linha de comando.

**Rationale**: A [proposta XDG](https://github.com/Vladimir-csp/xdg-terminal-exec#syntax) aceita
`--` e encaminha o comando e argumentos. `konsole --help` no host confirma `--separate` e `-e`;
o [manual do GNOME Terminal](https://manpages.debian.org/gnome-terminal/gnome-terminal.1.en.html)
documenta `--` para executar um programa com argumentos. A associação genérica
`x-terminal-emulator` depende da distribuição (neste host aponta para `qmlkonsole`), portanto não
é usada como contrato de argumentos. No host de referência, `konsole` está instalado e
`xdg-terminal-exec` e `gnome-terminal` não foram encontrados no `PATH`.

**Alternatives considered**: Terminal embutido exigiria manter entrada, renderização, tamanho
do pseudoterminal e ciclo de vida da sessão dentro do app. Comando copiável é o caminho de
recuperação quando não houver lançador compatível.

## R3. Scope of Activity

**Decision**: Registrar a abertura solicitada, sem esperar pelo fim da sessão. Separar o
processo do terminal do contexto de fechamento do app, recolher o processo filho quando terminar
e não capturar entrada ou saída do shell.

**Rationale**: O sucesso local confirma apenas a entrega do pedido ao lançador. O estado da VM não
comprova que o SSH conectou; a sessão e os erros do convidado pertencem ao terminal. Separar o
processo evita que fechar o Lima Desktop também feche a sessão.
