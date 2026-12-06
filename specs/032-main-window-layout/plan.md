# Implementation Plan: Main Window Layout

**Branch**: `032-main-window-layout` | **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

## Summary

Reorganizar a janela principal sem novas leituras do Lima: remover a mensagem repetida da
**Activity** vazia, usar ` | ` na contagem da lista, acrescentar o cartão **Connected network**
(calculado com o que a aba **Network** já usa), mover **Shell**, **Console**, **Display** e
**CLI** para fora do quadro das abas e padronizar a aba **Storage** em `<disk name> | <mount
point>`, com **Shared folders** na 1ª linha.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 — sem dependências novas
- **Storage**: nenhum
- **Testing**: testes de UI em `internal/ui` (texto, ordem, visibilidade e encaixe em `800 × 600` e
  `1024 × 768`); função pura para o texto do cartão; `make verify`
- **Target Platform**: Linux AMD64 validado; `darwin` e `windows` continuam compilando
- **Project Type**: Aplicação desktop
- **Constraints**: nenhuma consulta nova ao Lima; mesma ordem, disponibilidade, motivos e foco dos
  botões movidos

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Nenhuma entrada, comando ou leitura nova | Conforme | Conforme | [research.md](research.md) (R2) |
| II — Simplicity & Additive Evolution | Reusa `networkCount`, `PrimaryNetwork`, `fieldSeparator`, `columns` e `tile`; zero dependências | Conforme | Conforme | [research.md](research.md) |
| III — Idiomatic Go | Função pura `connectedNetworkText`; sem novos tipos de layout | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| IV — Native Lima Integration | Rede da conexão do Lima pela regra já validada (`PrimaryNetwork`) | Conforme | Conforme | [research.md](research.md) (R2) |
| V — Operational Robustness & Resilience | Rede desconhecida ou em leitura mostra `Not available` | Conforme | Conforme | [spec.md](spec.md) (Edge Cases) |
| VI — Quality & Testability | Testes antes do código; testes afetados atualizados pela mudança, sem afrouxar; SonarQube `PASSED` | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | Separador único; `800 × 600` e `1024 × 768` claro/escuro; foco e teclado preservados | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `032` aprovada em 2026-12-05 | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos em pt-BR; `README.md`, `CHANGELOG.md` e `docs/learning/032-main-window-layout.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/ui/
├── activity_panel.go        # sem a mensagem vazia na lista (FR-001)
├── instance_list.go         # contagem com fieldSeparator (FR-002)
├── details_view.go          # cartão Connected network; botões entre cartões e abas; tilesFit (FR-003–FR-006, FR-010)
├── frame.go                 # wrappingColumns (FR-010)
├── details_network.go       # connectedNetworkText (FR-004, FR-005)
├── details_storage.go       # Boot | /; Shared folders na 1ª linha (FR-007–FR-009)
└── *_test.go                # testes novos e atualizados
README.md                    # contagem, cartões, botões e aba Storage
CHANGELOG.md                 # Changed
docs/learning/032-main-window-layout.md
```

## Complexity Tracking

Nenhuma violação da constituição.
