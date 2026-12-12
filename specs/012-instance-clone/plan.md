# Implementation Plan: Instance Clone

**Branch**: `012-instance-clone` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary

Adicionar a ação **Clone** (ícone na barra de detalhes) que abre o diálogo **Clone instance** com o
nome da cópia (sugestão `<origem>-copy`), avisos sobre o que a cópia herda, aviso de espaço livre,
caixa **Start after cloning** e o comando equivalente. A confirmação executa `limactl clone -- <old>
<new>` como operação `Clone` (`Cloning…` / `Cloned`), revalidada antes de rodar, confirmada pela
presença da origem e da cópia com os mesmos recursos, seguida da seleção da cópia, do reinício do
`limactl watch` e, se pedido, de um `Start` separado da cópia.

**Revisão (identidade do convidado)**: caixa **Reset guest identity on first start** que acrescenta,
por `limactl clone --set`, um script de boot e remove o `ssh.known_hosts` herdado pela cópia
([research.md](research.md) R7–R9).

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768, integração no Lima 2.0.0
  e 2.3.0, `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne portáteis para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Performance Goals**: medir o tamanho da origem fora da goroutine da interface; nenhuma espera
  além da cópia feita pelo próprio Lima
- **Constraints**: nunca alterar a origem; nunca enviar `--start`; textos da interface em inglês

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Argumentos separados, `--` antes dos nomes, sem shell; medição somente leitura sem seguir links | Conforme | Conforme | R1, R4: `ValidateName` nos dois nomes; `Lstat` |
| II — Simplicity & Additive Evolution | Reaproveitar `TargetName`, `followUps`, `CheckName` e o padrão dos diálogos; sem dependências novas | Conforme | Conforme | R2, R5, R6 |
| III — Idiomatic Go | Go idiomático, inglês no código, baixa complexidade cognitiva | Conforme | Conforme | Funções pequenas em `lima`, `inventory`, `platform` e `ui` |
| IV — Native Lima Integration (NON-NEGOTIABLE) | CLI oficial `limactl clone`, confirmação pela listagem e eventos de `limactl watch` coerentes | Conforme | Conforme | R1, R2, R3; arquivo interno `ssh.known_hosts`: justificativa documentada em research.md R9 (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |
| V — Operational Robustness & Resilience | Revalidação antes de rodar, confirmação de origem + cópia, fases herdadas ignoradas | Conforme | Conforme | R2, R3 |
| VI — Quality & Testability | Testes antes da implementação, `-race`, integração 2.0.0/2.3.0, `make verify` | Conforme | Conforme | Tarefas de teste antes de cada implementação |
| VII — UX & Portability | Protótipo aprovado antes; cabe em 800 × 600 e 1024 × 768; medição portável | Conforme | Conforme | Protótipo (capturas da janela) aprovado pelo responsável em 2026-12-01 (fora do controle de versão; aprovação registrada em [checklists/requirements.md](checklists/requirements.md)) |
| VIII — Spec-Driven Development | Spec → clarify → plano → tarefas → análise → protótipo → implementação → validação | Conforme | Conforme | Fluxo completo |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR, docs e nota de aprendizado | Conforme | Conforme | `README.md`, `CHANGELOG.md`, `docs/learning/012-instance-clone.md` |

### Revision Check

| Principle | Result | Evidence |
|---|---|---|
| I — Security by Design | Conforme | Token validado (hexadecimal), expressão em um único argumento sem shell; chaves de host próprias por cópia |
| II — Simplicity & Additive Evolution | Conforme | Estende `CloneRequest`; caixa desmarcada preserva o comportamento; sem dependências |
| IV — Native Lima Integration | Conforme | CLI oficial para a configuração; justificativa documentada em research.md R9 |
| V — Robustness | Conforme | Script único por clonagem, isolado; falha na remoção é reportada |
| VI — Quality | Conforme | Testes antes, integração 2.0.0/2.3.0 e validação real em três distribuições |

> Nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md): o Princípio IV é
> NON-NEGOTIABLE e não admite exceção (Governance); a classificação original, que qualificava a
> conformidade, foi substituída por "Conforme", porque o próprio princípio admite o uso de arquivo
> interno com justificativa documentada, registrada em research.md R9.

Arquivos: `internal/lima/clone.go`, `internal/lima/reset-identity.sh`,
`internal/lima/clone_test.go`, `internal/lima/clone_integration_test.go`,
`internal/ui/clone_dialog.go`, `internal/ui/clone_test.go`.

## Project Structure

### Documentation (this feature)

```text
specs/012-instance-clone/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── limactl.md
│   └── ui.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
internal/lima/actions.go                 # ActionClone
internal/lima/clone.go                   # CloneRequest, CloneCommand, Client.Clone
internal/lima/clone_test.go              # Argumentos, comando copiável, validações
internal/lima/clone_integration_test.go  # Clonagem real no Lima 2.0.0 e 2.3.0
internal/platform/size.go                # DirSize (WalkDir + Lstat, portável)
internal/platform/size_test.go
internal/inventory/availability.go       # Regras de ActionClone (Stopped, protegida permitida)
internal/inventory/cloning.go            # SuggestCloneName, CloneSpaceWarning, ConfirmClone
internal/inventory/cloning_test.go
internal/inventory/operations.go         # Destino generalizado (Rename/Clone), confirmação, settle, demora
internal/inventory/editing_test.go       # Ajustes de regressão do destino do Rename, se necessário
internal/ui/app.go                       # Services.NewCloner e Services.DirSize
internal/ui/actions.go                   # Botão Clone na barra de detalhes
internal/ui/clone_dialog.go              # Diálogo Clone instance
internal/ui/clone_test.go                # Testes de UI do fluxo, bloqueios, aviso, start e tamanhos
internal/ui/create_dialog.go             # continueCreation encadeia Start após Clone
internal/ui/operation_feedback.go        # "Cloning…" / "Cloned"
internal/ui/window.go                    # Seleção da cópia e reinício do watch após Clone
internal/ui/help_dialog.go               # Clone na ajuda
cmd/lima-desktop/main.go                 # Liga Client.Clone e platform.DirSize
```

**Structure Decision**: Nenhum pacote novo; cada camada recebe um arquivo `clone`/`cloning` próprio,
como `edit`/`editing` na spec 006. Como `ui` não pode depender de `platform`
(`docs/architecture.md`), `platform.DirSize` chega à interface por `Services.DirSize`, ligado em
`cmd/lima-desktop/main.go`, como `HostResources`.

## Complexity Tracking

Nenhuma violação da constituição.

| Item | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| Remover `ssh.known_hosts` da cópia (arquivo interno do Lima, Princípio IV; informativo; não é violação — nota 038) | Sem isso a cópia redefinida não inicia no Lima 2.3.0 (R7, R9) | Redefinir só o `machine-id` mantém as chaves da origem; não há opção oficial |
