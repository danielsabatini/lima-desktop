# Implementation Plan: Settings Dialog

**Branch**: `016-settings-window` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

## Summary

Trocar o botão **Troubleshoot** (chave inglesa) da barra superior pelo botão **Settings** (ícone de
engrenagem do Fyne), que abre um diálogo modal com lista de seções à esquerda e o conteúdo da seção
selecionada à direita. A única seção é **Troubleshoot**, com o mesmo conteúdo de hoje. A legenda do
**Help**, o `README.md` e o `CHANGELOG.md` passam a citar **Settings**.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum; nenhuma preferência nova
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768 nos temas claro e escuro,
  `make verify`
- **Target Platform**: Linux AMD64
- **Project Type**: Aplicação desktop

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem entradas, processos ou dados novos | Conforme | Conforme | Conteúdo do **Troubleshoot** reaproveitado (R4) |
| II — Simplicity | Sem flexibilidade para requisito hipotético | Não conforme | Não conforme | Lista de seções com um item (R7); exceção aprovada pelo responsável em 2026-12-01 (spec, Clarifications) e registrada no Complexity Tracking. A lista recebeu a seção **Monitoring** na [022](../022-resource-monitoring/spec.md) (FR-012). O rótulo original, fora das categorias da constituição, foi substituído sem mudar a decisão (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |
| III — Idiomatic Go | Funções pequenas, nomes em inglês | Conforme | Conforme | `settings_dialog.go` isolado |
| IV — Native Lima Integration | Sem mudança no contrato com o Lima | Conforme | Conforme | Somente UI |
| V — Robustness | Sem bloquear a UI; retrato no momento da abertura | Conforme | Conforme | R1 |
| VI — Quality | Testes antes do código, `-race`, `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Padrão único de diálogos; 800 × 600 e 1024 × 768; ícone do toolkit | Conforme | Conforme | Mockup aprovado (R1–R3, R5) |
| VIII — SDD | Spec aprovada → plano → tarefas; 010 não reescrita | Conforme | Conforme | R6 |
| IX — Docs | README, CHANGELOG, nota de aprendizado | Conforme | Conforme | tasks.md |

## Project Structure

```text
internal/ui/settings_dialog.go     # showSettings: lista de seções e conteúdo, diálogo modal 680 × 440
internal/ui/troubleshoot.go        # conteúdo da seção Troubleshoot, extraído de showTroubleshoot
internal/ui/environment_bar.go     # botão settings com theme.SettingsIcon(); remove troubleshootGlyph
internal/ui/window.go              # openSettings no lugar de openTroubleshoot
internal/ui/help_dialog.go         # legenda: Settings (gear), com Troubleshoot dentro
internal/ui/settings_test.go       # testes da área Settings
internal/ui/topbar_test.go         # ícone de engrenagem e ordem da barra
internal/ui/lifecycle_ui_test.go   # Troubleshoot acionado por Settings
internal/ui/readability_test.go    # encaixe e caminho do log acionados por Settings
README.md
CHANGELOG.md
docs/learning/016-settings-window.md
```

As dependências entre pacotes não mudam.

## Complexity Tracking

| Item | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| Lista de seções com uma única seção (Princípio II) | O responsável decidiu reunir as configurações nesse botão; a próxima seção prevista é o local das instâncias (`LIMA_HOME`). Aprovado em 2026-12-01 (spec, Clarifications) | Manter o diálogo **Troubleshoot** sem seções obrigaria a trocar a navegação quando a segunda seção chegar; o custo atual é uma lista com um item (R7) |
