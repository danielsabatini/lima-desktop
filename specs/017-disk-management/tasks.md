# Tasks: Disk Management

**Input**: Design documents from `specs/017-disk-management/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente (Princípio VI).

## Phase 1: Foundational — `internal/lima` (Contracts & CLI)

- [X] T001 [P] Capturar/anonimizar fixtures reais de `limactl disk list --json` (Lima 2.0.0 e 2.3.0) em `internal/lima/testdata/` e escrever testes de contrato, validação, redação e comandos copiáveis em `internal/lima/disk_test.go` (contracts/limactl.md; spec FR-003, FR-006, FR-013, FR-021)
- [X] T002 Implementar `ActionDiskResize`/`ActionDiskUnlock` em `internal/lima/actions.go` e `Disk`, `DiskRequest`, `DiskCommand`, `ListDisks` e `DoDisk` em `internal/lima/disk.go` (data-model.md; research.md R1–R6)
- [X] T003 [P] Escrever testes de decodificação de `additionalDisks` em `internal/lima/list_test.go` e de `AttachDisks`/`DetachDisks` (`--set` e comando copiável) em `internal/lima/edit_test.go` (contracts/limactl.md; spec FR-014, FR-016)
- [X] T004 Implementar decodificação de `AdditionalDisk` em `internal/lima/list.go` e suporte a `AttachDisks`/`DetachDisks` em `internal/lima/edit.go` (data-model.md; research.md R7)

## Phase 2: Foundational — `internal/inventory` (Pure Rules & Tracker)

- [X] T005 [P] Escrever testes unitários das regras puras de disco (`ReferencingInstances`, `MinimumDiskResizeGiB`, `CheckDiskName`, `ParseDiskSize`, `CheckDiskAction` cobrindo trava ativa, trava órfã, referência por VM desligada, nome inválido e falha de observação) em `internal/inventory/disks_test.go` (data-model.md; spec FR-006–FR-011, SC-002)
- [X] T006 Implementar regras puras de disco em `internal/inventory/disks.go` (data-model.md; research.md R3–R6)
- [X] T007 [P] Escrever testes de `RecheckEdit` e `ConfirmEdit` com `AttachDisks`/`DetachDisks` em `internal/inventory/editing_test.go` (spec FR-015, FR-016)
- [X] T008 Atualizar `internal/inventory/editing.go` com revalidação e confirmação de `AdditionalDisks` (research.md R7)
- [X] T009 Escrever testes do `Tracker` para `TargetType` (`Instance` vs `Disk`), isolamento de concorrência com nomes iguais, revalidação e confirmação de `Create`, `Resize`, `Delete` e `Unlock` (incluindo `StateDiscarded` em falha de observação e `StateUnconfirmed`) em `internal/inventory/operations_test.go` (data-model.md; spec FR-012, FR-013, FR-019, SC-002, SC-003, SC-005)
- [X] T010 Estender `internal/inventory/operations.go` com `TargetType`, `DiskListFunc`, isolamento `(TargetType, Name)` e ciclo de vida de operações de disco (research.md R9)

## Phase 3: User Story 6 — Unified Activity Columns & Top Bar Entry (Priority: P2, Foundation for UI)

**Independent Test**: Executar operações de instância e disco com o mesmo nome e conferir as 6 colunas da **Activity** (`Time | Type | Name | Action | Status | Duration`) em `800 × 600` e `1024 × 768`.

- [X] T011 [US6] Escrever testes de UI para as colunas `Time | Type | Name | Action | Status | Duration`, verbos `Resizing…`/`Resized`/`Unlocking…`/`Unlocked`, resumo recolhido de disco e encaixe em `800 × 600` e `1024 × 768` em `internal/ui/activity_test.go` e atualizar `internal/ui/topbar_test.go` para o botão **Disks** (contracts/ui.md; spec FR-001, FR-018, FR-020, SC-005, SC-006)
- [X] T012 [US6] Implementar a coluna `Type` e o resumo em `internal/ui/activity_panel.go`, novos rótulos em `internal/ui/operation_feedback.go`, formatação de tamanho de disco em `internal/ui/format.go`, `Services.NewDisks` em `internal/ui/app.go`, botão **Disks** em `internal/ui/environment_bar.go`, legenda em `internal/ui/help_dialog.go` e ligação em `cmd/lima-desktop/main.go` (contracts/ui.md)

## Phase 4: User Stories 1, 3, 4 & 5 — Disk Manager Modal (`list`, `create`, `resize`, `delete`, `unlock`)

**Independent Test**: Abrir **Disks**, listar/atualizar, criar disco inline, redimensionar inline, bloquear `Delete`/`Unlock` quando inseguros, destravar trava órfã e excluir disco digitando o nome, acompanhando tudo na **Activity**.

- [X] T013 [US1] [US3] [US4] [US5] Escrever testes de UI em `internal/ui/disk_test.go`: abertura única e fechamento com retorno de foco (`Esc`/`Close`), fechamento em mudança de ambiente, carregamento/vazio/erro com `Try again`, **Refresh**, detalhes (tamanho, formato, mount point, `Locked by`, `Configured on`, diretório redigido, `CLI`), criação inline (`New disk`, validação, espaço livre, Enter não envia, fechamento e confirmação na **Activity**), redimensionamento inline (`Resize`, bloqueio quando travado, mínimo crescente), exclusão (`Delete` bloqueado quando travado ou referenciado por VM desligada, confirmação digitando nome, sem `--force`), destravamento (`Unlock` bloqueado em VM `Running`, liberado em trava órfã com confirmação) e encaixe em `800 × 600` e `1024 × 768` claro/escuro (contracts/ui.md; spec FR-001–FR-013, FR-020, SC-002–SC-006)
- [X] T014 [US1] [US3] [US4] [US5] Implementar o diálogo modal **Disks**, formulários inline e confirmações em `internal/ui/disk_dialog.go` e integrar em `internal/ui/window.go` (incluindo log estruturado com `type`, `name` e `action`) (contracts/ui.md; spec FR-019)

## Phase 5: User Story 2 — Attach and Detach Disks in Instance Edit & Notes (Priority: P1)

**Independent Test**: Abrir **Edit** em instância `Stopped`, anexar disco existente, desanexar disco ausente (`Missing`), verificar preservação de opções avançadas, comando copiável e exibição nos detalhes da VM.

- [X] T015 [P] [US2] Escrever testes de UI da seção **Additional disks** em `internal/ui/edit_test.go` (carregamento, falha preservando discos atuais, lista vazia, anexar/desanexar, disco `Missing`, comando `--set` copiável, combinação com rename/outros campos, encaixe `800 × 600` / `1024 × 768`) e das notas em `internal/ui/instance_notes_test.go` (contracts/ui.md; spec FR-014–FR-017, FR-020)
- [X] T016 [US2] Implementar a seção **Additional disks** em `internal/ui/edit_dialog.go` (com revalidação via `ListDisks` em `window.go`) e a exibição dos discos adicionais em `internal/ui/instance_notes.go` (contracts/ui.md)

## Phase 6: Integration, Documentation & Quality Gates

- [X] T017 Escrever testes de integração em `internal/lima/disk_integration_test.go` cobrindo `ListDisks`, `Create`, `Resize`, `Unlock`, `Delete` (incluindo trava e recusa sem `--force`) e `Edit`/`Rename` com `AttachDisks`/`DetachDisks` preservando opções avançadas no Lima **2.0.0** e **2.3.0** (spec FR-021, SC-001)
- [X] T018 Atualizar `internal/ui/readability_test.go` cobrindo o modal **Disks**, **Edit** com **Additional disks** e **Activity** em `800 × 600` e `1024 × 768` claro/escuro (spec FR-020, SC-006)
- [X] T019 [P] Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/017-disk-management.md` (Princípio IX)
- [X] T020 Executar `make verify` (incluindo `gofmt`, `go vet` multiplataforma, `golangci-lint`, `go test -race`, integração 2.0.0 e 2.3.0, `govulncheck` e SonarQube com cobertura >= 80% no código novo) e registrar o resultado em `specs/017-disk-management/validation.md` (spec SC-007)

## Dependencies & Execution Order

- **Phase 1 (`internal/lima`)**: T001 → T002; T003 → T004 (os dois pares podem rodar em paralelo).
- **Phase 2 (`internal/inventory`)**: depende da Phase 1. T005 → T006 e T007 → T008 em paralelo; depois T009 → T010.
- **Phase 3 (Activity & Top bar)**: depende da Phase 2. T011 → T012.
- **Phase 4 (Disk Manager Modal)** e **Phase 5 (Instance Edit & Notes)**: dependem da Phase 3 (T013 → T014; T015 → T016).
- **Phase 6 (Integration, Docs & Verification)**: depende das fases anteriores (T017–T020).

Commits e integração na `dev` somente após `make verify` aprovado e confirmação do responsável.
