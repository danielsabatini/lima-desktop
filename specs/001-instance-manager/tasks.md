---

description: "Task list for the Instance Manager feature"
---

# Tasks: Instance Manager

**Input**: Design documents from `specs/001-instance-manager/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Incluídos. A constituição (princípio VI) exige testes automatizados de comportamentos
críticos, testes de contrato para toda interface do Lima consumida e cobertura ≥ 80% no código
novo. Em cada fase, os testes são escritos antes da implementação correspondente.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

Layout `cmd/` + `internal/` definido em [plan.md](plan.md) (Project Structure). Testes ficam ao lado
do código (`*_test.go`), conforme a convenção do Go; fixtures em `internal/lima/testdata/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Inicialização do projeto, ferramentas de qualidade e documentação mínima

- [X] T001 Verificar os pré-requisitos de desenvolvimento listados em `specs/001-instance-manager/quickstart.md` (Go 1.27, compilador C e headers do Fyne, golangci-lint, govulncheck, Docker); toda instalação global ou com `sudo` exige confirmação prévia do responsável (AGENTS.md 4.5)
- [X] T002 Inicializar o módulo Go com o caminho `lima-desktop` (provisório até a publicação do repositório; a troca futura afeta apenas imports internos) e Go 1.27 em `go.mod`
- [X] T003 Adicionar as dependências `fyne.io/fyne/v2@v2.8.3` e `golang.org/x/mod` (research.md R1, R15, R23) em `go.mod` e `go.sum`
- [X] T004 [P] Acrescentar ao `.gitignore` os relatórios gerados `coverage.out`, `govet-report.out`, `golangci-lint-report.xml` e o diretório `.scannerwork/`
- [X] T005 [P] Criar `.golangci.yml` no formato `version: "2"` com o conjunto `standard` mais `gosec`, `errorlint`, `revive`, `misspell` e `nolintlint`, e formatadores `gofmt` e `goimports` (research.md R19)
- [X] T006 [P] Criar `sonar-project.properties` com a chave `lima-desktop`, fontes, testes, exclusão de `**/testdata/**` e caminhos dos relatórios de cobertura, `go vet` e `golangci-lint` (research.md R19), sem nenhuma credencial
- [X] T007 Criar `Makefile` com os alvos `check` (gofmt, go vet, go vet com `GOOS=darwin` e `GOOS=windows` nos pacotes sem Fyne, golangci-lint, go test -race com cobertura, govulncheck), `sonar` (relatórios e scanner oficial `sonarsource/sonar-scanner-cli` com `SONAR_HOST_URL` e `SONAR_TOKEN` do ambiente, aguardando o quality gate) e `verify` (`check` seguido de `sonar`, o pipeline de qualidade do princípio VI) (research.md R19)
- [X] T008 [P] Criar `.github/workflows/ci.yml` que instala as dependências do Fyne da documentação oficial e executa `make check` em `ubuntu-latest` — nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md): o arquivo foi removido sem spec pelo commit `22df13e` ("ci: remove GitHub Actions workflow", 2026-11-30); os gates vigentes são o `make verify` local (`CONTRIBUTING.md` e `Makefile`) antes de cada integração e o job de validação do `.github/workflows/release.yml` nas tags ([034](../034-release-management/spec.md))
- [X] T009 [P] Criar `README.md` (títulos em inglês, conteúdo em pt-BR) com propósito do produto, estado atual e indicação da constituição em `.specify/memory/constitution.md` e de `docs/architecture.md` (Governance)
- [X] T010 [P] Criar `CHANGELOG.md` no formato Keep a Changelog 1.1 com a seção `Unreleased`
- [X] T011 Preparar o SonarQube do projeto conforme `specs/001-instance-manager/quickstart.md`: criar o projeto `lima-desktop`, atribuir o quality profile de Go "Sonar way comprehensive" e gerar um Project Analysis Token mantido só no ambiente; requer confirmação prévia do responsável por alterar a instância (AGENTS.md 4.5)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Plataforma, execução segura do `limactl`, erros, redação, log e esqueleto da interface

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

### Platform

