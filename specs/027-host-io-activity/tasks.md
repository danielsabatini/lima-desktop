---

description: "Task list for Host Disk and Network I/O Activity (027)"
---

# Tasks: Host I/O Activity and Simple Monitoring Screens

**Input**: Design documents from `specs/027-host-io-activity/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/collection.md](contracts/collection.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI; cada tarefa de teste MUST ser escrita e falhar antes da implementação correspondente. Complexidade cognitiva `<= 15` por função.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`)

---

## Phase 1: Foundational — Platform Collection (`internal/platform`)

- [X] T001 [P] Escrever testes em `internal/platform/host_io_test.go` (parsers de `/proc/diskstats` e `/proc/net/dev`, filtros de nome, linhas inválidas) e `internal/platform/host_io_linux_test.go` (`/sys` temporário com e sem `device`, leitura real) (FR-002, FR-003, NFR-003)
- [X] T002 Implementar `internal/platform/host_io.go` e `internal/platform/host_io_linux.go`, estender `HostSample` e `ReadHostSample` em `internal/platform/host_metrics*.go` (depende de T001; FR-001, NFR-001, NFR-004)

## Phase 2: Foundational — Rates (`internal/inventory`)

- [X] T003 Escrever testes em `internal/inventory/monitoring_host_io_test.go`: 1ª coleta desconhecida, 2ª com taxas, troca de dispositivo, contador decrescente, reabilitação, contadores ilegíveis e erro de coleta (FR-004, FR-008)
- [X] T004 Estender `HostSample`, `HostSnapshot` e `MonitorState.RecordHost` em `internal/inventory/monitoring.go` (depende de T003)
- [X] T005 Converter os novos campos em `cmd/lima-desktop/main.go` (depende de T002, T004)

## Phase 3: User Story 1 - View Host Disk and Network Rates (Priority: P1) 🎯 MVP

- [X] T006 [US1] Escrever teste em `internal/ui/monitoring_host_io_ui_test.go`: grade oculta sem suporte; `Not available` na 1ª coleta; taxas na 2ª; encaixe em `800 × 600` e `1024 × 768` claro/escuro (FR-005, FR-007)
- [X] T007 [US1] Adicionar a grade 2×2 ao cartão **Host overview** em `internal/ui/resources_dialog.go` (depende de T006)

## Phase 4: User Story 2 - Simple Cards Without Charts (Priority: P1)

- [X] T008 [US2] Remover os testes de gráficos e de **History retention** e ajustar os testes de sobreposição e de Settings em `internal/ui/monitoring_activity_ui_test.go`, `internal/ui/monitoring_ui_test.go` e `internal/ui/monitoring_race_test.go` (FR-006)
- [X] T009 [US2] Remover `internal/ui/chart_dialog.go`, `internal/ui/chart_widget.go` e `internal/ui/chart_trigger.go`, os títulos clicáveis em `internal/ui/details_monitoring.go` e `internal/ui/resources_dialog.go` e **History retention** em `internal/ui/settings_dialog.go` (FR-006)

## Phase 5: User Story 3 - Open the Instance Monitoring Screen from an Icon (Priority: P1)

- [X] T012 [US3] Ajustar os testes em `internal/ui/monitoring_ui_test.go`, `internal/ui/monitoring_activity_ui_test.go` e `internal/ui/monitoring_host_ui_test.go` para abrir a tela pelo ícone, conferir cabeçalho, estado e notas, e remover os testes de **Instances summary** (FR-009–FR-012)
- [X] T013 [US3] Criar `internal/ui/instance_monitoring_dialog.go`, o ícone em `internal/ui/actions.go`, o cabeçalho em `internal/ui/details_monitoring.go`, remover a aba em `internal/ui/details_tabs.go` e `internal/ui/details_view.go`, simplificar `internal/ui/resources_dialog.go` e atualizar `internal/ui/help_dialog.go` (FR-009–FR-012)

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T010 [P] Atualizar `README.md`, `CHANGELOG.md` e criar `docs/learning/027-host-io-activity.md`
- [X] T011 Executar `make verify` (SonarQube `PASSED`), validar o quickstart e registrar em `specs/027-host-io-activity/validation.md` (SC-001–SC-004)

## Dependencies & Execution Order

- Phase 1 e Phase 2 podem começar em paralelo; T005 depende das duas.
- Phase 3 depende de Phase 2; Phase 4 é independente da Phase 3.
