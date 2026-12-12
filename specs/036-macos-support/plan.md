# Implementation Plan: macOS Support

**Branch**: `036-macos-support` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/036-macos-support/spec.md`

## Summary

Tornar o macOS Apple Silicon plataforma principal ao lado do Linux, só com recursos nativos do
macOS e do Lima. O trabalho se concentra em `internal/platform` (localização do `limactl`, memória,
espaço livre, métricas do computador e de processos, console e Terminal), em regras puras de
disponibilidade de **Console** e **Display** por driver em `internal/inventory`, na tela nativa do
`vz` em **Edit**, em scripts de empacotamento `.app`, nos testes de integração com o Lima para
macOS e em um job macOS no pipeline. O que não é possível de forma nativa fica indisponível com o
motivo. Decisões em [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27 (`go.mod`)

**Primary Dependencies**: Fyne v2.8.3; `golang.org/x/sys` (já existente, passa a ser usado também
no Darwin); frameworks do sistema macOS via cgo (Mach, IOKit, CoreFoundation, `libproc`). Nenhum
módulo novo.

**Storage**: Nenhum novo. Arquivos temporários privados para requisições do Terminal e conexão VNC
([data-model.md](data-model.md)).

**Testing**: `go test -race`; testes de contrato com saídas reais anonimizadas do Lima no macOS;
integração com Lima `2.0.0` e `2.3.0` `Darwin-arm64`; `make verify` no macOS e no Linux.

**Target Platform**: macOS 13.5+ em Apple Silicon (validado no macOS 27); Linux AMD64 sem mudança.

**Project Type**: Aplicação desktop (monólito modular).

**Performance Goals**: Coleta de métricas do macOS dentro do intervalo configurado (mínimo 2 s),
sem bloquear a interface.

**Constraints**: Sem emulação, sem programas de terceiros, sem privilégios elevados; comportamento
do Linux inalterado; nenhuma entrada do usuário em linha de shell.

**Scale/Scope**: 18 requisitos funcionais; cerca de 20 arquivos de código novos ou alterados,
3 scripts, 1 workflow e 6 documentos.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Privilégios do usuário; sem shell com entrada do usuário (Terminal por requisição privada); senha VNC fora de argumentos e logs; arquivos `0600`/`0700`; validação do vetor no modo interno | Conforme | Conforme | research R5, R8; [data-model.md](data-model.md) |
| II — Simplicity & Additive Evolution | Sem módulo novo; ferramentas nativas no empacotamento; cgo restrito a `internal/platform`; regras novas nas funções puras existentes | Conforme | Conforme | research R6, R10 |
| III — Idiomatic Go | Arquivos por plataforma com build tags; erros explícitos nas chamadas nativas; correção do `unexported-return` | Conforme | Conforme | research R2, R6 |
| IV — Native Lima Integration | Tela do `vz` aberta pelo Lima; console só onde o Lima oferece; `limactl edit --set` para a tela; nenhum arquivo interno novo do Lima além dos já lidos (arquivos de PID, `serial.sock`) | Conforme | Conforme | research R4, R7 |
| V — Operational Robustness & Resilience | Métrica desconhecida nunca vira zero; PIDs validados pelo horário de início; estado observado da janela nativa | Conforme | Conforme | research R6, R7 |
| VI — Quality & Testability | Gates aprovados em macOS e Linux; integração nas versões mínima e mais recente validada; testes de contrato com saídas reais anonimizadas; `-race` | Conforme | Conforme | research R11, R12; [quickstart.md](quickstart.md) |
| VII — UX & Portability | macOS declarado suportado só após validação desta spec; particularidades isoladas em `internal/platform` e em um único ponto da UI para o rótulo do atalho; indisponibilidade com motivo; sem mudança de layout (sem protótipo) | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `036` aprovada em 2026-12-10; decisões em `research.md` | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR; documentação reflete o implementado e as limitações do macOS; nota em `docs/learning/` | Conforme | Conforme | FR-017 |

## Project Structure

### Documentation (this feature)

```text
specs/036-macos-support/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── macos.md
│   └── ui.md
├── checklists/requirements.md
└── tasks.md             # /speckit.tasks
```

### Source Code (repository root)

```text
cmd/lima-desktop/main.go                 # flag interna --terminal-request
internal/platform/
├── locate_darwin.go                     # diretórios oficiais do limactl (R3)
├── console_unix.go                      # antes console_linux.go (R4)
├── terminal.go, terminal_darwin.go      # requisição privada + open -a Terminal (R5)
├── terminal_request.go                  # leitura, validação e exec da requisição
├── host_metrics_darwin.go               # cgo: CPU, memória, disco, rede (R6)
├── host_metrics_darwin_nocgo.go         # estado desconhecido sem cgo
├── process_metrics_darwin.go            # cgo: kern.proc + proc_pid_rusage (R6)
├── process_metrics_darwin_nocgo.go
├── resources_darwin.go                  # memória total e espaço livre
├── allocated_size_unix.go               # conversão de Dev sem overflow (G115)
└── viewer_screensharing.go              # .vncloc + Compartilhamento de Tela (R8)
internal/lima/
├── locate.go                            # usa a busca de platform
└── edit.go                              # display "vz"
internal/inventory/
├── availability.go                      # regras de Console/Display por driver
└── monitoring_host_processes.go         # função não exportada (R2)
internal/environment/
├── discovery.go                         # pré-requisitos por plataforma
└── guidance.go                          # orientação de instalação no macOS
internal/ui/                             # opção de tela por driver, rótulo do atalho, textos
scripts/
├── fetch-lima.sh                        # Darwin-arm64
├── package-macos-app.sh                 # novo (R10)
└── validate-macos-app.sh                # novo (R10)
Makefile                                 # alvos macOS, SONAR_HOST_URL no macOS
.github/workflows/release.yml            # job validate-macos
README.md, CONTRIBUTING.md, SECURITY.md, docs/user-guide.md, docs/release.md,
docs/architecture.md, docs/learning/036-macos-support.md, CHANGELOG.md
```

**Structure Decision**: Manter os pacotes atuais. Toda particularidade do macOS fica em arquivos
`_darwin.go` de `internal/platform`; `internal/inventory` recebe só regras puras; a UI só muda
textos, a visibilidade da opção de tela e o rótulo do atalho.

> Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): `internal/platform/locate_darwin.go`
> e `internal/platform/terminal_darwin.go`, citados acima, nunca existiram no repositório. A busca nos
> diretórios oficiais do `limactl` (R3) está em `internal/platform/lima_dirs_darwin.go`, com
> `internal/platform/lima_dirs_other.go` para os demais sistemas, e é usada por
> `internal/lima/locate.go` e `internal/lima/runner.go`. A abertura pelo Terminal
> (`/usr/bin/open -a Terminal`, R5) está em `internal/platform/terminal_request.go` (build tag `unix`),
> com `internal/platform/terminal_request_other.go` para os demais sistemas.

## Complexity Tracking

Nenhuma violação da constituição.
