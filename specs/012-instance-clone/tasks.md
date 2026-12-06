# Tasks: Instance Clone

**Input**: Design documents from `specs/012-instance-clone/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo do botão **Clone** na barra de detalhes e do diálogo **Clone instance** (origem desprotegida, origem protegida com aviso de espaço, em 1024 × 768 e 800 × 600, temas claro e escuro) e registrar a aprovação em `specs/012-instance-clone/checklists/requirements.md` (contracts/ui.md; spec FR-001–FR-004, SC-004)

## Phase 2: Foundational (Lima, Platform & Inventory)

- [X] T002 [P] Escrever testes de `CloneRequest` (argumentos `clone -- <old> <new>`, sem `--start`, nomes inválidos ou iguais recusados sem executar, comando copiável `limactl clone <old> <new>`) em `internal/lima/clone_test.go` (data-model.md: `CloneRequest.Name`, `CloneRequest.NewName`; contracts/limactl.md; spec FR-003, FR-006)
- [X] T003 [P] Implementar `ActionClone` em `internal/lima/actions.go` e `CloneRequest`, `CloneCommand` e `Client.Clone` em `internal/lima/clone.go` (data-model.md: `CloneRequest.Name`, `CloneRequest.NewName`; research.md R1; spec FR-003, FR-006)
- [X] T004 [P] Escrever testes de `DirSize` (soma de arquivos, link simbólico não seguido, diretório ausente desconhecido) em `internal/platform/size_test.go` e implementar em `internal/platform/size.go` (research.md R4; spec FR-004)
- [X] T005 Escrever testes em `internal/inventory/cloning_test.go`: disponibilidade de `ActionClone` (só `Stopped`, protegida permitida, operação ativa bloqueia), `SuggestCloneName`, `CloneSpaceWarning`, revalidação do destino, confirmação (origem e cópia presentes com recursos iguais), `settle` dos dois nomes, demora usual de 3 min e sugestão de excluir a cópia incompleta após falha (data-model.md: `Request.TargetName`, `Operation.TargetName`; research.md R2, R3, R6; spec FR-001, FR-002, FR-004, FR-005, FR-006, FR-008, FR-011, FR-012, SC-002)
- [X] T006 Implementar as regras em `internal/inventory/availability.go`, `internal/inventory/cloning.go` e `internal/inventory/operations.go` (destino generalizado para `Rename` e `Clone`, confirmação, `settle`, `SlowThreshold`, sugestão de limpeza da cópia incompleta) (data-model.md: `Request.TargetName`, `Operation.TargetName`; research.md R2, R3, R6; spec FR-012)

## Phase 3: User Story 1 - Clone a Stopped Instance (Priority: P1) 🎯 MVP

**Independent Test**: Clonar uma instância desligada pelo diálogo e conferir **Activity**, seleção da
cópia, recursos iguais e origem intacta.

- [X] T007 [US1] Escrever testes de UI em `internal/ui/clone_test.go`: botão **Clone**, diálogo com nome sugerido, notas, comando, Enter não confirma, Esc cancela, `Clone / Cloning… / Cloned`, seleção da cópia, reinício do `watch`, log com `target`, encaixe em 800 × 600 e 1024 × 768 (contracts/ui.md; spec FR-002, FR-003, FR-006, FR-007, FR-008, FR-009, SC-003, SC-004)
- [X] T008 [US1] Implementar `Services.NewCloner` e `Services.DirSize` em `internal/ui/app.go`, o botão em `internal/ui/actions.go`, o diálogo em `internal/ui/clone_dialog.go`, os textos em `internal/ui/operation_feedback.go`, a seleção e o reinício do `watch` em `internal/ui/window.go`, e a ligação real em `cmd/lima-desktop/main.go` (contracts/ui.md; research.md R3, R4)

## Phase 4: User Story 2 - Prevent Unsafe or Conflicting Clones (Priority: P2)

**Independent Test**: Origem ligada ou ocupada desabilita **Clone** com motivo; nome inválido, igual
ou duplicado desabilita a confirmação; origem protegida mostra o aviso; conflito surgido antes da
execução descarta a operação.

- [X] T009 [US2] Escrever testes de UI em `internal/ui/clone_test.go` para origem `Running` e ocupada, nomes inválidos/iguais/duplicados/reservados, aviso de origem protegida, aviso de espaço e descarte por conflito na revalidação (contracts/ui.md; spec FR-001, FR-002, FR-004, FR-005, FR-011, SC-002)
- [X] T010 [US2] Completar `internal/ui/clone_dialog.go` com o destaque de proteção e a medição do tamanho fora da goroutine da interface (research.md R4; spec FR-004, FR-011)

## Phase 5: User Story 3 - Start the Copy After Cloning (Priority: P3)

**Independent Test**: Com **Start after cloning** marcado, `Cloned` é seguido de `Start` da cópia;
com falha no `Clone` ou caixa desmarcada, nenhum `Start`.

- [X] T011 [US3] Escrever testes em `internal/ui/clone_test.go` para a caixa marcada (sucesso → `Start` da cópia), falha do `Clone` (sem `Start`) e caixa desmarcada (data-model.md: `followUps[TargetName].start`; spec FR-010)
- [X] T012 [US3] Implementar a caixa em `internal/ui/clone_dialog.go` e o encadeamento em `continueCreation` de `internal/ui/create_dialog.go` (data-model.md: `followUps[TargetName].start`; research.md R5; spec FR-010)

## Phase 6: Integration, Docs & Verification

- [X] T013 Adicionar teste de integração de `clone` (origem protegida intacta, cópia desprotegida com os mesmos recursos, destino existente recusado) no Lima 2.0.0 e 2.3.0 em `internal/lima/clone_integration_test.go` (spec SC-001)
- [X] T014 Atualizar `internal/ui/help_dialog.go`, `README.md`, `CHANGELOG.md`, `docs/architecture.md` (responsabilidades de `inventory` e `platform`) e criar `docs/learning/012-instance-clone.md`
- [X] T015 Executar `make verify` (integração no Lima 2.0.0 e 2.3.0 e SonarQube) e registrar em `specs/012-instance-clone/validation.md` (spec SC-001, SC-004)
- [X] T016 Capturar imagens da implementação em 800 × 600 e 1024 × 768 e validar `quickstart.md` na janela real com o responsável, registrando em `specs/012-instance-clone/validation.md` (spec SC-003)

## Dependencies & Execution Order

- T001 (protótipo aprovado) antes de qualquer implementação de UI.
- T002/T003 e T004 em paralelo; T005 → T006 dependem de T003.
- US1 (T007/T008) depende da Phase 2; US2 (T009/T010) e US3 (T011/T012) dependem de US1.
- T013–T016 ao final. Commits e merge na `dev` somente após `make verify` aprovado e confirmação do
  responsável.

## Parallel Example

```text
T002 + T004   (pacotes lima e platform, arquivos diferentes)
T003 + T004
```

## Implementation Strategy

MVP = Phases 1–3 (clonar uma instância desligada). Depois US2 (bloqueios e avisos) e US3 (iniciar a
cópia), cada uma testável de forma independente.

## Phase 7: Revision - User Story 4 (Identity Reset)

**Independent Test**: Clonar com a caixa marcada e confirmar identidade própria e estável na cópia,
com a origem inalterada.

- [X] T017 Apresentar o protótipo do diálogo com a caixa **Reset guest identity on first start** (marcada, com o comando completo, e desabilitada para convidado não Linux; 1024 × 768 e 800 × 600) e registrar a aprovação em `specs/012-instance-clone/checklists/requirements.md` (spec FR-013, FR-016, SC-004)
- [X] T018 [US4] Escrever testes em `internal/lima/clone_test.go`: argumentos com `--set`, comando equivalente, token e diretório inválidos sem execução, remoção só do `ssh.known_hosts` da cópia, nenhuma remoção em falha ou sem token, erro quando a remoção falha (data-model.md: `CloneRequest.ResetToken`, `CloneRequest.CopyDir`; spec FR-014–FR-017)
- [X] T019 [US4] Implementar em `internal/lima/clone.go` e `internal/lima/reset-identity.sh` (data-model.md: `CloneRequest.ResetToken`, `CloneRequest.CopyDir`; research.md R8, R9; spec FR-014–FR-017)
- [X] T020 [US4] Escrever testes de UI em `internal/ui/clone_test.go`: caixa desmarcada, comando, token novo por diálogo, convidado não Linux, pedido enviado e encaixe nas janelas (contracts/ui.md; spec FR-013, FR-016)
- [X] T021 [US4] Implementar a caixa em `internal/ui/clone_dialog.go` (contracts/ui.md; spec FR-013)
- [X] T022 Integração em `internal/lima/clone_integration_test.go` no Lima 2.0.0 e 2.3.0: script gravado íntegro na cópia, origem sem alteração e `ssh.known_hosts` removido só da cópia (spec FR-014, FR-015)
- [X] T023 Validar com convidados reais Debian, Alpine e Fedora (2.3.0) e Debian (2.0.0), usando o script final em `LIMA_HOME` temporário, e registrar em `specs/012-instance-clone/validation.md` (spec SC-005)
- [X] T024 Atualizar `README.md`, `CHANGELOG.md` e `docs/learning/012-instance-clone.md`
- [X] T025 Executar `make verify` e registrar em `specs/012-instance-clone/validation.md`
- [X] T026 Capturar imagens e validar `quickstart.md` na janela real com o responsável

Ordem: T017 → T018/T019 → T020/T021 → T022–T026.
