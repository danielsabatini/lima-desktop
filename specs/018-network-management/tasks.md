# Tasks: Network Management

**Input**: Design documents from `specs/018-network-management/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente (Princípio VI).

## Phase 1: Foundational — `internal/lima` (Contracts & CLI)

- [X] T001 [P] Capturar/anonimizar fixtures reais de `limactl network list --json` e `limactl network list` (Lima 2.0.0 e 2.3.0) em `internal/lima/testdata/` e escrever testes de contrato (incluindo reconciliação tabular no 2.0.0 e falha em divergência), validação de nome/modo/CIDR/interface e comandos copiáveis em `internal/lima/network_test.go` (contracts/limactl.md; spec FR-003, FR-006, FR-010, FR-018)
- [X] T002 Implementar `Network`, `NetworkMode`, `NetworkRequest`, `ParseGatewayCIDR`, `ValidateInterfaceName`, `NetworkCommand`, `Networks` e `Network` em `internal/lima/network.go` (data-model.md; research.md R1–R5)
- [X] T003 [P] Escrever testes de decodificação de `config.networks` (`InstanceNetwork`, `NetworksKnown`) em `internal/lima/list_test.go` e de `AttachNetworks`/`DetachNetworks` (`--set` e comando copiável) em `internal/lima/edit_test.go` (contracts/limactl.md; spec FR-011, FR-014)
- [X] T004 Implementar decodificação de `InstanceNetwork` em `internal/lima/list.go` e suporte a `AttachNetworks`/`DetachNetworks` em `internal/lima/edit.go` (data-model.md; research.md R6)

## Phase 2: Foundational — `internal/inventory` (Pure Rules & Tracker)

- [X] T005 [P] Escrever testes unitários das regras puras de rede (`NetworkInstances`, `CheckNetworkName`, `CheckNetworkGateway` com detecção de sobreposição de sub-rede e endereço de host válido, `CheckNetworkInterface`, `NetworkAttachBlock` para Linux < 2.3.0 e `CheckNetworkAction` cobrindo redes padrão, redes referenciadas, falha de observação e `NetworksKnown == false`) em `internal/inventory/networks_test.go` (data-model.md; spec FR-006, FR-007, FR-013, SC-002)
- [X] T006 Implementar regras puras de rede em `internal/inventory/networks.go` (data-model.md; research.md R3–R6)
- [X] T007 [P] Escrever testes de `NetworkChanges`, `RecheckEdit` e `ConfirmEdit` com `AttachNetworks`/`DetachNetworks` em `internal/inventory/editing_test.go` (spec FR-013, FR-014)
- [X] T008 Atualizar `internal/inventory/editing.go` com `NetworkChanges`, revalidação e confirmação de `Networks` (research.md R6)
- [X] T009 Escrever testes do `Tracker` para `TargetNetwork` (`Instance` vs `Disk` vs `Network`), isolamento de concorrência com nomes iguais, bloqueio de `Delete` durante `Edit` que anexa a rede, revalidação e confirmação de `Create` e `Delete` (incluindo `StateDiscarded` em falha de observação ou conflito de sub-rede e `StateUnconfirmed`) em `internal/inventory/network_operations_test.go` (data-model.md; spec FR-009, FR-010, FR-016, SC-002, SC-003, SC-005)
- [X] T010 Estender `internal/inventory/operations.go` e implementar `internal/inventory/network_operations.go` com `TargetNetwork`, `NetworkListFunc`, isolamento `(TargetType, Name)` e ciclo de vida de operações de rede (research.md R5–R7)

## Phase 3: User Story 4 — Activity TargetNetwork, Top Bar Entry & Help (Priority: P2, Foundation for UI)

**Independent Test**: Executar operações de instância, disco e rede com o mesmo nome e conferir a coluna `Type: Network` e o resumo na **Activity**, além do botão **Networks** na barra superior e da legenda no **Help**.

- [X] T011 [US4] Escrever testes de UI para `Type: Network` e resumo `"Network <name>"` em `internal/ui/activity_test.go` e atualizar `internal/ui/topbar_test.go` para o botão **Networks** e a legenda em **Help** (contracts/ui.md; spec FR-001, FR-016, FR-017, SC-005, SC-006)
- [X] T012 [US4] Implementar suporte a `TargetNetwork` em `internal/ui/operation_feedback.go` e `internal/ui/window.go`, `Services.NewNetworks` em `internal/ui/app.go`, botão **Networks** (SVG original) em `internal/ui/environment_bar.go`, legenda em `internal/ui/help_dialog.go` e ligação em `cmd/lima-desktop/main.go` (contracts/ui.md)

## Phase 4: User Stories 1 & 3 — Network Manager Modal (`list`, `create`, `delete`)

**Independent Test**: Abrir **Networks**, listar/atualizar, inspecionar redes padrão e personalizadas, criar rede inline nos modos `user-v2`/`shared`/`host`/`bridged` (validando CIDR, sobreposição e interface), bloquear `Delete` para redes padrão ou referenciadas e excluir rede personalizada digitando o nome, acompanhando na **Activity**.

- [X] T013 [US1] [US3] Escrever testes de UI em `internal/ui/network_test.go`: abertura única e fechamento com retorno de foco (`Esc`/`Close`), fechamento em mudança de ambiente, carregamento/vazio/erro com `Try again`, **Refresh**, detalhes (modo, `Default`/`Custom`, gateway/máscara/DHCP ou interface, `Configured on`, `CLI`, notas de modo e `limactl sudoers`), criação inline (`New network`, troca de modo entre CIDR e interface, validação de nome/CIDR/sobreposição/interface, Enter não envia, fechamento e confirmação na **Activity**), exclusão (`Delete` bloqueado para redes padrão e para redes conectadas a instâncias, confirmação digitando nome com nota `--force`) e encaixe em `800 × 600` e `1024 × 768` claro/escuro (contracts/ui.md; spec FR-001–FR-010, FR-017, SC-002–SC-006)
- [X] T014 [US1] [US3] Implementar o diálogo modal **Networks**, formulário inline e confirmação em `internal/ui/network_dialog.go`, `internal/ui/network_forms.go` e `internal/ui/network_confirm.go`, integrando em `internal/ui/window.go` (contracts/ui.md)

## Phase 5: User Story 2 — Network Tab in Details, Attach/Detach in Edit & Instance Notes (Priority: P1)

**Independent Test**: Conferir a 3ª aba **Network** no painel de detalhes (com contador e teclado), abrir **Edit** em instância `Stopped`, conectar e desconectar redes (incluindo rede `Missing` e bloqueio de modos privilegiados em Linux < 2.3.0), verificar preservação de opções avançadas e notas em **Instance information**.

- [X] T015 [P] [US2] Escrever testes de UI para a 3ª aba **Network** em `internal/ui/details_tabs_test.go`, para a seção **Networks** do diálogo **Edit** em `internal/ui/edit_networks_test.go` e para as notas de rede em `internal/ui/instance_notes_test.go` (contracts/ui.md; spec FR-011–FR-015, FR-017)
- [X] T016 [US2] Implementar a aba **Network** em `internal/ui/details_network.go`, `internal/ui/details_tabs.go` e `internal/ui/details_view.go`, a seção **Networks** em `internal/ui/edit_dialog.go` e as notas de rede em `internal/ui/instance_notes.go` (contracts/ui.md)

## Phase 6: Integration, Documentation & Quality Gates

- [X] T017 Escrever testes de integração em `internal/lima/network_integration_test.go` cobrindo `Networks` (incluindo fallback tabular no 2.0.0), `Create` (`user-v2` e `bridged`), `Delete` e `Edit`/`Rename` com `AttachNetworks`/`DetachNetworks` preservando opções avançadas no Lima **2.0.0** e **2.3.0** (spec FR-018, SC-001)
- [X] T018 Atualizar `internal/ui/readability_test.go` cobrindo o modal **Networks**, **Edit** com **Networks**, painel de detalhes com 3 abas e **Activity** em `800 × 600` e `1024 × 768` claro/escuro (spec FR-017, SC-006)
- [X] T019 [P] Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/018-network-management.md` (Princípio IX)
- [X] T020 Executar `make verify` (incluindo `gofmt`, `go vet` multiplataforma, `golangci-lint`, `go test -race`, integração 2.0.0 e 2.3.0, `govulncheck` e SonarQube com cobertura >= 80% no código novo) e registrar o resultado em `specs/018-network-management/validation.md` (spec SC-007)

