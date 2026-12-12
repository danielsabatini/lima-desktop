---

description: "Task list for macOS Support (036)"
---

# Tasks: macOS Support

**Input**: Design documents from `specs/036-macos-support/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: Obrigatórios (Princípio VI e TDD do `CONTRIBUTING.md`): cada tarefa de teste precede a implementação correspondente e deve falhar antes dela.

**Organization**: Por User Story, em ordem de prioridade: US1, US2 e US4 (P1), US3 (P2), US5 (P3).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos diferentes, sem dependência pendente)
- **[Story]**: User Story da [spec.md](spec.md)

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Permitir executar os gates no macOS.

- [X] T001 Aceitar `Darwin-arm64` em `scripts/fetch-lima.sh`, com os checksums oficiais de Lima `2.0.0` e `2.3.0` para macOS fixados por versão e arquitetura (research R11)
- [X] T002 [P] Usar `http://host.docker.internal:9000` como `SONAR_HOST_URL` padrão do contêiner do scanner no macOS em `Makefile`, sem mudar o Linux (research R12; contracts/macos.md Make Targets)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Deixar `make lint` e `make test` aprovados no macOS; bloqueia todas as histórias.

- [X] T003 [P] Tornar `ComputeInstanceHostConsumption` não exportada em `internal/inventory/monitoring_host_processes.go` e ajustar os testes do pacote (research R2; correção fora do escopo funcional, necessária ao gate)
- [X] T004 [P] Escrever teste para identificador de dispositivo sem overflow em `internal/platform/allocated_size_test.go` e corrigir a conversão de `stat.Dev` (G115) em `internal/platform/allocated_size_unix.go`
- [X] T005 [P] Renomear `internal/platform/console_linux.go` para `internal/platform/console_unix.go` com build tag `unix`, ajustar `internal/platform/console_other.go` para `!unix` e confirmar que `TestValidateSerialSocket` e `TestRunSerialConsole*` passam no macOS (research R4)
- [X] T006 Investigar por que o pipeline do Linux aprovou a `v0.1.0` com o apontamento da T003 e registrar a causa em `specs/036-macos-support/validation.md` (research R2)

**Checkpoint**: `make fmt-check vet vet-portable lint vuln` aprovados no macOS; os testes restantes que falham são os de métricas (US3).

---

## Phase 3: User Story 1 - Manage Instances on a Mac (Priority: P1) 🎯 MVP

**Goal**: Administrar instâncias no Mac como no Linux, inclusive com o aplicativo aberto pelo Finder.

**Independent Test**: Criar, iniciar, desligar e excluir uma instância `vz` pela aplicação e conferir no `limactl list` ([quickstart.md](quickstart.md) cenários 3 e 4).

### Tests for User Story 1

- [X] T007 [P] [US1] Escrever testes da busca do `limactl` com `LIMACTL`, `PATH` e diretórios oficiais injetados, inclusive arquivo sem permissão de execução e caminho relativo, em `internal/lima/locate_test.go` (ordem de busca) e `internal/platform/lima_dirs_darwin_test.go` (lista de diretórios) (data-model.md `limactl` Search Path)
- [X] T008 [P] [US1] Escrever testes de memória total e espaço livre no macOS em `internal/platform/resources_darwin_test.go` e `internal/platform/resources_unix_test.go`
- [X] T009 [P] [US1] Escrever testes de diagnóstico no macOS (Lima como único pré-requisito, drivers listados, orientação de instalação para macOS) em `internal/environment/discovery_test.go` e `internal/environment/guidance_test.go`
- [X] T010 [P] [US1] Escrever teste que adiciona o diretório do `limactl` ao `PATH` dos processos do Lima quando ausente, e que não altera um `PATH` que já o contém, em `internal/lima/runner_test.go` (research R3)

### Implementation for User Story 1

- [X] T011 [US1] Implementar a busca nos diretórios oficiais em `internal/platform/locate_darwin.go` (com equivalente vazio para os demais sistemas) e usá-la em `internal/lima/locate.go` (FR-003; data-model.md `limactl` Search Path)
  - Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): `internal/platform/locate_darwin.go` nunca existiu; a busca está em `internal/platform/lima_dirs_darwin.go` (`LimaInstallDirs`), com o equivalente vazio em `internal/platform/lima_dirs_other.go`.
