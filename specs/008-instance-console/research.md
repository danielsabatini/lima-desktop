# Research: Instance Console

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-11-30 com Lima 2.0.0 e 2.3.0, documentação oficial do Lima e
inspeção somente leitura de `serial.log` das VMs de teste (`lab-1`, `lab-2`, `lab-3`).

## R1. Absence of `limactl console` and Justification for `serial.sock` (Principle IV)

- **Finding**: Nem o Lima 2.0.0 nem o Lima 2.3.0 possuem subcomando `limactl console`. A
  documentação oficial do Lima ([Internal data structure](https://lima-vm.io/docs/dev/internals/))
  documenta `serial.sock` no diretório da instância para o driver QEMU, indicando uso via
  `socat -,echo=0,icanon=0 unix-connect:serial.sock`. Nas três VMs de teste (`lab-1` Alpine,
  `lab-2` Debian 13, `lab-3` Fedora 45), a porta serial padrão (`/dev/ttyS0`) expõe o boot e o
  prompt `login:` sem depender de rede nem SSH.
- **Decision**: Conectar ao socket Unix `<instance.Dir>/serial.sock` quando o driver for `qemu` e
  o socket existir no diretório da instância.
- **Constitution Principle IV Justification**: O Princípio IV determina que arquivos internos sem
  contrato público de estabilidade MUST NOT ser utilizados sem justificativa documentada. O uso de
  `serial.sock` é justificado aqui porque: (1) o objetivo da funcionalidade é acesso de emergência
  quando rede/SSH falharem, caso em que `limactl shell` não funciona; (2) não existe comando
  oficial `limactl console`; (3) `--video` exige parar e reiniciar a VM e reduz desempenho do QEMU;
  e (4) o uso permanece isolado em `internal/platform` e validado em `TestIntegrationConsole` nas
  duas versões suportadas (2.0.0 e 2.3.0). Se uma versão futura do Lima alterar o nome ou remover
  o socket, a detecção de presença desabilita **Console** com motivo claro sem quebrar o app.
- **Alternatives considered**:
  - `limactl edit --video=true`: oficial, mas exige VM desligada para ativar/desativar, reduz
    desempenho do QEMU e fechar a janela de vídeo pode encerrar a VM.
  - `limactl shell`: depende de rede e SSH funcionando.

## R2. Embedded Serial Connector vs Host `socat` and `golang.org/x/sys`

- **Decision**: Implementar o conector serial em Go dentro do próprio binário `lima-desktop`
  (acionado pelo terminal externo com `lima-desktop --serial-console <name> <dir>`), usando
  `golang.org/x/sys/unix` em `internal/platform/console_linux.go` para modo raw de TTY (`TCGETS` /
  `TCSETS`), e manter o comando `socat` oficial do Lima apenas como comando copiável em **CLI**.
- **Rationale**:
  - Elimina a dependência de `socat` instalado no host.
  - Permite imprimir aviso de uso (`Press Ctrl+] to detach`), interceptar `Ctrl+]` (`0x1d`) para
    desconectar sem encerrar a VM, repassar `Ctrl+C` (`0x03`) ao convidado e restaurar o TTY ao
    sair.
  - Evita `unsafe.Pointer` (que seria necessário com `syscall.Syscall(SYS_IOCTL, ...)`).
- **Dependency evaluation (`golang.org/x/sys`)**:
  - Finalidade: `unix.IoctlGetTermios` e `unix.IoctlSetTermios` no Linux, sem `unsafe.Pointer`.
  - Alternativa avaliada: biblioteca padrão `syscall` — congelada pelo projeto Go e exige
    `unsafe.Pointer` para `ioctl` (`gosec G103`).
  - Manutenção e licença: módulo oficial da equipe Go (`golang.org/x/sys v0.50.0`), licença
    BSD-3-Clause, **já presente** no `go.mod` e `go.sum` (hoje como dependência indireta do Fyne);
    nenhum módulo novo é baixado.
  - Vulnerabilidades: avaliado continuamente por `govulncheck` em `make check`.

## R3. Socket Validation, Lifecycle and Availability

- **Finding**: O QEMU cria `serial.sock` enquanto a VM está em execução ou iniciando e aceita um
  cliente conectado por vez (`-chardev socket,...,server,nowait`). A disponibilidade precisa ser
  uma função pura em `internal/inventory` (Princípio V).
- **Decision**:
  - `platform.ValidateSerialSocket(dir)` exige `dir` absoluto e diretório real (`os.Lstat`, sem
    symlink), `filepath.Join(dir, "serial.sock")` sem symlink, tipo `fs.ModeSocket` e pertencente
    ao UID atual no Linux (`stat.Uid == os.Getuid()`).
  - `lima.Client.List` preenche `Instance.SerialConsole` (booleano) checando `ValidateSerialSocket`
    apenas para instâncias `qemu` com `Dir != ""`. Assim `inventory.CheckAction` permanece 100%
    pura e sem I/O.
  - `ActionConsole` fica disponível quando: ambiente pronto, nome válido, versão atendida,
    `VMType == "qemu"`, `SerialConsole == true`, `State == Running` ou `activeAction == ActionStart`
    (permitindo abrir o console durante um boot travado), e nenhuma outra operação incompatível
    estiver ativa.
  - No modo `--serial-console`, o `cmd/lima-desktop/main.go` executa o conector **antes** de
    `acquireInstance()`, do log da aplicação e do Fyne, validando `lima.ValidateName(name)`,
    `filepath.Base(dir) == name` e `platform.ValidateSerialSocket(dir)`.
  - Se o conector falhar (ex.: socket ocupado ou fechado antes de conectar), imprime erro redigido
    em `stderr` e, quando conectado a um TTY, aguarda Enter antes de fechar o terminal para o
    usuário poder ler a mensagem.
- **Pillar Priority Check**: Segurança (validação de socket/UID/sem symlink, argumentos separados,
  sem shell, sem log de I/O) > Simplicidade (reaproveita `platform.OpenTerminal` da 007) >
  Robustez (restaura TTY via `defer`, revalida antes de lançar) > Resiliência (sessão independente
  do fechamento do app, funciona sem SSH/rede).
