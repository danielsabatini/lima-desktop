# Tasks: Instance Details Tabs

**Input**: Design documents from `specs/019-instance-tabs/`

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Foundational

- [X] T001 Escrever teste de `mount: false` em `internal/lima/list_test.go` e implementar `AdditionalDisk.NotMounted` em `internal/lima/list.go` (data-model.md; research.md R3)

## Phase 2: User Story 2 - Keep the Overview Familiar (Priority: P1)

**Independent Test**: Os campos e botões anteriores continuam disponíveis e **Overview** abre por padrão.

- [X] T002 [US2] Escrever testes em `internal/ui/details_tabs_test.go`: aba inicial, campos de **Overview**, botões fora das abas, aba mantida ao trocar de instância, teclado, traço da aba atual, altura igual nas duas abas e encaixe em 800 × 600 e 1024 × 768 nos dois temas (spec FR-001, FR-002, FR-005, FR-006, FR-008, FR-010)
- [X] T003 [US2] Implementar `internal/ui/details_tabs.go` e ajustar `internal/ui/details_view.go` (research.md R1, R2)

## Phase 3: User Story 1 - See the Storage of an Instance (Priority: P1)

**Independent Test**: **Storage** mostra snapshots, discos e pastas de uma instância.

- [X] T004 [US1] Escrever testes em `internal/ui/details_tabs_test.go` e `internal/ui/instance_notes_test.go`: seções, `None`, `Not available`, `Not mounted`, título com quantidade, muitos discos com rolagem interna, destaque do botão **Snapshots** e remoção da frase de discos (spec FR-003, FR-004, FR-007, FR-009, FR-010)
- [X] T005 [US1] Implementar `internal/ui/details_storage.go` e ajustar `internal/ui/instance_notes.go` (contracts/ui.md)

## Phase 4: Documentation & Verification

- [X] T006 Atualizar `README.md`, `CHANGELOG.md`, criar `docs/learning/019-instance-tabs.md` e corrigir a limitação em `specs/017-disk-management/validation.md` (research.md R3)
- [X] T007 Executar `make verify` e registrar em `specs/019-instance-tabs/validation.md` (spec SC-004)
- [X] T008 Validar o `quickstart.md` na janela real com o responsável (spec SC-001, SC-002)

## Dependencies & Execution Order

T001 → T002/T003 → T004/T005 → T006–T008.
