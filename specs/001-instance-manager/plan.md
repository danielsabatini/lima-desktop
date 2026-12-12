# Implementation Plan: Instance Manager

**Branch**: `001-instance-manager` | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-instance-manager/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command; its definition describes the execution workflow.

## Summary

Primeira versão funcional do Lima Desktop: aplicação desktop em Go com Fyne que descobre o ambiente
Lima, orienta a instalação de pré-requisitos ausentes, lista as instâncias, executa iniciar,
desligar, reiniciar e excluir com confirmação, e reflete alterações externas. A integração é feita
exclusivamente pela CLI `limactl` (`info`, `list --json` e comandos de ciclo de vida), com polling de
2 segundos para mudanças externas, sem estado persistido sobre instâncias. A lógica de integração e
de operações fica em pacotes testáveis sem interface gráfica; particularidades de sistema
operacional ficam isoladas em um pacote de plataforma. Decisões detalhadas em
[research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27

**Primary Dependencies**: `fyne.io/fyne/v2` v2.8.3; `golang.org/x/mod/semver` (R15)

**Storage**: Nenhum armazenamento de estado. Apenas arquivo de log local com rotação (R14)

**Testing**: `go test` (table-driven), `fyne.io/fyne/v2/test`, race detector, testes de contrato
com fixtures, testes de integração com build tag `integration` sempre no Lima 2.0.0 e 2.3.0 (R18); `golangci-lint` e SonarQube
com quality gate "Sonar way" e cobertura ≥ 80% no código novo (R19)

**Target Platform**: Linux AMD64 validado nesta funcionalidade; arquitetura compatível com macOS e
Windows (princípio VII)

**Project Type**: desktop-app

**Performance Goals**: Alterações externas visíveis em até 5 s (SC-006); interface responsiva
durante operações (SC-004)

**Constraints**: Sem execução como root; sem shell; sem leitura de arquivos internos do Lima; sem
servidores, bancos ou daemons próprios; Lima ≥ 2.0.0 (R4)

**Scale/Scope**: Inventários de 0 a ao menos 20 instâncias (SC-002); uma janela principal

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Constituição v1.6.0. Classificação por obrigação: **Conforme**, **N/A** (com justificativa) ou
**Não conforme**. Avaliação pré-design e pós-design com o mesmo resultado.

| Principle | Obligation | Status | Evidence |
|---|---|---|---|
| I (NON-NEGOTIABLE) | Privilégios do usuário; sem root | Conforme | Nenhuma elevação (FR-009) |
| I | Operações privilegiadas por mecanismos oficiais | N/A | A funcionalidade não executa operações privilegiadas |
| I | Argumentos separados, sem shell | Conforme | R3, R9; [contracts/limactl.md](contracts/limactl.md) |
| I | Validação de entradas externas | Conforme | R5, R9, R10; protocolo de R13 |
| I | Confirmação de operações destrutivas | Conforme | FR-032 (confirmação por nome) |
| I | Sem informações sensíveis em logs | Conforme | R5, R11, R14 |
| I | Avaliação completa de dependências; versão fixada | Conforme | R1, R15; `go.sum`; `govulncheck` no gate (R19) |
| I | Segurança não adiada | Conforme | Controles da funcionalidade todos nesta entrega |
| II | Valor por etapa; tarefas técnicas não são entrega | Conforme | User stories P1–P4 independentes |
| II | Abstrações e dependências com requisito concreto | Conforme | 7 pacotes ligados a grupos de FR; interface única `Runner` (R18) |
| II | Sem servidores, bancos, mensageria ou daemons | Conforme | Socket de R13 é local, efêmero e não é servidor de rede (ver nota) |
| II | Otimização somente com medição | Conforme | Polling simples (R6); `watch` adiado |
| III | Go + Fyne; sem web; idiomático; erros explícitos; sem estado global mutável; inglês no código | Conforme | R1, R2; layout de [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout) |
| IV (NON-NEGOTIABLE) | Lima como SSOT; apenas `limactl` documentado; sem fork nem pacotes internos | Conforme | R3, R5, R6, R11 |
| IV | Preservar configurações | Conforme | A funcionalidade não altera configurações (FR-046) |
| IV | Não interromper VMs ao sair | Conforme | R12 |
| IV | Detectar capacidades e limitações | Conforme | R4, R10, R16 |
| V | UI não bloqueia; goroutines com ciclo de vida; `fyne.Do` | Conforme | R2, R6, R12 |
| V | Operações conflitantes impedidas; observado ≠ transitório | Conforme | [data-model.md](data-model.md) (Operation) |
| V | Presente, ausente e desconhecido; falha de observação ≠ ausência | Conforme | R6 (Observation failure); data-model (Observation) |
| V | Resultados obsoletos descartados | Conforme | R6 (Ordering) |
| V | Decisões puras e testáveis sem I/O | Conforme | data-model (Action availability) |
| V | Erros estruturados e acionáveis | Conforme | data-model (OperationResult) |
| VI | gofmt, Go Modules, `go test`, `go vet`, `golangci-lint`, `govulncheck`, `-race`; unitários sem Lima; integração isolada | Conforme | R18, R19 |
| VI | `.golangci.yml` versionado com `gosec`; supressões justificadas (`nolintlint`) | Conforme | R19 |
| VI | Quality gate do SonarQube antes da integração; cobertura ≥ 80% no código novo | Conforme | R19 (`make sonar`, Sonar way) |
| VI | Testes de contrato para toda interface do Lima consumida | Conforme | R18; [contracts/limactl.md](contracts/limactl.md) §Contract Tests |
| VI | Testes na versão mínima do Lima e na mais recente validada | Conforme | R18 (2.0.0 e 2.3.0, `make test-integration`) |
| VI | Tokens de análise não versionados | Conforme | R19 (`SONAR_TOKEN` só no ambiente) |
| VII | Clareza, feedback, acessibilidade | Conforme | [contracts/ui.md](contracts/ui.md); teclado completo; limitação de leitor de tela registrada (R17) |
| VII | Linux, macOS e Windows na arquitetura; SO isolado | Conforme | `internal/platform` (R12, R13, R14, R16) |
| I, IV | Consulta ao convidado: comando fixo somente de leitura por interface documentada, sem iniciar instâncias, resposta tratada como entrada externa | Conforme | R25, R22, R24 (FR-059–FR-061) |
| VII | Identidade própria; referências só consultadas; nada de terceiros reproduzido | Conforme | R20, FR-058 |
| VIII | Spec, plano, tarefas; fontes oficiais; divergências justificadas; rastreabilidade | Conforme | [research.md](research.md) |
| IX | Títulos em inglês, conteúdo em pt-BR; documentação reflete o implementado; nota de aprendizado | Conforme | Artefatos desta pasta; `docs/learning/` previsto |
| Workflow | SemVer, `CHANGELOG.md`, Conventional Commits, branch `NNN-nome` | Conforme | Branch `001-instance-manager`; `CHANGELOG.md` previsto |
| Governance | `docs/architecture.md` e `README.md` | Conforme | Previstos na estrutura abaixo |

**Note (II)**: O canal de instância única (R13) é um socket local que existe só enquanto a janela
está aberta, não é acessível pela rede e aceita uma única mensagem fixa. Não se enquadra em
"servidores HTTP, bancos de dados, sistemas de mensageria ou daemons próprios".

**Note (VII)**: O suporte a leitor de tela do Fyne é experimental na v2.8 (R17). A funcionalidade
garante operação completa por teclado e registra a limitação.

Resultado: **PASS**, sem obrigações não conformes.

## Project Structure

### Documentation (this feature)

```text
specs/001-instance-manager/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   ├── limactl.md
│   ├── single-instance.md
│   └── ui.md
├── checklists/
│   └── requirements.md
├── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
└── validation.md        # Registro da validação (T099, T100)
```

### Source Code (repository root)

```text
cmd/
└── lima-desktop/
    └── main.go            # Monta as dependências e inicia a aplicação; sem lógica de negócio

internal/
├── lima/                  # Integração com limactl: Runner, info, list, ações, validação de nomes,
│   │                      # versões, diagnóstico e redação
│   └── testdata/          # Fixtures anonimizadas da saída do Lima 2.3.0
├── environment/           # Descoberta do ambiente, pré-requisitos, orientação de instalação,
│                          # leitura de /etc/os-release
├── inventory/             # Estado observado, poller, rastreamento de operações e regras de
│                          # disponibilidade de ações (sem dependência de GUI)
├── platform/              # Particularidades de SO: caminhos de log e socket, grupo de processos,
│                          # binário do driver padrão (arquivos _linux, _darwin, _windows)
├── applog/                # slog com writer de rotação
├── singleinstance/        # Canal de instância única
└── ui/                    # Fyne: janela, visões, diálogos e atalhos

docs/
├── architecture.md        # Estrutura vigente (Governance)
└── learning/
    └── 001-instance-manager.md

.github/workflows/ci.yml
.golangci.yml
CHANGELOG.md
Makefile
README.md
go.mod
go.sum
sonar-project.properties
```

> **Nota de supersessão** (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)): o
> `.github/workflows/ci.yml` foi removido sem spec pelo commit `22df13e` ("ci: remove GitHub
> Actions workflow", 2026-11-30). Os gates vigentes são o `make verify` local (`CONTRIBUTING.md` e
> `Makefile`) antes de cada integração e o job de validação do `.github/workflows/release.yml`
> ([034](../034-release-management/spec.md)), que executa `make check` nas tags.

**Allowed package dependencies** (uma seta significa "pode importar"):

```text
cmd/lima-desktop → ui, inventory, environment, lima, applog, singleinstance, platform
ui               → inventory, environment, lima (tipos e funções sem I/O)
inventory        → lima, environment
environment      → lima, platform
lima             → platform
applog           → platform
singleinstance   → platform
platform         → (somente biblioteca padrão)
```

Nenhum pacote importa `ui`, exceto `cmd/lima-desktop`. Somente `ui` e `cmd/lima-desktop` importam o Fyne.

**Structure Decision**: Layout `cmd/` + `internal/`, conforme a documentação oficial do Go
"Organizing a Go module" (<https://go.dev/doc/modules/layout>) para um comando com pacotes de suporte
privados. Substitui a sugestão `src/models/services` do template do Spec Kit, que não é idiomática
em Go (princípio III). Cada pacote corresponde a um grupo de requisitos da spec; não há camadas sem
requisito (princípio II). A estrutura vigente será registrada em `docs/architecture.md`, indicado
pelo `README.md` (Governance).

## Complexity Tracking

Nenhuma violação da constituição a justificar.
