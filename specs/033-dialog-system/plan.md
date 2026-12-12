# Implementation Plan: Dialog System (Flat Editorial)

**Branch**: `033-dialog-system` | **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

## Summary

Construir um componente modal reutilizável em `internal/ui` sobre `widget.NewModalPopUp` no padrão
**Flat Editorial (Proposta B)** — com suporte a painel único e a barra lateral *full-bleed* —,
adicionar cores semânticas de superfície e selos ao tema (com contraste WCAG AA verificado), criar
os blocos reutilizáveis (faixa de código com quebra de linha, linha de configuração, selo
semântico) e migrar todos os diálogos próprios do aplicativo (**Confirmações**, **Settings**,
**Help**, **CLI commands**, **Operation details**, **Edit**, **New instance**, **Clone**,
**Snapshots**, **Disks**, **Networks**, **Resources** e **Instance monitoring**), além de atualizar
os valores iniciais de **New instance** para 1 vCPU, 2 GiB e 10 GiB.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão — sem dependências novas
- **Storage**: nenhum
- **Testing**: testes unitários de contraste no tema (`theme_test.go`), testes do componente modal
  (estrutura, alinhamento à direita, botão `×`, `Esc`/`Enter`, retorno de foco, troca de tema),
  testes atualizados/novos de `Settings`, `Help`, `CLI commands`, `Operation details` e
  confirmações em `800 × 600` e `1024 × 768` claro/escuro
- **Target Platform**: Linux AMD64 validado; `darwin` e `windows` continuam compilando
- **Project Type**: Aplicação desktop
- **Constraints**: compatibilidade temporária com `showSizedDialog` para diálogos da `034`/`035`;
  `make verify` somente ao final de todas as mudanças, conforme pedido do responsável

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Nenhuma entrada externa, comando ou privilégio novo; confirmações destrutivas e redação de diagnósticos preservadas | Conforme | Conforme | [spec.md](spec.md) (FR-005, FR-007) |
| II — Simplicity & Additive Evolution | Um único componente modal sobre `widget.NewModalPopUp`; zero dependências; migração aditiva sem quebrar `034`/`035` | Conforme | Conforme | [research.md](research.md) (R1, R5) |
| III — Idiomatic Go | Tipos pequenos e explícitos (`modalDialog`, `modalConfig`, `sidebarSection`), nomes e comentários em inglês | Conforme | Conforme | [research.md](research.md) (R1–R4) |
| IV — Native Lima Integration | Nenhuma mudança na integração com o Lima | Conforme | Conforme | — |
| V — Operational Robustness & Resilience | Proteção contra empilhamento de overlays, foco e `Esc`/`Enter` preservados | Conforme | Conforme | [research.md](research.md) (R1) |
| VI — Quality & Testability | Testes antes do código; contraste WCAG AA testado; cobertura >= 80% no código novo; `make verify` no encerramento | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | Protótipo HTML interativo (v1.8.0), **Proposta B (Flat Editorial)**, aprovado nas Clarifications da [spec.md](spec.md) (fora do controle de versão; nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)); `800 × 600` e `1024 × 768` claro/escuro; contraste AA | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `033`, `plan.md`, `research.md`, `contracts/ui.md`, `quickstart.md` e `tasks.md` antes da implementação | Conforme | Conforme | `specs/033-dialog-system/` |
| IX — Language & Documentation | UI em inglês; artefatos em pt-BR; atualização de `CHANGELOG.md` e criação de `docs/learning/033-dialog-system.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/ui/
├── theme.go                 # novas cores de superfície tingida e selos (clear/dark)
├── theme_test.go            # verificação de contraste WCAG AA das novas cores
├── modal.go                 # componente modal Flat Editorial (painel único e barra lateral), codeBox, settingRow, semanticBadge
├── modal_test.go            # testes do componente modal (fechar por ×/Esc, rodapé à direita, sidebar, temas, encaixe)
├── dialogs.go               # confirmAction no novo modal; showSizedDialog compatível com modalDialog e dialog.Dialog
├── delete_dialog.go         # confirmDelete no novo modal com selo de perigo
├── quit.go                  # requestClose no novo modal com selo de alerta
├── settings_dialog.go       # Settings com barra lateral full-bleed e linhas limpas
├── troubleshoot.go          # Troubleshoot com codeBox sem HScroll e ações alinhadas à direita
├── help_dialog.go           # Help no novo modal
├── actions.go               # showCommands (CLI commands) no novo modal com codeBox
├── operation_details.go     # showOperationDetails no novo modal
└── *_test.go                # testes novos e atualizados
CHANGELOG.md
docs/learning/033-dialog-system.md
```

## Complexity Tracking

Nenhuma violação da constituição.