- [X] T012 [P] Escrever testes table-driven das verificações de diretório seguro (dono, permissões de grupo e outros, link simbólico) em `internal/platform/safedir_unix_test.go` (research.md R13, R14)
- [X] T013 [P] Implementar a criação e a validação de diretório privado `0700` em `internal/platform/safedir_unix.go` e a variante Windows sem alteração de ACL em `internal/platform/safedir_windows.go` (research.md R13)
- [X] T014 [P] Implementar os caminhos de log e de socket por sistema em `internal/platform/paths_linux.go`, `internal/platform/paths_darwin.go` e `internal/platform/paths_windows.go` (research.md R13, R14)
- [X] T015 [P] Implementar o grupo de processos próprio para processos filhos em `internal/platform/procattr_unix.go` (`Setpgid`) e `internal/platform/procattr_windows.go` (`CREATE_NEW_PROCESS_GROUP`) (research.md R12)
- [X] T016 [P] Implementar o nome do binário do driver padrão e a leitura de `QEMU_SYSTEM_<ARCH>` (primeiro token) em `internal/platform/driver.go`, com testes em `internal/platform/driver_test.go` (research.md R16, R22)

### Lima execution core

- [X] T017 [P] Escrever testes da regra de nomes (válidos, inválidos, 76 caracteres, separadores) em `internal/lima/names_test.go` para `data-model.md` `Instance.Name` (research.md R9)
- [X] T018 [P] Implementar a validação de nomes de instância em `internal/lima/names.go` conforme `data-model.md` `Instance.Name`, registrando a origem da regra em comentário (AGENTS.md 3.5)
- [X] T019 [P] Escrever testes de comparação de versões (pré-release, build de desenvolvimento, versão inválida, mínimo 2.0.0) em `internal/lima/version_test.go` para `data-model.md` `Environment.LimaVersion` e `Instance.MinimumLimaVersion` (research.md R4)
- [X] T020 [P] Implementar a comparação SemVer com `golang.org/x/mod/semver` e a constante da versão mínima 2.0.0 em `internal/lima/version.go` (research.md R4, R15; spec FR-004)
- [X] T021 [P] Implementar o tipo de erro estruturado com contexto, causa, possibilidade de nova tentativa e ação sugerida em `internal/lima/errors.go`, conforme `data-model.md` `OperationResult.Context`, `OperationResult.Cause`, `OperationResult.Retryable` e `OperationResult.SuggestedAction` (princípio V)
- [X] T022 [P] Escrever testes de redação (caminhos de `_config`, chave de identidade, diretório home → `~`, limite de 50 linhas) em `internal/lima/redact_test.go` para `data-model.md` `Diagnostic.Messages` (research.md R11)
- [X] T023 [P] Implementar a redação de textos vindos do `limactl` em `internal/lima/redact.go` (research.md R11)
- [X] T024 [P] Escrever testes do parser de stderr JSON (`level`, `msg`, linhas não JSON, filtro warning/error/fatal) em `internal/lima/stderr_test.go` (contracts/limactl.md, Output: stderr)
- [X] T025 [P] Implementar o parser de stderr em `internal/lima/stderr.go`
- [X] T026 Escrever testes do `Runner` com processo falso: argumentos separados, flags globais `--tty=false` e `--log-format=json`, separador `--`, limites de leitura e timeout, em `internal/lima/runner_test.go` (research.md R3, R5, R9)
- [X] T027 Implementar a interface `Runner` e a implementação baseada em `os/exec`, sem shell, com limites de leitura (16 MiB, 1 MiB) e timeout por contexto em `internal/lima/runner.go` (research.md R3, R5)
- [X] T028 Implementar a resolução do executável (`LIMACTL` absoluto e executável, senão `exec.LookPath`) em `internal/lima/locate.go`, com testes em `internal/lima/locate_test.go` (research.md R10)

### Contract fixtures

- [X] T029 Capturar a saída real de `limactl info` e `limactl list --json` do Lima 2.3.0, anonimizar nomes de usuário e caminhos pessoais e salvar em `internal/lima/testdata/v2.3.0/info.json` e `internal/lima/testdata/v2.3.0/list.jsonl` (research.md R18)
- [X] T030 Capturar a saída real de `info` e `list --json` do Lima 2.0.0 usando o binário oficial dos GitHub Releases, com checksum verificado, executado a partir de `.workspace/` com `LIMA_HOME` temporário, anonimizar e salvar em `internal/lima/testdata/v2.0.0/` (research.md R18; AGENTS.md 3.5, 4.11)

### Logging

