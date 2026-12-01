# Contract: Serial Console

**Feature**: [../spec.md](../spec.md)

## Socket Validation

- Diretório alvo: `instance.Dir` informado pelo Lima, caminho absoluto, diretório real (`os.Lstat`,
  não symlink) e `filepath.Base(dir) == instance.Name`.
- Arquivo do socket: `filepath.Join(dir, "serial.sock")`, não symlink, modo `fs.ModeSocket` e
  pertencente ao UID do usuário atual no Linux.

## Connector Invocation

O terminal externo (via `platform.OpenTerminal` da 007) recebe argumentos separados, sem shell:

```text
<executable> --serial-console <name> <dir>
```

- Executado em `cmd/lima-desktop/main.go` antes de `singleinstance.Acquire`, abertura de log ou
  inicialização do Fyne.
- Conecta via `unix` socket a `<dir>/serial.sock` com timeout de conexão (5 s).
- Escreve o cabeçalho no terminal:
  `Connected to serial console of <name>. Press Ctrl+] to detach.`
- Quando a entrada padrão é um TTY Linux, entra em modo raw (repassando `Ctrl+C` ao convidado) e
  restaura os atributos originais ao encerrar.
- Ao receber `Ctrl+]` (`0x1d`), desconecta e encerra com código 0 sem enviar sinal à VM.
- Quando o socket fecha remotamente (ex.: VM desligada), informa `Connection closed.`, restaura o
  terminal e encerra.
- Em caso de falha antes de conectar, imprime a causa redigida em `stderr` e, se estiver em um TTY,
  aguarda `Enter` antes de sair com código 1.
- Entrada e saída do console MUST NOT ser gravadas em log.

## Equivalent CLI Command

Para instâncias com `VMType == "qemu"`, nome válido e `Dir` absoluto seguro para exibição em shell:

```text
socat -,echo=0,icanon=0 unix-connect:<dir>/serial.sock
```

O caminho `<dir>/serial.sock` é protegido com `shellQuote` quando necessário.
