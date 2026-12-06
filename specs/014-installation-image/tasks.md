# Tasks: Installation Image

**Input**: Design documents from `specs/014-installation-image/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/](contracts/), [quickstart.md](quickstart.md)

**Tests**: obrigatórios; cada teste escrito antes da implementação correspondente.

## Phase 1: Setup

- [X] T001 Apresentar o protótipo da seção **Installation image** no diálogo **New instance** (sem arquivo e com arquivo e aviso de espaço, em 1024 × 768 e 800 × 600, temas claro e escuro) e registrar a aprovação em `specs/014-installation-image/checklists/requirements.md` (contracts/ui.md; spec FR-002, FR-006, FR-010, FR-011, SC-005)
- [X] T002 Criar a branch `014-installation-image` a partir da `dev` depois da integração da 013, levando `specs/014-installation-image/`

## Phase 2: Foundational (Lima, Platform & Inventory)

- [X] T003 [P] Escrever testes de contrato de `Client.Templates` com saídas reais anonimizadas de `limactl template yq` do Lima 2.0.0 e 2.3.0 (`windows-11`, `windows-2025`, `default`, `vmType` nulo, saída ilegível, sem `images`) e de `IsLocalLocation` (sem `://`, `file://`, `https://`) em `internal/lima/templates_test.go` (data-model.md: `Template.Name`, `Template.Driver`, `Template.OS`, `Template.Arch`, `Template.Image`, `Template.LocalImage`; contracts/limactl.md; research.md R1; spec FR-001)
- [X] T004 Implementar `lima.Template` e a consulta única `template yq` em `internal/lima/templates.go`, substituindo `template copy --fill` com a mesma regra de driver e os mesmos filtros de nome, e `IsLocalLocation` em `internal/lima/image.go` (data-model.md: `Template.Name`, `Template.Driver`, `Template.OS`, `Template.Arch`, `Template.Image`, `Template.LocalImage`; research.md R1; spec FR-001, FR-014)
- [X] T005 [P] Escrever testes de `ImagePathProblem(text, home)` e da expressão (vazio, endereço, relativo, `~/` expandido com `home` e caminho absoluto devolvido, UTF-8 inválido, controles U+0000–U+001F e U+007F–U+009F, escape de `\` e `"`, `$HOME` e `{{.Dir}}` literais, tentativa de injeção) e de `CreateRequest` com imagem (`--set` antes do `--`, `ImageArch` fora de `^[a-z0-9_]+$` recusada sem executar, sem imagem igual à 004, comando copiável com `shellQuote` e `~`) em `internal/lima/image_test.go` e `internal/lima/create_test.go` (data-model.md: `CreateRequest.Image`, `CreateRequest.ImageArch`; contracts/limactl.md; research.md R2, R7; spec FR-004, FR-005, FR-008, FR-009)
- [X] T006 Implementar `ImagePathProblem` e a expressão em `internal/lima/image.go`, e `CreateRequest.Image`/`ImageArch` em `validate()`, `flags()` e `CreateCommand` de `internal/lima/create.go` (data-model.md: `CreateRequest.Image`, `CreateRequest.ImageArch`; research.md R2; spec FR-005, FR-008, FR-009)
- [X] T007 [P] Escrever testes de `InspectFile` (arquivo válido com tamanho, inexistente, pasta, vazio, sem leitura, link para arquivo aceito, link quebrado recusado) em `internal/platform/file_test.go` e implementar em `internal/platform/file.go` (data-model.md: `Image File.Size`, `Image File.Problem`; research.md R3; spec FR-004, FR-007)
- [X] T008 [P] Escrever testes de `CreationSpaceWarning` (imagem desconhecida mantém o texto da 004, disco + imagem arredondada para cima excede ou não o espaço livre, espaço desconhecido) em `internal/inventory/creation_test.go` e implementar em `internal/inventory/creation.go` (research.md R6; spec FR-011)

## Phase 3: User Story 1 - Choose the Installation Image (Priority: P1) 🎯 MVP

**Independent Test**: Criar a partir de `windows-11` com um ISO fora de `~/Downloads` e com outro
nome, e conferir na **Activity** e em `limactl list` a instância criada, com o original intacto.

- [X] T009 [US1] Escrever testes de UI em `internal/ui/create_test.go`: seção ausente em modelos sem imagem local; presente com `Installation image (<arch>)`, placeholder, nota do arquivo esperado e **Create** desabilitado sem arquivo; pré-preenchimento quando o arquivo do modelo é válido; caminho digitado e escolhido pelo seletor (cancelar mantém o valor; pasta inicial do modelo ou pessoal); mensagens de `ImagePathProblem` e `InspectFile`; resultado de inspeção obsoleto descartado; inspeção sem resposta em `inspectTimeout` (5 s) resulta em `The file cannot be read.` com **Create** desabilitado; troca de modelo descarta a escolha; comando equivalente com `--set`; revalidação ao confirmar sem executar quando o arquivo some; Enter não confirma e Esc cancela; requisição enviada com `Image` e `ImageArch`; log sem o caminho (data-model.md: `CreateRequest.Image`, `CreateRequest.ImageArch`; contracts/ui.md; spec FR-002, FR-003, FR-004, FR-006, FR-007, FR-009, FR-012, FR-013, FR-014, SC-001, SC-004)
- [X] T010 [US1] Implementar `TemplatesFunc` com `[]lima.Template` e `Services.InspectFile` em `internal/ui/app.go`, a seção, o seletor (`dialog.NewFileOpen`) e a inspeção assíncrona com `inspectTimeout` em `internal/ui/create_image.go`, a integração com validação, comando e revalidação em `internal/ui/create_dialog.go`, e a ligação real de `Client.Templates` e `platform.InspectFile` em `cmd/lima-desktop/main.go` (data-model.md: `Create Dialog State.Template`, `Create Dialog State.Image path`, `Create Dialog State.Inspection`; contracts/ui.md; research.md R3, R4, R7; spec FR-002, FR-003, FR-006, FR-007, FR-013)

## Phase 4: User Story 2 - Know What the Template Requires (Priority: P2)

**Independent Test**: Escolher `windows-11` sem o arquivo e conferir as notas de idioma e arquitetura,
o link e, com arquivo escolhido, o aviso de espaço com disco + imagem.

- [X] T011 [US2] Escrever testes de UI em `internal/ui/create_test.go` para a nota de idioma e arquitetura e o link **Download Windows 11** somente com `os: Windows`, ausência deles em modelo local não Windows, aviso de espaço com disco + imagem sem bloquear, e encaixe em 800 × 600 e 1024 × 768 nos temas claro e escuro (data-model.md: `Template.OS`; contracts/ui.md; spec FR-010, FR-011, SC-005)
- [X] T012 [US2] Implementar as notas Windows, o link e o uso de `CreationSpaceWarning` em `internal/ui/create_image.go` e `internal/ui/create_dialog.go` (data-model.md: `Template.OS`, `Create Dialog State.Windows notes`, `Create Dialog State.Space warning`; research.md R5, R6; spec FR-010, FR-011)

## Phase 5: Integration, Docs & Verification

- [X] T013 Adicionar teste de integração no Lima 2.0.0 e 2.3.0 em `internal/lima/create_integration_test.go`: modelo local de teste sem containerd, com imagens locais inexistentes nas duas arquiteturas; criação com `Image` apontando para um arquivo raw de 1 MiB com espaço, aspas, vírgula e barra invertida no caminho termina com sucesso, `lima.yaml` com o caminho e a outra arquitetura preservada, arquivo original intacto; sem `Image`, falha (research.md R2; spec FR-008, FR-012, SC-002, SC-003)
- [X] T014 Atualizar `README.md` (criação a partir de modelos com imagem local), `CHANGELOG.md`, `docs/architecture.md` (responsabilidades de `lima` e `platform`) e criar `docs/learning/014-installation-image.md`
- [X] T015 Executar `make verify` (integração no Lima 2.0.0 e 2.3.0 e SonarQube) e registrar em `specs/014-installation-image/validation.md` (spec SC-003, SC-005)
- [X] T016 Capturar imagens da implementação em 800 × 600 e 1024 × 768 e validar `quickstart.md` na janela real com o responsável, registrando em `specs/014-installation-image/validation.md` (spec SC-001, SC-002, SC-004)

## Dependencies & Execution Order

- T001 (protótipo aprovado) concluída; T002 depois da integração da 013 e antes de qualquer código.
- T003 → T004; T005 → T006 (T006 depende de T004 por `Template.Arch`); T007 e T008 em paralelo com
  a sequência do `lima`.
- US1 (T009/T010) depende da Phase 2; US2 (T011/T012) depende de US1.
- T013–T016 ao final. Commits e merge na `dev` somente após `make verify` aprovado e confirmação do
  responsável.

## Parallel Example

```text
T003 + T005 + T007 + T008   (testes em arquivos e pacotes diferentes)
T004 + T007 + T008
```

## Implementation Strategy

MVP = Phases 1–3 (escolher o ISO e criar sem falha nem instância incompleta). Depois US2 (notas
Windows e aviso de espaço), testável de forma independente.