- [X] T031 [P] Escrever testes do writer de rotação (1 MiB por arquivo, 2 anteriores, permissões `0600`) em `internal/applog/rotate_test.go` (research.md R14)
- [X] T032 [P] Implementar o writer de rotação e a configuração do `log/slog` com redação e fallback para stderr quando o arquivo não puder ser criado em `internal/applog/applog.go` e `internal/applog/rotate.go` (research.md R14; spec FR-043a, FR-043b)

### UI skeleton

- [X] T033 Criar o esqueleto da aplicação Fyne com `app.New()`, janela "Lima Desktop" de 1024 × 640, divisão redimensionável e tema seguindo o sistema em `internal/ui/app.go` (contracts/ui.md, Window e Theme; research.md R21; spec FR-050, FR-053, FR-056)
- [X] T034 Criar o `main` que monta logging, executor do Lima e interface, sem lógica de negócio, em `cmd/lima-desktop/main.go` (plan.md, Allowed package dependencies)
- [X] T035 [P] Implementar o botão de cópia com feedback "Copied" por 2 segundos em `internal/ui/copy_button.go` (contracts/ui.md, Copy Feedback)
- [X] T036 [P] Implementar o formatador de mensagens de erro "<what failed>: <cause>. <suggested action>." e de valores (GiB, CPUs, `mm:ss`, `h:mm:ss`, "Not available") em `internal/ui/format.go`, com testes em `internal/ui/format_test.go` para `data-model.md` `AllocatedResources.CPUs`, `AllocatedResources.Memory` e `AllocatedResources.Disk` (contracts/ui.md, Field Display Rules e Error Messages)

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Environment Discovery and Instance Inventory (Priority: P1) 🎯 MVP

**Goal**: Diagnosticar o ambiente Lima com orientação de instalação e exibir o inventário real de instâncias

**Independent Test**: Em um host com instâncias criadas pela CLI e em um host sem Lima, o diagnóstico é correto e o inventário corresponde exatamente ao `limactl list` (spec.md, User Story 1; quickstart.md, US1)

### Tests for User Story 1

- [X] T037 [P] [US1] Escrever testes de contrato de `info` contra as fixtures 2.0.0 e 2.3.0, incluindo campos ignorados e limite de tamanho, em `internal/lima/info_test.go` (contracts/limactl.md, Output: info)
- [X] T038 [P] [US1] Escrever testes de contrato de `list --json` (saída vazia, várias linhas, linha inválida anula tudo, `null` versus `0`, `errors`, campos ignorados) contra as fixtures em `internal/lima/list_test.go` para `data-model.md` `Instance.Status`, `Instance.Protected`, `Instance.MinimumLimaVersion` e `AllocatedResources` (contracts/limactl.md, Parsing rules)
- [X] T039 [P] [US1] Escrever testes da descoberta (pronto, ausente, inacessível, `LIMACTL` inválida, incompatível, versão não reconhecida) em `internal/environment/discovery_test.go` para `data-model.md` `Environment.Readiness` (research.md R4, R10; spec FR-001, FR-004)
- [X] T040 [P] [US1] Escrever testes da detecção do QEMU (ausente, versão abaixo de 6.2.0, `QEMU_SYSTEM_<ARCH>`) em `internal/environment/qemu_test.go` para `data-model.md` `Prerequisite.Status` (research.md R16)
- [X] T041 [P] [US1] Escrever testes da leitura de `/etc/os-release` (`ID`, `ID_LIKE`, distribuição desconhecida) e da orientação por condição em `internal/environment/guidance_test.go` para `data-model.md` `InstallationGuidance.Commands` e `InstallationGuidance.DocumentationURL` (research.md R16)
- [X] T042 [P] [US1] Escrever testes do store de inventário (sequência crescente, descarte de resultado obsoleto, falha mantém inventário e marca `Unknown`, "Outdated" após 10 s, ordenação alfabética) em `internal/inventory/store_test.go` para `data-model.md` `Observation.Sequence` e `Observation.Outcome` (research.md R6)
- [X] T043 [US1] Escrever teste de integração de `info` e `list --json` contra o `limactl` real com `LIMA_HOME` temporário em `internal/lima/integration_test.go` com `//go:build integration` (research.md R18)

### Implementation for User Story 1

