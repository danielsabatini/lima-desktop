# Contract: Terminal Launch

- A CLI recebe os argumentos separados `shell`, `--start=false`, `--` e o nome validado.
- O terminal recebe o caminho absoluto do mesmo `limactl` usado na descoberta, seguido pelos
  argumentos da CLI. O ambiente que identifica a instalação do Lima, inclusive `LIMA_HOME`,
  permanece disponível ao processo local; não enviar `--preserve-env` ao convidado.
- Lançadores: XDG `-- <programa> <argumentos>`; Konsole `--separate -e <programa> <argumentos>`;
  GNOME Terminal `--window -- <programa> <argumentos>`. A busca e a abertura falham sem recorrer ao shell
  do host para interpretar os argumentos.
- Nenhum comando ou saída digitada na sessão é coletado. Fechar o app não cancela o terminal.