- [X] T012 [US1] Implementar o ajuste de `PATH` dos processos do Lima em `internal/lima/runner.go` (research R3)
- [X] T013 [P] [US1] Implementar `HostMemory` e `FreeSpace` no macOS em `internal/platform/resources_darwin.go` com `hw.memsize` e `Statfs`, restringindo `internal/platform/resources_other.go` aos demais sistemas (FR-004)
- [X] T014 [P] [US1] Implementar pré-requisitos e orientação de instalação do macOS em `internal/environment/discovery.go` e `internal/environment/guidance.go`, sem exigir QEMU (FR-002, FR-006)
- [X] T015 [US1] Capturar saídas reais anonimizadas de `limactl list --json` e `limactl info` no macOS com instâncias `vz` e `qemu` em `internal/lima/testdata/` e escrever os testes de contrato correspondentes em `internal/lima/` (Princípio VI)

**Checkpoint**: Cenários 3 e 4 do [quickstart.md](quickstart.md) passam.

---

## Phase 4: User Story 2 - Access Instances from the Mac (Priority: P1)

**Goal**: **Shell** e **Console** no Terminal sem shell com entrada do usuário; tela nativa do `vz`; VNC de `qemu` pelo visualizador nativo ou indisponível com motivo.

**Independent Test**: [quickstart.md](quickstart.md) cenário 5.

### Tests for User Story 2

- [X] T016 [P] [US2] Escrever testes das regras puras de **Console** e **Display** por driver, tela e estado, com os textos de [contracts/ui.md](contracts/ui.md), em `internal/inventory/availability_test.go` (data-model.md Instance Access Rules)
- [X] T017 [P] [US2] Escrever testes da requisição do Terminal: permissões do diretório e dos arquivos, conteúdo do `.command` só com caminhos da aplicação e aspas seguras, recusa de dono diferente, permissão aberta, caminho fora do diretório privado e `argv[0]` não permitido, e remoção dos arquivos antes da execução, em `internal/platform/terminal_request_test.go` (data-model.md Terminal Request.Directory, Terminal Request.`request-<random>.json`, Terminal Request.`request-<random>.command`, Terminal Request.Lifetime, Terminal Request.Validation)
- [X] T018 [P] [US2] Escrever testes do comando de abertura do Terminal no macOS (`/usr/bin/open -a Terminal <arquivo>`) em `internal/platform/terminal_request_test.go` (o Linux mantém os casos de `internal/platform/terminal_test.go`)
- [X] T019 [P] [US2] Escrever testes do arquivo `.vncloc` (permissões, URL, senha imprimível, remoção) em `internal/platform/viewer_screensharing_test.go` (data-model.md VNC Connection File.File, VNC Connection File.Content, VNC Connection File.Lifetime)
- [X] T020 [P] [US2] Escrever testes de `limactl edit` com `video.display` `vz` e `none` e recusa de valores inválidos em `internal/lima/edit_test.go`
- [X] T021 [P] [US2] Escrever testes de UI da opção de tela por driver (rótulo e valores) e dos motivos de indisponibilidade em `internal/ui/edit_test.go` e `internal/ui/display_test.go` ([contracts/ui.md](contracts/ui.md))

### Implementation for User Story 2

- [X] T022 [US2] Implementar as regras de **Console** e **Display** por driver em `internal/inventory/availability.go`, mantendo os textos do Linux (FR-007, FR-008, FR-018)
- [X] T023 [US2] Implementar a criação, leitura, validação e execução da requisição do Terminal em `internal/platform/terminal_request.go` e a abertura pelo Terminal em `internal/platform/terminal_darwin.go`, restringindo `terminalCommand` de `internal/platform/terminal.go` por plataforma (FR-005; research R5)
  - Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): `internal/platform/terminal_darwin.go` nunca existiu; a abertura pelo Terminal (`terminalOpenCommand`, `/usr/bin/open -a Terminal`) está em `internal/platform/terminal_request.go` (build tag `unix`), com `internal/platform/terminal_request_other.go` para os demais sistemas.