- [X] T044 [P] [US1] Implementar `info` com decodificação tipada só dos campos consumidos em `internal/lima/info.go` conforme `data-model.md` `Environment.LimaVersion`, `Environment.LimaHome`, `Environment.VMTypes`, `Environment.HostOS` e `Environment.HostArch` (research.md R5)
- [X] T045 [P] [US1] Implementar `list --json` com as regras de parsing e decodificação tipada em `internal/lima/list.go` conforme `data-model.md` `Instance.Name`, `Instance.Status`, `Instance.Dir`, `Instance.VMType`, `Instance.Arch`, `Instance.Protected`, `Instance.MinimumLimaVersion`, `Instance.Message`, `Instance.Errors`, `AllocatedResources.CPUs`, `AllocatedResources.Memory` e `AllocatedResources.Disk` (contracts/limactl.md; spec FR-012, FR-013, FR-014, FR-019, FR-037)
- [X] T046 [P] [US1] Implementar o mapeamento de status do Lima para `ObservedState` em `internal/lima/status.go` conforme `data-model.md` `ObservedState` (spec FR-013, FR-018)
- [X] T047 [US1] Implementar a descoberta do ambiente e a derivação de `Readiness` em `internal/environment/discovery.go` conforme `data-model.md` `Environment.Readiness`, `Environment.Prerequisites` e `Prerequisite.Required` (spec FR-001, FR-004, FR-011)
- [X] T048 [P] [US1] Implementar a detecção do QEMU e da versão em `internal/environment/qemu.go` conforme `data-model.md` `Prerequisite.Status` e `Prerequisite.DetectedVersion`
- [X] T049 [P] [US1] Implementar a leitura de `/etc/os-release` em `internal/environment/osrelease.go` e a orientação por condição, com rótulo de privilégios de administrador, em `internal/environment/guidance.go` conforme `data-model.md` `InstallationGuidance.Summary`, `InstallationGuidance.Commands` e `InstallationGuidance.DocumentationURL` (research.md R16; spec FR-007, FR-008, FR-056)
- [X] T050 [US1] Implementar o store de inventário com presença `Present`/`Absent`/`Unknown` e indicador "Outdated" em `internal/inventory/store.go` conforme `data-model.md` `Observation.Sequence`, `Observation.StartedAt`, `Observation.Outcome`, `Observation.Instances` e `Observation.Error` (research.md R6; spec FR-012, FR-020)
- [X] T051 [US1] Implementar o carregamento inicial e a atualização manual (sem polling) em `internal/inventory/refresh.go`, sem estado persistido, com testes em `internal/inventory/refresh_test.go` (spec FR-017, FR-049)
- [X] T052 [P] [US1] Implementar a barra de ambiente (versão, sistema, arquitetura, Lima home, avisos, Refresh) em `internal/ui/environment_bar.go` (contracts/ui.md; spec FR-002, FR-003, FR-006)
- [X] T053 [P] [US1] Implementar a visão de Guided Setup e de ambiente incompatível com comandos copiáveis, link oficial e "Check again" desabilitado durante a descoberta em `internal/ui/setup_view.go` (contracts/ui.md, View States; spec FR-005–FR-011)
- [X] T054 [P] [US1] Implementar a lista de instâncias (ordem alfabética, indicador e texto de status, alerta de `errors`, truncamento com tooltip, rolagem, seleção preservada) em `internal/ui/instance_list.go` (contracts/ui.md, Status Indicator e Instance List)
- [X] T055 [P] [US1] Implementar o painel de detalhes somente leitura com recursos rotulados "Allocated", "Not available" e estado sem seleção em `internal/ui/details_view.go` (contracts/ui.md, Details Panel; spec FR-014, FR-015)
- [X] T056 [US1] Implementar os estados `Loading`, `Empty` (com `limactl start` copiável), `InventoryError` e a faixa "Outdated" em `internal/ui/states.go` (contracts/ui.md, View States; spec FR-016, FR-020, FR-051)
- [X] T057 [US1] Ligar descoberta, inventário e visões, com atalho Ctrl+R e navegação por teclado, em `internal/ui/window.go` e `cmd/lima-desktop/main.go` (contracts/ui.md, Keyboard; spec FR-017, FR-054)
- [X] T058 [US1] Escrever testes de interface com `fyne.io/fyne/v2/test` para estados vazio, setup, incompatível e lista em `internal/ui/inventory_ui_test.go`

**Checkpoint**: User Story 1 funcional e testável de forma independente (MVP)

---

## Phase 4: User Story 2 - Instance Lifecycle Management (Priority: P2)

**Goal**: Iniciar, desligar e reiniciar instâncias com confirmação, progresso, conflito impedido e estado confirmado pelo Lima

