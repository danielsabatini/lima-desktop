# Tasks: Instance Access Details

**Input**: Design documents from `specs/009-instance-access/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/ui.md](contracts/ui.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo visual do quadro de detalhes com `Guest user` e `SSH access` em 800 × 600 e 1024 × 768 (validando que cabe sem rolagem) e registrar a aprovação em `specs/009-instance-access/checklists/requirements.md` (spec FR-002, SC-003)

## Phase 2: Foundational (Lima Access Model)

- [X] T002 [P] Escrever testes de decodificação de `Access` (campos presentes/ausentes, sem `IdentityFile`) e `SSHCommand` (quoting seguro, rejeição de caminhos/hostnames inválidos) em `internal/lima/access_test.go` (data-model.md: `Access.User`, `Access.Hostname`, `Access.SSHAddress`, `Access.SSHLocalPort`, `Access.SSHConfigFile`, `Access.LoadDotSSHPubKeys`, `Access.Known`; spec FR-001, FR-004, FR-006, SC-002)
- [X] T003 Implementar `Access` em `internal/lima/list.go` e `SSHCommand` em `internal/lima/access.go` (data-model.md: `Access.User`, `Access.Hostname`, `Access.SSHAddress`, `Access.SSHLocalPort`, `Access.SSHConfigFile`, `Access.LoadDotSSHPubKeys`, `Access.Known`; spec FR-001, FR-004, FR-006)
- [X] T004 Escrever teste de integração verificando os campos de acesso em `limactl list --json` no Lima 2.0.0 e 2.3.0 em `internal/lima/access_integration_test.go` (spec SC-001)

## Phase 3: User Story 1, 2 & 3 - UI Details, CLI SSH Command and Guidance (Priority: P1–P3)

**Independent Test**: Conferir `Guest user` e `SSH access` em `Stopped` e `Running`, copiar `ssh -F`
em **CLI**, conferir a nota em **Instance information** e verificar encaixe sem rolagem em 800 × 600.

- [X] T005 [US1] [US2] [US3] Escrever testes de UI em `internal/ui/access_test.go` (campos em `Stopped`/`Running`/desconhecido, comando `SSH` em **CLI** sem executar, nota de senha/console para QEMU e encaixe em 800 × 600 e 1024 × 768) (contracts/ui.md; spec FR-002–FR-005, SC-002, SC-003)
- [X] T006 [US1] [US2] [US3] Implementar `Guest user` e `SSH access` em `internal/ui/details_view.go`, comando `SSH` em `internal/ui/actions.go`, nota em `internal/ui/instance_notes.go` e atualizar `internal/ui/instance_notes_test.go` e `internal/ui/inventory_ui_test.go` (contracts/ui.md; spec FR-002–FR-005)

## Phase 4: Polish & Verification

- [X] T007 Atualizar `README.md`, `CHANGELOG.md` e criar `docs/learning/009-instance-access.md`
- [X] T008 Executar `make verify` (incluindo integração no Lima 2.0.0 e 2.3.0 e SonarQube) e registrar em `specs/009-instance-access/validation.md` (spec SC-001, SC-003)
- [X] T009 Capturar imagens da implementação em 800 × 600 e 1024 × 768 e validar `quickstart.md` na janela real com o responsável, registrando em `specs/009-instance-access/validation.md`

## Dependencies & Execution Order

- T001 (protótipo aprovado) precede T005/T006.
- Phase 2 (T002 → T003 → T004) precede Phase 3 (T005 → T006).
- Commits, merge na `dev` e push somente após `make verify` aprovado e confirmação do responsável.
