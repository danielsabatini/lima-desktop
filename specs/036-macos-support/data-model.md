# Data Model: macOS Support

Nenhum dado é persistido além do que já existe. As entidades abaixo são estruturas em memória ou
arquivos temporários privados; o Lima continua sendo a fonte da verdade (Princípio IV).

## Instance Access Rules

Funções puras em `internal/inventory/availability.go`, sem I/O (Princípio V). Entradas vindas do
Lima: `vmType`, estado, `video.display`, tela ativa e existência de `serial.sock`.

| Driver | `video.display` | State | **Console** | **Display** |
|---|---|---|---|---|
| `qemu` | `vnc` | Running, tela ativa | Disponível se `serial.sock` existe | Abre o Compartilhamento de Tela (R8); indisponível com motivo se ele estiver ausente |
| `qemu` | `none` | Running | Disponível se `serial.sock` existe | Indisponível: habilitar em **Edit** |
| `qemu` | outro | Running | Disponível se `serial.sock` existe | Indisponível: outra tela configurada fora da aplicação |
| `vz` | `vz` ou `default` | Running | Indisponível: só QEMU tem console | Informa que a tela está na janela aberta pelo Lima |
| `vz` | `none` | Running | Indisponível: só QEMU tem console | Indisponível: habilitar em **Edit** |
| `krunkit` | qualquer | Running | Indisponível: só QEMU tem console | Indisponível: o driver não oferece tela à aplicação |
| qualquer | qualquer | não Running | Regras atuais | Regras atuais |

- A opção de tela de **Edit** grava `vnc`/`none` em `qemu` e `vz`/`none` em `vz`; em `krunkit` fica
  oculta. Valores fora dessa lista são preservados e reportados como "outra tela".

## Host Sample (macOS)

Mesma estrutura de `platform.HostSample` e `platform.HostProcessSnapshot`; cada campo mantém o
indicador de conhecido/desconhecido já existente.

| Field | Source on macOS | Unknown when |
|---|---|---|
| CPU ticks | `host_processor_info` | chamada Mach falha ou build sem cgo |
| Memory total / available | `hw.memsize`; `host_statistics64` (livre + inativa + especulativa) | idem |
| Storage | `Statfs` no diretório do Lima | caminho inexistente sem pai existente |
| Disk read/write bytes | IOKit, `IOBlockStorageDriver` | sem dispositivos físicos ou build sem cgo |
| Network RX/TX bytes | `getifaddrs` (`if_data`), interfaces físicas | idem |
| Process tree | `kern.proc.all` (`KinfoProc`: PID, PPID, início) | sysctl falha |
| Process CPU / memory | `proc_pid_rusage` (`ri_user_time`, `ri_system_time`, `ri_phys_footprint`) | processo encerrado ou sem permissão |

## Terminal Request

Arquivo temporário que leva o vetor de argumentos do **Shell** ou do **Console** até o Terminal
sem passar por shell (research R5).

| Field | Rule |
|---|---|
| Directory | Privado do usuário, `0700`, `terminal/` dentro do diretório de sockets da aplicação |
| `request-<random>.json` | `0600`; `{"argv": [...], "env": {"LIMA_HOME": "..."}}`, com o executável absoluto e os argumentos já validados (sem NUL) |
| `request-<random>.command` | `0700`; só a chamada do executável do Lima Desktop com a flag interna e o caminho do JSON, ambos gerados pela aplicação e entre aspas simples |
| `env` | Somente `LIMA_HOME`, e só com caminho absoluto: o Terminal inicia a sessão pelo `launchd` e não herda o ambiente da aplicação. Nenhuma outra variável (`PATH`, `LD_PRELOAD`, `DYLD_*`) é repassada |
| Lifetime | Os dois arquivos são apagados pelo modo interno antes de executar o comando, mesmo quando a requisição é recusada; requisições com mais de 1 hora são apagadas na abertura seguinte; falha ao abrir o Terminal apaga os dois |
| Validation | O modo interno recusa: arquivo fora do diretório privado, com nome diferente de `request-<id>.json`, link simbólico, que não seja arquivo regular, de outro dono, com permissão para grupo ou outros, com mais de 64 KiB, com campo desconhecido ou `argv[0]` relativo; e programa que não seja o próprio executável, um executável chamado `limactl` ou o `limactl` localizado (que pode ter outro nome com `LIMACTL`), sempre em caminho absoluto e limpo |

## VNC Connection File

| Field | Rule |
|---|---|
| File | `display.vncloc`, `0600`, em diretório privado `0700` |
| Content | plist com `URL` = `vnc://:<senha>@127.0.0.1:<porta>`; senha só com caracteres imprimíveis |
| Lifetime | Apagado após a abertura, como o `display.vv` atual |

## `limactl` Search Path (macOS)

Ordem: `LIMACTL` → `PATH` do processo → `/opt/homebrew/bin` → `/usr/local/bin` →
`/opt/local/bin` → `~/.nix-profile/bin` → `/run/current-system/sw/bin`. O primeiro executável
regular válido vence; nenhum diretório é criado ou alterado.