**Independent Test**: Iniciar, reiniciar e desligar uma instância pela aplicação, conferindo cada estado final com a CLI (spec.md, User Story 2; quickstart.md, US2)

### Tests for User Story 2

- [X] T059 [P] [US2] Escrever testes table-driven da função pura de disponibilidade para Start, Stop e Restart em todos os estados, ambiente não pronto, operação ativa e instância incompatível em `internal/inventory/availability_test.go` (data-model.md, Action availability)
- [X] T060 [P] [US2] Escrever testes do rastreador de operações (uma por instância, várias instâncias simultâneas, transições, confirmação só com sequência posterior ao término, `Unconfirmed` após 10 s, limiares de demora) em `internal/inventory/operations_test.go` para `data-model.md` `Operation.State`, `Operation.SlowThreshold` e `OperationResult.Outcome`
- [X] T061 [P] [US2] Escrever testes de contrato dos argumentos de `start`, `stop` e `restart` (sem `--force`, sem flags de criação ou edição, com `--`, revalidação antes de `start`) em `internal/lima/actions_test.go` (contracts/limactl.md; research.md R8; spec FR-026, FR-031, FR-046)
- [X] T062 [P] [US2] Escrever testes do diagnóstico (código de saída, mensagens filtradas, `errors` e `message`, redação) em `internal/lima/diagnostic_test.go` para `data-model.md` `Diagnostic.ExitCode`, `Diagnostic.Messages` e `Diagnostic.InstanceErrors` (research.md R11)

### Implementation for User Story 2

- [X] T063 [P] [US2] Implementar a função pura de disponibilidade e os motivos em inglês em `internal/inventory/availability.go` (data-model.md, Action availability; spec FR-011, FR-019, FR-023, FR-024, FR-025, FR-055, FR-056)
- [X] T064 [P] [US2] Implementar `start`, `stop` e `restart` com grupo de processos próprio e sem cancelamento por contexto em `internal/lima/actions.go` (contracts/limactl.md; research.md R12; spec FR-021, FR-022, FR-023, FR-031, FR-046)
- [X] T065 [P] [US2] Implementar a montagem do diagnóstico em `internal/lima/diagnostic.go` conforme `data-model.md` `Diagnostic.ExitCode`, `Diagnostic.Messages` e `Diagnostic.InstanceErrors` (research.md R11; spec FR-037, FR-041, FR-042)
- [X] T066 [US2] Implementar o rastreador de operações com revalidação, execução em goroutine com ciclo de vida definido, confirmação por observação e resultado estruturado em `internal/inventory/operations.go` conforme `data-model.md` `Operation.Kind`, `Operation.InstanceName`, `Operation.StartedAt`, `Operation.SlowThreshold`, `Operation.State`, `OperationResult.Outcome`, `OperationResult.Context`, `OperationResult.Cause` e `OperationResult.Retryable` (research.md R6, R8, R12; spec FR-026, FR-027, FR-028, FR-029, FR-030, FR-039, FR-040)
- [X] T067 [P] [US2] Implementar os diálogos de confirmação de Stop e Restart com o comando da CLI exibido em `internal/ui/dialogs.go` (contracts/ui.md, Dialogs; spec FR-022, FR-023, FR-023a)
- [X] T068 [P] [US2] Implementar "Show CLI command" com cópia para cada ação em `internal/ui/cli_command.go` (contracts/ui.md, CLI Command; contracts/limactl.md, User-facing equivalent commands; spec FR-058) — nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md): o arquivo `internal/ui/cli_command.go` nunca existiu no histórico do repositório; a funcionalidade está em `internal/ui/actions.go` (`showCommands`, diálogo "CLI commands") e `internal/ui/dialogs.go` (comando equivalente na confirmação), sobre `lima.CLICommand` em `internal/lima/actions.go`
- [X] T069 [US2] Implementar as ações da linha e do painel, com motivo de indisponibilidade, em `internal/ui/actions.go` (contracts/ui.md, Row Actions e Actions; spec FR-025, FR-052, FR-055)
- [X] T070 [US2] Implementar o feedback de operação (rótulo, tempo decorrido, aviso de demora, "Lima reports" × "Requested", resultado persistente, contador na barra) via `fyne.Do` em `internal/ui/operation_feedback.go` (contracts/ui.md, Operation Feedback e Details Panel; research.md R2; spec FR-029, FR-038, FR-039, FR-040, FR-041)
- [X] T071 [US2] Implementar a área Troubleshoot (caminho do log copiável, "Open logs folder" com fallback, último diagnóstico, "Check environment again", avisos degradados) em `internal/ui/troubleshoot.go` (contracts/ui.md, Troubleshoot Area; spec FR-042, FR-043c)
- [X] T072 [US2] Escrever testes de interface para diálogos de Stop e Restart (confirmar, cancelar), ações desabilitadas com motivo e responsividade durante operação em `internal/ui/lifecycle_ui_test.go` (spec FR-043, SC-004)