- [X] T024 [US2] Tratar a flag interna `--terminal-request` antes do lock de instância única em `cmd/lima-desktop/main.go` ([contracts/macos.md](contracts/macos.md))
- [X] T025 [US2] Aceitar `video.display` `vz` em `internal/lima/edit.go` (FR-007; research R7)
- [X] T026 [US2] Mostrar a opção de tela conforme o driver e os novos motivos em `internal/ui/edit_dialog.go` e `internal/ui/actions.go` ([contracts/ui.md](contracts/ui.md))
- [X] T027 [US2] Implementar a abertura do VNC pelo Compartilhamento de Tela em `internal/platform/viewer_screensharing.go` e validar no Mac se a conexão com o VNC do QEMU funciona sem pedir senha; se não funcionar, desativar o visualizador no macOS e usar o motivo de [contracts/ui.md](contracts/ui.md), registrando o resultado em `specs/036-macos-support/research.md` R8 (FR-009)
- [X] T028 [US2] Validar o efeito de fechar a janela nativa do `vz` em um `LIMA_HOME` dedicado e registrá-lo em `specs/036-macos-support/research.md` R7 (Edge Cases). Observado em uma VM real: fechar a janela encerra a VM (R7)

**Checkpoint**: Cenário 5 do [quickstart.md](quickstart.md) passa.

---

## Phase 5: User Story 4 - Develop and Verify on a Mac (Priority: P1)

**Goal**: Todos os gates aprovados no macOS, localmente e no pipeline.

**Independent Test**: `make verify` aprovado no macOS e `make check` no Linux ([quickstart.md](quickstart.md) cenário 1).

- [X] T029 [US4] Fazer as fixtures de integração usarem o driver padrão do computador e declarar o requisito de QEMU nos testes que dependem dele (snapshots e VNC), com motivo registrado ao ignorar, em `internal/lima/integration_test.go` e nos demais `internal/lima/*_integration_test.go`; criar o `LIMA_HOME` dos testes em caminho curto no macOS (limite de 104 caracteres do socket Unix) e testar `video.display: vz` com o `limactl` real (research R11)
- [X] T030 [US4] Executar `make test-integration` no macOS com Lima `2.0.0` e `2.3.0` e corrigir as diferenças encontradas
- [X] T031 [US4] Adicionar o job `validate-macos` em runner macOS Apple Silicon a `.github/workflows/release.yml`, com permissões mínimas, e tornar `publish-release` dependente dele sem publicar artefatos macOS ([contracts/macos.md](contracts/macos.md) Pipeline)
- [X] T032 [US4] Documentar no `CONTRIBUTING.md` os pré-requisitos do macOS e a criação do projeto e do token no SonarQube local, sem versionar tokens (research R12)

**Checkpoint**: Gates do Princípio VI aprovados nas duas plataformas.

---

## Phase 6: User Story 3 - Monitor the Mac and Its Instances (Priority: P2)

**Goal**: Métricas nativas do Mac e do consumo das instâncias; o que não existir aparece como indisponível.

**Independent Test**: [quickstart.md](quickstart.md) cenário 6.

### Tests for User Story 3

- [X] T033 [P] [US3] Escrever testes da amostra do computador no macOS (CPU, memória, armazenamento, disco e rede conhecidos; desconhecidos sem cgo) em `internal/platform/host_metrics_darwin_test.go` e `internal/platform/darwin_units_test.go`, ajustando `TestReadHostSample` às plataformas (data-model.md Host Sample)
- [X] T034 [P] [US3] Escrever testes da árvore de processos e da validação de PID pelo horário de início, inclusive PID reutilizado e arquivo de PID remanescente, em `internal/platform/process_metrics_unix_test.go` (data-model.md Host Sample; FR-011)
- [X] T035 [P] [US3] Escrever teste de UI que mostra `Not available on macOS` para métrica desconhecida em `internal/ui/monitoring_ui_test.go` ([contracts/ui.md](contracts/ui.md))

### Implementation for User Story 3

