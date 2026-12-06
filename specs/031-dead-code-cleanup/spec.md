# Feature Specification: Dead Code Cleanup

**Feature Branch**: `031-dead-code-cleanup`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Input**: Depois da [030-monitoring-cleanup](../030-monitoring-cleanup/spec.md), o responsável pediu: "faça a limpeza completa, deixar apenas o utilizado". O `deadcode` ainda apontava funções sem uso a partir de `cmd/lima-desktop` fora do monitoramento.

## Clarifications

### Session 2026-12-04

- Q: O que fazer com código usado somente pelos testes? → A: Sai do código de produção; os testes passam a usar o caminho que a produção usa, ou o auxiliar vai para um arquivo `_test.go`.
- Q: O que fazer com `DisplaySession.String`, sem chamadas mas que impede que a senha do VNC apareça se a sessão for registrada? → A: Mantido por ser controle de segurança (`AGENTS.md` 3.3, Princípio I); a remoção depende de confirmação explícita do responsável.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Only Used Code in the Product (Priority: P1)

Quem mantém o projeto encontra no código de produção somente o que o aplicativo usa.

**Independent Test**: `deadcode ./cmd/lima-desktop` aponta somente `DisplaySession.String`; a varredura de tipos, constantes e variáveis sem referência não aponta nada; a interface não muda.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O código de produção MUST NOT conter funções, tipos, constantes ou variáveis sem uso, exceto controles de segurança mantidos por decisão explícita.
- **FR-002**: Regras testadas MUST ser exercitadas pelas mesmas funções que a produção usa (`CheckAction`, busca da última operação do `Tracker`, `ExposedBeyondLoopback`).
- **FR-003**: Auxiliares usados somente pelos testes MUST ficar em arquivos `_test.go`.
- **FR-004**: O comportamento visível MUST permanecer igual.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: `deadcode` aponta somente `DisplaySession.String`.
- **SC-002**: `make verify` aprovado, com SonarQube `PASSED`.

## Removed

- `inventory.Check` (a produção usa `CheckAction`).
- `Tracker.DiskOperation`, `Store.Presence` com o tipo `Presence` e suas constantes, `ForwardedPort.Loopback` e a constante `editLabel`.
- Movidos para `internal/ui/test_accessors_test.go`: `activityPanel.row`, `activityPanel.operationLines`, `detailTabs.button`, `detailsView.value`, `instanceRow.focusMarked` e `themeSwitcher.button`.