**Checkpoint**: User Stories 1 e 2 funcionam de forma independente

---

## Phase 5: User Story 3 - Instance Details and Safe Deletion (Priority: P3)

**Goal**: Exibir os detalhes completos e excluir instâncias elegíveis com confirmação por nome

**Independent Test**: Comparar os detalhes com o Lima e excluir uma instância descartável, verificando que o cancelamento e o nome incorreto a preservam (spec.md, User Story 3; quickstart.md, US3)

### Tests for User Story 3

- [X] T073 [P] [US3] Acrescentar à tabela de disponibilidade os casos de Delete (`Stopped`, `Running`, `Broken`, protegida) em `internal/inventory/availability_test.go` para `data-model.md` `Instance.Protected`
- [X] T074 [P] [US3] Escrever testes de contrato dos argumentos de `delete` e da recusa por proteção em `internal/lima/actions_delete_test.go` (contracts/limactl.md, Known Behaviors; spec FR-024, FR-031, FR-034, FR-046)
- [X] T075 [P] [US3] Escrever testes do diálogo de exclusão (igualdade exata, maiúsculas, espaços, Enter no campo não confirma, cancelar preserva) em `internal/ui/delete_dialog_test.go` (spec FR-032, FR-033)

### Implementation for User Story 3

- [X] T076 [P] [US3] Implementar `delete` sem `--force` e a confirmação por ausência na listagem em `internal/lima/actions.go` e `internal/inventory/operations.go` conforme `data-model.md` `Operation.Kind` (contracts/limactl.md)
- [X] T077 [P] [US3] Completar o painel de detalhes com todos os campos do FR-035, erros com redação e indicação de proteção em `internal/ui/details_view.go` (spec FR-034, FR-035, FR-036)
- [X] T078 [US3] Implementar o diálogo de exclusão com digitação do nome, aviso de irreversibilidade e comando da CLI em `internal/ui/delete_dialog.go` (contracts/ui.md, Dialogs e Keyboard)
- [X] T079 [US3] Expor Delete somente no painel de detalhes e ligá-lo ao rastreador de operações em `internal/ui/actions.go` (contracts/ui.md, Row Actions; research.md R20)

**Checkpoint**: User Stories 1, 2 e 3 funcionam de forma independente

---

## Phase 5b: User Story 3 - Guest Operating System (Priority: P3)

**Goal**: Informar o sistema operacional de cada instância (spec FR-059–FR-061, SC-011)

**Independent Test**: Instâncias desligadas mostram o tipo; instâncias em execução mostram a distribuição do próprio convidado, sem que nenhuma seja iniciada pela consulta

- [X] T101 [P] [US3] Escrever testes de `config.os`, da consulta ao convidado (argumentos, `--start=false`, limites, sanitização) em `internal/lima/guest_test.go` e `internal/lima/list_test.go` para `data-model.md` `Instance.OS` e `GuestOS.Name` (research.md R25)
- [X] T102 [P] [US3] Escrever testes das regras de consulta e descarte em `internal/inventory/guests_test.go` para `data-model.md` `GuestOS.InstanceName` e `GuestOS.NextAttempt`
- [X] T103 [US3] Implementar `Instance.OS` em `internal/lima/list.go` e a consulta em `internal/lima/guest.go` conforme `data-model.md` `Instance.OS` e `GuestOS.Name` (spec FR-059, FR-061)
- [X] T104 [US3] Implementar o cache em memória em `internal/inventory/guests.go` conforme `data-model.md` `GuestOS.InstanceName`, `GuestOS.Name` e `GuestOS.NextAttempt` (spec FR-060)
- [X] T105 [US3] Exibir o sistema na lista e nos detalhes e ligar a consulta à atualização automática em `internal/ui/instance_list.go`, `internal/ui/details_view.go`, `internal/ui/window.go` e `cmd/lima-desktop/main.go` (spec FR-059, FR-060)
- [X] T106 [US3] Escrever testes de integração nas duas versões do Lima: consulta em instância desligada não a inicia, em `internal/lima/integration_test.go`; e, com `LIMA_DESKTOP_IT_LIFECYCLE=1`, consulta em instância em execução em `internal/lima/lifecycle_integration_test.go` (constituição VI; research.md R18, R25)

