# Tasks: Forwarded Ports

**Input**: Design documents from `specs/025-forwarded-ports/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente (Princípio VI).

## Phase 1: Foundational — `internal/lima` (Watch Event Contract)

- [X] T001 Capturar/anonimizar fixture real de eventos `portForward` de `limactl watch --json --history` (Lima 2.3.0) em `internal/lima/testdata/v2.3.0/watch-ports.jsonl` e escrever testes de contrato, sanitização (ANSI/controle), redação de caminhos e descarte de protocolos/tipos inválidos em `internal/lima/watch_test.go` (contracts/limactl.md; spec FR-001, FR-008, SC-002)
- [X] T002 Implementar `PortForwardType`, `PortForwardEvent`, `Event.PortForward` e `parsePortForward` em `internal/lima/watch.go` (data-model.md; research.md R1, R4)

## Phase 2: Foundational — `internal/inventory` (Concurrent Port State)

- [X] T003 Escrever testes unitários e concorrentes (`-race`) de `PortForwards` e `ForwardedPort` cobrindo `forwarding`, `stopping`, `failed`, `not-forwarding`, reemissão idempotente, deduplicação dual-stack (`0.0.0.0` + `[::]` só removida quando ambas param), limpeza em `exiting`/`Reset`, ordenação determinística e `Loopback`/`ExposedBeyondLoopback` em `internal/inventory/ports_test.go` (data-model.md; spec FR-003, SC-001)
- [X] T004 Implementar `ForwardedPort` e `PortForwards` em `internal/inventory/ports.go` (data-model.md; research.md R2, R3, R4)

## Phase 3: User Stories 1, 2 & 3 — Network Tab Display, Live Updates & Warnings

**Independent Test**: Emitir eventos `portForward` pelo fake watcher da UI e verificar atualização ao
vivo na aba **Network** (`forwarding`, `stopping`, `failed`, `not-forwarding`), nota de loopback,
aviso de exposição LAN em **Instance information**, fallback `Shown from Lima 2.1.0` no Lima 2.0.0,
`Not running` em instância desligada e encaixe em `800 × 600` e `1024 × 768` claro/escuro.

- [X] T005 [US1] [US2] [US3] Escrever testes de UI em `internal/ui/details_ports_test.go` cobrindo exibição de portas ativas, atualização ao vivo sem polling, remoção em `stopping` e `exiting`, falhas (`failed`), aviso em **Instance information** para `0.0.0.0`/`[::]`, `Not running`, `None`, fallback `Shown from Lima 2.1.0` no Lima 2.0.0, preservação da contagem `Network (N)` e encaixe com 30 portas em `800 × 600` e `1024 × 768` claro/escuro (contracts/ui.md; spec FR-004–FR-007, SC-001–SC-004)
- [X] T006 [US1] [US2] [US3] Integrar `PortForwards` em `internal/ui/window.go` (alimentado pelo `watch` existente, reset em `stopWatch`, atualização ao vivo da seleção via `onUI`), adicionar a seção **Forwarded ports** e nota de loopback em `internal/ui/details_network.go` / `internal/ui/details_view.go`, e adicionar o aviso de exposição LAN em `internal/ui/network_status.go` (contracts/ui.md; research.md R5)

## Phase 4: Documentation & Quality Gates

- [X] T007 [P] Atualizar `README.md`, `CHANGELOG.md`, `docs/architecture.md` e criar `docs/learning/025-forwarded-ports.md` (Princípio IX)
- [X] T008 Executar `make verify` (incluindo `gofmt`, `go vet` multiplataforma, `golangci-lint`, testes com `-race`, integração 2.0.0 e 2.3.0, `govulncheck` e SonarQube com cobertura >= 80% no código novo) e registrar o resultado em `specs/025-forwarded-ports/validation.md` (spec SC-005)
- [X] T009 Ajustar a aba **Network** para preencher os campos em sequência sem pular células, simplificar o formato de **Forwarded ports** para `host:guest(proto)` separado por vírgula e remover a nota de loopback (spec FR-004)
- [X] T010 Ajustar a tipografia das abas de detalhes (**Overview**, **Storage** e **Network**): títulos em `9 pt` (`sizeDetailCaption`), valores em `11 pt` (`sizeDetailText`) e menor espaçamento entre título e valor (`tightOverlap = 1.9`)

## Dependencies & Execution Order

- **Phase 1 (`internal/lima`)**: T001 → T002.
- **Phase 2 (`internal/inventory`)**: depende da Phase 1 (T003 → T004).
- **Phase 3 (`internal/ui`)**: depende da Phase 2 (T005 → T006).
- **Phase 4 (Docs & Verification)**: depende das fases anteriores (T007–T008).

Implementação somente após aprovação da especificação (`spec.md`). Commits e integração na `dev`
somente após `make verify` aprovado e confirmação do responsável.
