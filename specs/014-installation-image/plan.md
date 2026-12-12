# Implementation Plan: Installation Image

**Branch**: `014-installation-image` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary

Para modelos cuja imagem da arquitetura do computador é um arquivo local (no Lima 2.3.0,
`windows-11` e `windows`), o diálogo **New instance** mostra o campo **Installation image**, com
seletor de arquivos, nome esperado pelo modelo e, para convidados Windows, as notas de idioma e o
link de download. **Create** só fica disponível com um arquivo válido, verificado de novo antes de
executar. A criação usa `--set` conforme o [contrato com o Lima](contracts/limactl.md): troca as
localizações afetadas pela arquitetura e preserva o restante. A leitura dos modelos passa de
`template copy --fill` para uma consulta JSON `template yq`, que também informa sistema, arquitetura
e imagens.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (`dialog.NewFileOpen`); sem dependências novas
- **Storage**: nenhum; a escolha não é guardada
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768, integração no Lima 2.0.0 e
  2.3.0 com modelo local e arquivo raw de 1 MiB, `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne portáteis para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Performance Goals**: leitura dos modelos no mesmo tempo de hoje (uma consulta por modelo);
  inspeção do arquivo fora da goroutine da interface
- **Constraints**: o arquivo do usuário nunca é alterado; nenhum modelo fora da lista oficial; textos
  da interface em inglês

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Argumentos separados sem shell; caminho validado e escapado como literal `yq`; recusa de controles e UTF-8 inválido; sem `strenv`/arquivo temporário | Conforme | Conforme | R2, R3: injeção testada nas duas versões sem efeito |
| II — Simplicity & Additive Evolution | Uma consulta por modelo (substitui, não soma); sem dependências; reaproveita `Services`, `problemLabel`, `shellQuote` | Conforme | Conforme | R1, R4, R6 |
| III — Idiomatic Go | Funções pequenas e puras em `lima` e `inventory`; inglês no código | Conforme | Conforme | data-model.md |
| IV — Native Lima Integration (NON-NEGOTIABLE) | Só `limactl` (`template yq`, `create --set`); modelo oficial preservado; a cópia do ISO é do Lima; comando equivalente reproduzível | Conforme | Conforme | R1, R2, R7 |
| V — Operational Robustness & Resilience | Inspeção assíncrona com prazo de 5 s e resultado obsoleto descartado; revalidação antes de executar; nenhuma criação sem arquivo válido | Conforme | Conforme | R3 |
| VI — Quality & Testability | Testes de contrato com saídas reais de `template yq`; integração 2.0.0/2.3.0; testes antes da implementação; `make verify` | Conforme | Conforme | quickstart.md |
| VII — UX & Portability | Protótipo aprovado (2026-12-01); cabe em 800 × 600 e 1024 × 768; inspeção em `platform` | Conforme | Conforme | Protótipo aprovado em 2026-12-01 (fora do controle de versão), aprovação registrada em [checklists/requirements.md](checklists/requirements.md); caminho local retirado (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)) |
| VIII — Spec-Driven Development | Spec aprovada → plano → tarefas → implementação → validação | Conforme | Conforme | Fluxo completo |
| IX — Language & Documentation | Títulos em inglês, conteúdo em pt-BR; `README.md`, `CHANGELOG.md`, `docs/architecture.md`, nota de aprendizado | Conforme | Conforme | Tarefas de documentação |

## Project Structure

### Documentation (this feature)

```text
specs/014-installation-image/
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
internal/lima/templates.go                 # Template (Name, Driver, OS, Arch, Image) via template yq
internal/lima/templates_test.go            # Contrato com saídas reais anonimizadas de template yq
internal/lima/image.go                     # IsLocalLocation, ImagePathProblem, imageExpression
internal/lima/image_test.go                # Escape, recusas, injeção, ~/
internal/lima/create.go                    # CreateRequest.Image; --set em flags() e CreateCommand
internal/lima/create_test.go
internal/lima/create_integration_test.go   # Modelo local + arquivo raw de 1 MiB, 2.0.0 e 2.3.0
internal/platform/file.go                  # InspectFile (Stat, regular, tamanho, leitura)
internal/platform/file_test.go
internal/inventory/creation.go             # CreationSpaceWarning
internal/inventory/creation_test.go
internal/ui/app.go                         # TemplatesFunc devolve []lima.Template; Services.InspectFile
internal/ui/create_dialog.go               # Seção Installation image, validação e revalidação
internal/ui/create_image.go                # Campo, seletor, notas Windows, inspeção assíncrona
internal/ui/create_test.go                 # Fluxos, bloqueios, comando, tamanhos e temas
cmd/lima-desktop/main.go                   # Liga Client.Templates e platform.InspectFile
docs/architecture.md                       # Responsabilidades de lima e platform
```

**Structure Decision**: Nenhum pacote novo. A regra do Lima (local ou não, literal `yq`) fica em
`lima`, sem entrada e saída; a inspeção do arquivo fica em `platform` e chega à interface por
`Services.InspectFile`, ligado em `cmd/lima-desktop/main.go`, como `DirSize` na 012.

## Complexity Tracking

Nenhuma violação.