- [X] T036 [US3] Implementar a amostra do computador com Mach, IOKit e `getifaddrs` em `internal/platform/host_metrics_darwin.go` e o estado desconhecido em `internal/platform/host_metrics_darwin_nocgo.go`, restringindo `internal/platform/host_metrics_other.go` (FR-010; research R6)
- [X] T037 [US3] Implementar processos com `kern.proc.all` e `proc_pid_rusage` em `internal/platform/process_metrics_darwin.go` e o estado desconhecido em `internal/platform/process_metrics_darwin_nocgo.go`, restringindo `internal/platform/process_metrics_other.go` (FR-011; research R6)
- [X] T038 [US3] Exibir métricas desconhecidas como indisponíveis (FR-010, SC-004): o mecanismo existente (`Not available`) já cobre o macOS, e o teste de regressão da T035 o comprova
- [X] T039 [US3] Comparar com o Monitor de Atividade e registrar a diferença medida em `specs/036-macos-support/validation.md` (SC-003)

**Checkpoint**: `make test` aprovado no macOS; cenário 6 do [quickstart.md](quickstart.md) passa.

---

## Phase 7: User Story 5 - Get Lima Desktop for macOS (Priority: P3)

**Goal**: `.app` local com nome, ícone e versão; nada publicado.

**Independent Test**: [quickstart.md](quickstart.md) cenário 2.

- [X] T040 [P] [US5] Escrever o rótulo do modificador de atalhos por plataforma em um único ponto de `internal/ui/`, com teste, e usá-lo em **Help → Keyboard shortcuts** (FR-013; research R9)
- [X] T041 [US5] Criar `scripts/package-macos-app.sh` (estrutura, `Info.plist`, `.icns` com ferramentas nativas, assinatura *ad-hoc*) e `scripts/validate-macos-app.sh`, com os alvos `package-macos-app` e `validate-macos-app` no `Makefile`; se o `sips` não converter SVG, versionar o PNG de origem gerado a partir de `internal/ui/assets/icon.svg` ([contracts/macos.md](contracts/macos.md) Application Bundle; research R10)
- [X] T042 [US5] Fazer `make install-icon` e `make uninstall-icon` informarem no macOS que o ícone vem do `.app` em `Makefile` ([contracts/macos.md](contracts/macos.md) Make Targets)

**Checkpoint**: Cenários 2, 3 e 7 do [quickstart.md](quickstart.md) passam.

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T043 [P] Atualizar `README.md`, `docs/user-guide.md` (atalhos, Console e Display por driver, limitações do macOS), `docs/release.md` (matriz de plataformas e `.app` local), `docs/architecture.md` (`golang.org/x/sys` no Darwin, cgo em `internal/platform`) e `SECURITY.md` (FR-017)
- [X] T044 [P] Registrar as mudanças visíveis em `CHANGELOG.md` na seção `[Unreleased]`
- [X] T045 [P] Criar `docs/learning/036-macos-support.md` com cgo, build tags, `syscall.Exec` e sysctl (Princípio IX)
- [X] T046 Executar `make verify` no macOS e `make check` no Linux AMD64, executar o [quickstart.md](quickstart.md) completo e registrar evidências e pendências em `specs/036-macos-support/validation.md` (SC-001 a SC-006). `make verify` no macOS, os gates no Linux e o quickstart (relato do responsável) registrados; o job no GitHub fica para a primeira tag

---

## Dependencies & Execution Order

- **Setup (Phase 1)** → **Foundational (Phase 2)** → histórias.
- **US1** não depende de outras histórias; **US2** usa a localização do `limactl` da US1 (T011) no Terminal; **US4** depende de T001 e das Phases 1–2 e fecha os gates depois de US1, US2 e US3 implementadas; **US3** é independente de US2; **US5** depende só da Phase 2.
- **Polish** depende de todas as histórias.
- Dentro de cada história: testes → implementação → validação.

## Parallel Execution Examples

- **Phase 2**: T003, T004 e T005 em arquivos diferentes.
- **US1**: T007, T008, T009 e T010; depois T013 e T014.
- **US2**: T016 a T021 (testes); depois T022, T025 e T027 em paralelo, seguidos de T023 → T024 e T026.
- **US3**: T033, T034 e T035; depois T036 e T037.
- **Polish**: T043, T044 e T045.

## Implementation Strategy

1. **MVP**: Phases 1–3 (US1): a aplicação administra instâncias no Mac, inclusive pelo Finder.
2. **Incremento 2**: US2 (acesso) e US4 (gates); só então o macOS pode ser declarado suportado na documentação (FR-017).
3. **Incremento 3**: US3 (monitoramento) e US5 (`.app`).
4. **Fechamento**: Phase 8, com `validation.md` e integração na `dev`.