## Phase 7: Validation Feedback — Lima Connection and Root Disk (2026-12-03)

**Independent Test**: Em uma instância com `user-v2`, abrir **Edit**, trocar **Lima connection (eth0)**
para a rede padrão e conectar `bridged`; conferir o comando, a aba **Network** com `eth0` primeiro e o
disco raiz fixo em **Disks** e **Storage**.

- [X] T021 Escrever testes de `PrimaryNetwork` e `PrimaryChangeProblem` em `internal/inventory/networks_test.go` e implementar em `internal/inventory/networks.go` (research.md R10; spec FR-013)
- [X] T022 Escrever testes de UI da escolha **Lima connection (eth0)**, das **Additional networks**, da troca `user-v2` → `bridged`, da recusa com `user-v2` extra e do disco raiz em `internal/ui/edit_networks_test.go`, `internal/ui/edit_disks_test.go` e `internal/ui/details_tabs_test.go` (spec FR-013, FR-019)
- [X] T023 Implementar a escolha e o disco raiz em `internal/ui/edit_dialog.go` e `internal/ui/details_storage.go`, e a `eth0` com métricas em `internal/ui/details_network.go`, com testes em `internal/ui/details_network_test.go` (spec FR-012, FR-019)
- [X] T025 Contar o disco raiz em **Storage (N)** e a `eth0` em **Network (N)**, com testes em `internal/ui/details_network_test.go` e `internal/ui/details_tabs_test.go` (spec FR-012, FR-019)
- [X] T024 Atualizar `README.md`, `CHANGELOG.md` e os artefatos desta especificação

