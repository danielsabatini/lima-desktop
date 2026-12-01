# Implementation Plan: Instance Access Details

**Branch**: `009-instance-access` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Decodificar os campos oficiais de acesso de `limactl list --json` (`User`, `Hostname`,
`SSHAddress`, `SSHLocalPort`, `SSHConfigFile`, `LoadDotSSHPubKeys`), exibi-los em uma linha
compacta no quadro de detalhes (`Guest user` e `SSH access`), oferecer o comando `ssh -F` pronto
para copiar no diálogo **CLI** e acrescentar em **Instance information** a orientação factual
sobre login por senha no console serial.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (nenhuma dependência nova)
- **Storage**: nenhum
- **Testing**: `go test -race`, testes de contrato/unidade em `internal/lima`, testes de UI em
  800 × 600 e 1024 × 768, integração em Lima 2.0.0 e 2.3.0
- **Target Platform**: Linux AMD64 (código sem Fyne portátil para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Constraints**: não decodificar `IdentityFile` nem dados sensíveis; quadro de detalhes cabe
  sem rolagem em 800 × 600

## Constitution Check

*Avaliado antes da Phase 0 e reavaliado após a Phase 1.*

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Não expor chaves privadas; validar e proteger comando copiável | Conforme | Conforme | R1: `IdentityFile` fora do `listEntry`; `shellQuote` e validação de `Hostname`/`SSHConfigFile` |
| II — Simplicity & Additive Evolution | Sem dependências novas; evolução aditiva sobre o padrão atual | Conforme | Conforme | Apenas leitura da listagem existente e formatação pura |
| III — Idiomatic Go | Go idiomático, inglês no código, sem estado global | Conforme | Conforme | Funções puras em `internal/lima` e `internal/ui` |
| IV — Native Lima Integration (NON-NEGOTIABLE) | Apenas campos oficiais de `limactl list --json` | Conforme | Conforme | R1/R2: confirmado em Lima 2.0.0 e 2.3.0 |
| V — Operational Robustness & Resilience | Distinguir ausente de conhecido; decisões puras | Conforme | Conforme | Campos vazios mostram `"Not available"`; porta só quando `Running` e `> 0` |
| VI — Quality & Testability | Testes antes do código, `-race`, Lima 2.0.0 e 2.3.0, `make verify` | Conforme | Conforme | Testes unitários, contrato, UI e integração planejados |
| VII — UX & Portability | Clareza, protótipo aprovado, 800 × 600 e 1024 × 768 | Conforme | Conforme | R3: protótipo e `TestDetailsFitTheSmallestWindow` |
| VIII — Spec-Driven Development | Spec aprovada → plano → tarefas → análise → implementação | Conforme | Conforme | Fluxo completo seguido |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR, atualizar docs e nota de aprendizado | Conforme | Conforme | `README.md`, `CHANGELOG.md`, `docs/learning/009-instance-access.md` |

## Project Structure

### Documentation (this feature)

```text
specs/009-instance-access/
├── spec.md
├── checklists/requirements.md
├── plan.md
├── research.md
├── data-model.md
├── contracts/ui.md
├── quickstart.md
├── tasks.md
└── validation.md
```

### Source Code (repository root)

```text
internal/lima/list.go                 # Access em Instance; decodifica campos de acesso de list --json
internal/lima/access.go               # SSHCommand (ssh -F <ssh.config> <hostname>) com validação e quoting
internal/lima/access_test.go          # Testes unitários de decodificação de Access e SSHCommand
internal/lima/access_integration_test.go # Integração dos campos de acesso no Lima 2.0.0 e 2.3.0
internal/ui/details_view.go           # Campos Guest user e SSH access + formatação
internal/ui/actions.go                # Seção SSH no diálogo CLI commands
internal/ui/instance_notes.go         # Nota factual sobre chave SSH / senha no Console para QEMU
internal/ui/access_test.go            # Testes de UI: detalhes Stopped/Running, CLI SSH, nota e encaixe 800×600
internal/ui/instance_notes_test.go    # Atualiza expectativas de notas para QEMU
internal/ui/inventory_ui_test.go      # Preenche Access padrão em sampleInstance
```

As dependências entre pacotes não mudam.

## Complexity Tracking

Nenhuma violação.