---

## Phase 6: User Story 4 - External Changes and Failure Recovery (Priority: P4)

**Goal**: Refletir alterações externas em até 5 segundos, recuperar estado após reabertura e garantir uma única cópia

**Independent Test**: Alterar instâncias pela CLI com a aplicação aberta, encerrar a aplicação com instâncias em execução e com operação em andamento e abrir uma segunda cópia (spec.md, User Story 4; quickstart.md, US4)

### Tests for User Story 4

- [X] T080 [P] [US4] Escrever testes do poller (intervalo de 2 s com relógio injetável, ciclo pulado se o anterior não terminou, ciclo imediato na atualização manual, encerramento da goroutine ao cancelar o contexto) em `internal/inventory/poller_test.go` (research.md R6)
- [X] T081 [P] [US4] Escrever testes da redescoberta automática quando o executável não é encontrado em `internal/inventory/rediscovery_test.go` (research.md R10)
- [X] T082 [P] [US4] Escrever testes do canal de instância única (cliente e servidor, mensagem inválida, conexão ociosa, socket obsoleto, diretório inseguro) em `internal/singleinstance/singleinstance_test.go` (contracts/single-instance.md)
- [X] T083 [P] [US4] Escrever testes de interface para instância selecionada excluída externamente, regras de foco e aviso de encerramento com operações em andamento em `internal/ui/recovery_ui_test.go` (spec FR-045, FR-048)

### Implementation for User Story 4

- [X] T084 [US4] Implementar o poller com ciclo de vida definido em `internal/inventory/poller.go` (research.md R6; spec FR-044)
- [X] T085 [US4] Implementar a redescoberta automática do ambiente em `internal/inventory/rediscovery.go` (research.md R10)
- [X] T086 [US4] Implementar o aviso "Instance <name> no longer exists", a limpeza da seleção e as regras de foco em `internal/ui/window.go` (contracts/ui.md, Notifications e Keyboard; spec FR-045)
- [X] T087 [US4] Implementar o aviso de encerramento com operações em andamento (`Running` e `Confirming`) por interceptação do fechamento, sem interromper processos, em `internal/ui/quit.go` (contracts/ui.md, Dialogs; spec FR-047, FR-048; data-model.md, Operation)
- [X] T088 [US4] Implementar o canal de instância única em `internal/singleinstance/singleinstance.go` (contracts/single-instance.md; research.md R13)
- [X] T089 [US4] Integrar a instância única ao `main`, com `RequestFocus` e faixa "Lima Desktop is already running" em `cmd/lima-desktop/main.go` e `internal/ui/banner.go` (contracts/ui.md, Notifications; spec FR-057)
- [X] T090 [US4] Escrever teste de integração de ciclo de vida completo, medindo também o tempo entre uma alteração feita pela CLI e sua aplicação no store (meta de 5 s do SC-006), com `LIMA_DESKTOP_IT_LIFECYCLE=1`, `LIMA_HOME` temporário e nunca instâncias reais, em `internal/lima/lifecycle_integration_test.go` com `//go:build integration` (research.md R18)

**Checkpoint**: Todas as user stories funcionam de forma independente

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Documentação, quality gates e validação final

