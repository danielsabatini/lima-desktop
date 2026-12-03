# Tasks: Disk Attachment Safety

**Input**: Design documents from `specs/020-disk-attachment-safety/`

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

- [X] T001 [US1] Testar e implementar o limite de nome por versão do Lima em `internal/inventory/disks.go` (spec FR-001–FR-003)
- [X] T002 [US2] Testar e implementar a regra de anexo e a revalidação em `internal/inventory` (spec FR-004, FR-006)
- [X] T003 [US3] Testar e implementar a indisponibilidade do **Clone** em `internal/inventory/availability.go` (spec FR-007)
- [X] T004 [US1] [US2] Testar e implementar **Edit**, **New disk** e **Instance information** em `internal/ui` (spec FR-001–FR-006, FR-008)
- [X] T005 Atualizar `README.md`, `CHANGELOG.md` e criar `docs/learning/020-disk-attachment-safety.md`
- [X] T006 Executar `make verify` e registrar em `specs/020-disk-attachment-safety/validation.md` (spec SC-003)
- [X] T007 Validar com o responsável na janela real