## Phase 8: Scope Review — user-v2 Only (2026-12-03)

- [X] T026 Restringir a criação a `user-v2` em `internal/lima/network.go` e `internal/inventory/network_operations.go`, remover `ValidateInterfaceName` e `CheckNetworkInterface`, e atualizar os testes de contrato e de integração (research R11; spec FR-005, FR-006)
- [X] T027 Simplificar o formulário em `internal/ui/network_forms.go` e as notas em `internal/ui/network_dialog.go`; no **Edit**, oferecer as redes não `user-v2` conectadas somente para desconectar, com testes (spec FR-013)
- [X] T028 Avisar sobre uma segunda `user-v2` em `internal/ui/network_status.go` e no **Edit**, com testes (research R12; spec FR-015)
- [X] T029 Atualizar especificação, contratos, modelo de dados, roteiro, `README.md`, `CHANGELOG.md` e nota de aprendizado

- [X] T030 Simplificar o **Networks**: listar só redes `user-v2` (as ocultas contam na validação), tirar dos detalhes modo, máscara, faixa DHCP e classificação repetida, e mostrar só nome e sub-rede no **Edit**, com testes (spec FR-004)

- [X] T031 Pedir a sub-rede (`10.0.0.0/24`) e mostrar o gateway real (2º endereço) sem edição; usar a sub-rede no `--gateway`; mostrar sub-rede e gateway na lista, nos detalhes e no **Edit**, com testes unitários, de interface e de integração (research R13)

- [X] T032 Rodar `internal/ui` sem `-race`, exceto os testes com goroutines reais, unindo a cobertura em `Makefile`; atualizar `.gitignore` e `docs/architecture.md` (research R14)

- [X] T033 Ler os IPs do convidado (`GuestAddresses`, Debian e Alpine) e mostrar na aba **Network**, por interface, rede, sub-rede, IP, gateway e rota padrão, sem MAC e métrica, com testes (research R15; spec FR-012)
- [X] T034 Organizar as abas **Network** e **Storage** em grade de 3 colunas lida da esquerda para a direita como **Overview** (`NIC`, `Network name`, `Network address` / `IP address`, `Gateway`, `Route` / `Host SSH access`, `Guest hostname`), preservando seleções no polling e mantendo encaixe sem rolagem nem quebra de linha em 800 × 600 e 1024 × 768 (spec FR-012, FR-017)

## Dependencies & Execution Order

- **Phase 1 (`internal/lima`)**: T001 → T002; T003 → T004 (os dois pares podem rodar em paralelo).
- **Phase 2 (`internal/inventory`)**: depende da Phase 1. T005 → T006 e T007 → T008 em paralelo; depois T009 → T010.
- **Phase 3 (Activity, Top bar & Help)**: depende da Phase 2. T011 → T012.
- **Phase 4 (Network Manager Modal)** e **Phase 5 (Details Network Tab, Edit & Notes)**: dependem da Phase 3 (T013 → T014; T015 → T016).
- **Phase 6 (Integration, Docs & Verification)**: depende das fases anteriores (T017–T020).

Commits e integração na `dev` somente após `make verify` aprovado e confirmação do responsável.