- [X] T091 [P] Criar `docs/architecture.md` com os pacotes implementados, suas responsabilidades e as dependências permitidas (plan.md; Governance, Project structure registry)
- [X] T092 [P] Criar `docs/learning/001-instance-manager.md` com os conceitos de Go usados, onde aparecem no código e links oficiais (constituição, princípio IX)
- [X] T093 [P] Completar `README.md` com uso, requisitos, Linux AMD64 como **única** plataforma suportada nesta versão (macOS e Windows em validação futura, constituição VII), limitação de leitor de tela (research.md R17) e comandos `make check`, `make sonar` e `make verify`, refletindo apenas o comportamento implementado
- [X] T094 [P] Registrar a funcionalidade na seção `Unreleased` de `CHANGELOG.md`
- [X] T095 Revisar todas as fixtures em `internal/lima/testdata/` para garantir anonimização completa (AGENTS.md 3.1)
- [X] T096 Executar `make check` e corrigir as falhas, sem enfraquecer testes ou lint (AGENTS.md 4.8), usando o `Makefile`
- [X] T097 Executar `make verify` (pipeline de qualidade: `check` e `sonar`) e obter aprovação do quality gate "Sonar way" com cobertura ≥ 80% no código novo e todos os security hotspots revisados (research.md R19), usando o `Makefile` e o `sonar-project.properties`
- [X] T098 Executar os testes de integração, inclusive o de ciclo de vida com confirmação do responsável (download de imagem), conforme `specs/001-instance-manager/quickstart.md`
- [X] T099 Executar os cenários de validação manual US1–US4, Troubleshoot e Security Checks de `specs/001-instance-manager/quickstart.md` e registrar o resultado
- [X] T100 Verificar os critérios SC-001 a SC-010 de `specs/001-instance-manager/spec.md` contra os resultados de T096–T099 e o Definition of Done da constituição


Resultado de T099 e T100 em [validation.md](validation.md).

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: sem dependências; T011 depende da confirmação do responsável
- **Foundational (Phase 2)**: depende do Setup; bloqueia todas as user stories
- **User Stories (Phases 3–6)**: dependem da fase Foundational; seguem a ordem de prioridade P1 → P4
- **Polish (Phase 7)**: depende das user stories concluídas

### User Story Dependencies

- **US1 (P1)**: depende apenas da fase Foundational
- **US2 (P2)**: usa o inventário da US1 (T050) para revalidação e confirmação
- **US3 (P3)**: usa o rastreador de operações da US2 (T066) e o painel da US1 (T055)
- **US4 (P4)**: usa o store da US1 (T050) e o rastreador da US2 (T066)

### Within Each User Story

- Testes antes da implementação correspondente
- Pacotes `lima` e `environment` antes de `inventory`; `inventory` antes de `ui`
- Ligação no `cmd/lima-desktop/main.go` por último

### Parallel Opportunities

- Setup: T004, T005, T006, T008, T009 e T010 em paralelo
- Foundational: T012–T016, T017–T025 e T031–T032 em paralelo; T029 e T030 após T027
- Cada fase de user story: os testes marcados [P] em paralelo; implementações [P] em arquivos distintos em paralelo

---

## Parallel Example: User Story 1

```text
# Testes da US1 em paralelo:
T037 internal/lima/info_test.go
T038 internal/lima/list_test.go
T039 internal/environment/discovery_test.go
T040 internal/environment/qemu_test.go
T041 internal/environment/guidance_test.go
T042 internal/inventory/store_test.go

# Implementações independentes da US1 em paralelo:
T044 internal/lima/info.go
T045 internal/lima/list.go
T046 internal/lima/status.go
T048 internal/environment/qemu.go
T049 internal/environment/osrelease.go e guidance.go
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Concluir a Phase 1 (Setup)
2. Concluir a Phase 2 (Foundational)
3. Concluir a Phase 3 (US1)
4. **Parar e validar**: cenários US1 do quickstart, `make check` e `make sonar`
5. Ao fim de cada tarefa, explicar os conceitos de Go usados e atualizar a nota de aprendizado

### Incremental Delivery

1. Setup + Foundational → base pronta
2. US1 → validar → incremento utilizável (MVP: diagnóstico e inventário)
3. US2 → validar → ciclo de vida
4. US3 → validar → detalhes e exclusão segura
5. US4 → validar → alterações externas e recuperação
6. Polish → quality gates finais e documentação

---

## Notes

- [P] tasks = different files, no dependencies
- T080 e T084 (polling) foram antecipadas para a US2: sem atualização automática, uma operação longa
  deixaria o inventário marcado como "Outdated"
- Testes de integração rodam sempre no Lima 2.0.0 e 2.3.0 (`make test-integration`, research.md R18);
  T043 foi antecipada junto com T030 e valida a saída bruta, sem depender dos decodificadores da US1
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group, somente quando o responsável pedir (AGENTS.md 4.6), em Conventional Commits
- Stop at any checkpoint to validate story independently
- Tarefas que instalam software, alteram o SonarQube ou baixam imagens exigem confirmação prévia do responsável (AGENTS.md 4.5)
