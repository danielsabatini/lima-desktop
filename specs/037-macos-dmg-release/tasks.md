---

description: "Lista de tarefas para a publicação do DMG do macOS (037)"
---

# Tasks: macOS DMG Release

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[contracts/release.md](contracts/release.md) e [quickstart.md](quickstart.md).

**Tests**: Conforme `CONTRIBUTING.md`, escrever e rodar os testes antes da implementação correspondente.

**Format**: `[ID] [P?] [Story] Descrição`. `[P]` indica tarefas em arquivos distintos, sem
dependência entre elas dentro da fase.

## Phase 1: Setup

- [x] T001 Confirmar o estado de referência com `make check` como descrito em `CONTRIBUTING.md` e registrar plataforma, versões do Lima e pendências em `specs/037-macos-dmg-release/validation.md`.

## Phase 2: User Story 1 - Install on a Mac from the Release (P1)

**Independent Test**: Gerar e conferir o `.dmg` e instalar a release oficial pelo Finder em um Mac
Apple Silicon, conforme os cenários 1, 2 e 5 do [quickstart](quickstart.md).

### Tests

- [x] T002 [P] [US1] Em `internal/platform/release_scripts_darwin_test.go`, testar `.dmg` com versão numérica e `dev`, imagem vazia ou corrompida, nome ou versão inválidos (inclusive prefixos de versão), `.app` ausente, atalho ausente ou incorreto, assinatura quebrada e desmontagem após sucesso ou falha. Cobrir a compatibilidade da validação do `.app` da `036` (FR-001 a FR-003, FR-012; SC-005).
- [x] T003 [P] [US1] Em `internal/platform/release_scripts_linux_test.go`, testar que os dois scripts do `.dmg` recusam Linux antes de criar ou montar uma imagem (FR-012).

### Implementation

- [x] T004 [US1] Criar `scripts/package-macos-dmg.sh` com `Lima Desktop.app`, atalho para `/Applications`, volume `Lima Desktop` e saída temporária promovida ao nome final após criar a imagem `UDZO`/`HFS+` (FR-001, FR-002).
- [x] T005 [US1] Criar `scripts/validate-macos-dmg.sh`: montagem somente leitura, conteúdo e desmontagem confirmada também após erro. Em `scripts/validate-macos-app.sh`, aceitar explicitamente o nome `Lima Desktop.app` quando consultado pelo validador do `.dmg`, preservando o contrato da `036` e conferindo assinatura *ad-hoc* e versão exata (FR-002, FR-003; SC-005).
- [x] T006 [US1] Acrescentar `package-macos-dmg` e `validate-macos-dmg` ao `Makefile`, com a mesma `VERSION` do `.app`, e executar os cenários 1 e 2 de `specs/037-macos-dmg-release/quickstart.md` (FR-001 a FR-003, FR-012).
- [x] T007 [US1] Na primeira instalação da release oficial, executar a checagem do Gatekeeper do cenário 5 de `specs/037-macos-dmg-release/quickstart.md` e registrar quarentena, fluxo gráfico, versão do macOS e tempo até a abertura em `specs/037-macos-dmg-release/validation.md` (FR-009; SC-001).
  - Nota de 2026-12-11: concluída por declaração do responsável; quarentena, caminho gráfico e tempo exato não foram registrados ([validation.md](validation.md) Success Criteria).

## Phase 3: User Story 2 - Publish Both Platforms Atomically (P1)

**Independent Test**: Conferir a promoção do rascunho com GitHub simulado e executar o modo
manual com e sem falha do macOS, sem criação de tags.

### Tests

- [x] T008 [US2] Em `internal/platform/release_scripts_linux_test.go`, cobrir o AppImage em `VERSION=dev`, verificando nome, checksum e `--version` com as fixtures existentes (FR-013, FR-015).
- [x] T009 [US2] Em `internal/platform/release_scripts_linux_test.go`, simular `gh`: sucesso só com os oito arquivos em estado `uploaded`; release ou rascunho existente, erro de API, falha de upload, asset ausente, duplicado, extra ou incompleto não promovem o rascunho; resposta incerta na promoção exige confirmação do estado (FR-004, FR-014).

### Implementation

- [x] T010 [US2] Em `.github/workflows/release.yml`, preservar o gate oficial e a geração de notas no fluxo por tag, definir `VERSION=dev` no `workflow_dispatch` e restringir `publish-release` a `push` de tag com sucesso das dependências. Serializar as publicações por tag (FR-002, FR-004, FR-008, FR-013 a FR-015).
- [x] T011 [US2] Em `.github/workflows/release.yml`, empacotar e validar o `.dmg` no `macos-15`, conferir que o executável para o SBOM coincide com o da imagem montada, e enviar `.dmg` e Mach-O em artefatos internos distintos, cada um com seu checksum (FR-001 a FR-003, FR-008).
- [x] T012 [US2] Criar `scripts/publish-release.sh` para enviar os oito caminhos explícitos a um rascunho, conferir o conjunto e o estado dos assets no GitHub e promover apenas o rascunho completo. Cobrir o tratamento de concorrência e de resposta incerta de acordo com o contrato (FR-004, FR-014).

## Phase 4: User Story 3 - Verify the Downloaded Files (P2)

**Independent Test**: Conferir o manifesto final no candidato de teste; na primeira release,
verificar checksum, Cosign e proveniência do `.dmg` original e de uma cópia modificada.

- [x] T013 [US3] Preparar fixtures locais em `.workspace/` para exercitar a validação do `SHA256SUMS.txt` em `.github/workflows/release.yml`: 4 entradas válidas e recusa de arquivo ausente, entrada duplicada, entrada inesperada ou hash divergente, conforme `specs/037-macos-dmg-release/contracts/release.md` (FR-005).
- [x] T014 [US3] Em `.github/workflows/release.yml`, gerar o SBOM SPDX do Mach-O verificado no job Linux `sbom-macos`, desativar uploads implícitos da ação nos dois jobs e calcular o checksum do novo SBOM. Reunir e validar o manifesto de quatro entradas no `release-candidate` para os dois gatilhos (FR-005, FR-007, FR-008, FR-013, FR-015).
- [x] T015 [US3] Em `.github/workflows/release.yml`, baixar e conferir `release-candidate`, assinar AppImage, `.dmg` e manifesto com Cosign, atestar os quatro sujeitos do manifesto e só depois chamar `scripts/publish-release.sh` no fluxo por tag (FR-004, FR-005, FR-006, FR-008).

## Phase 5: User Story 4 - Documentation That Matches the Release (P2)

**Independent Test**: As instruções seguem o teste do Gatekeeper e a lista de assets; a
disponibilidade oficial é conferida contra a primeira release aprovada.

- [x] T016 [US4] Preparar as notas em `.github/workflows/release.yml` e as instruções em `docs/release.md` para instalação, Gatekeeper e verificação do `.dmg`, referenciando a Apple. Registrar a mudança no `CHANGELOG.md` e atualizar `CONTRIBUTING.md` e `docs/diagrams/release-pipeline.mmd` para o fluxo de empacotamento e validação (FR-009, FR-010; SC-006).
- [x] T017 [US4] Depois do sucesso da primeira release com `.dmg`, atualizar `README.md`, `SECURITY.md`, `docs/release.md` e `docs/user-guide.md` para registrar disponibilidade, suporte e cobertura da cadeia de suprimentos efetivamente publicada (FR-010, FR-011; SC-002, SC-006).

## Phase 6: Cross-Cutting Validation

- [x] T018 [P] Registrar a prática de validar artefatos e manifestos em `docs/learning/037-macos-dmg-release.md`, com referências oficiais (Princípio IX).
- [x] T019 Validar `.github/workflows/release.yml`, executar `make verify` no macOS e `make check` no Linux AMD64, e executar o cenário 4 de `specs/037-macos-dmg-release/quickstart.md` no GitHub antes da integração. Registrar aprovação do SonarQube, resultado do *dry-run* e da simulação de falha em `specs/037-macos-dmg-release/validation.md` (SC-004, SC-005, SC-007).
- [x] T020 Depois da promoção e antes da primeira tag, repetir o cenário 4 na `main` e registrar o candidato verificado e a ausência de tag ou release criada pelo teste em `specs/037-macos-dmg-release/validation.md` (FR-014; SC-007).
- [x] T021 Após publicação autorizada da primeira release com `.dmg`, executar o cenário 5 e registrar em `specs/037-macos-dmg-release/validation.md` o link, a lista exata dos assets, instalação e verificações positivas e negativas (SC-001 a SC-003, SC-006).
  - Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): o SC-001 não foi verificado na T021. A quarentena e o fluxo do Gatekeeper não foram observados e o tempo até a abertura não foi medido ([validation.md](validation.md) Pending); o SC-001 ficou com a T007, concluída depois por declaração do responsável (nota abaixo da T007). SC-002, SC-003 e SC-006 têm a evidência registrada em [validation.md](validation.md) Success Criteria.
- [x] T022 Registro retroativo (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)): em `internal/ui/disk_dialog.go` e `internal/ui/network_dialog.go`, passar o próprio `*keyButton` como `opener` dos diálogos de confirmação e de **CLI commands**, em vez de `&d.*.Button`, para que o foco volte ao botão de origem ao fechá-los; testes de regressão em `internal/ui/disk_test.go` e `internal/ui/network_test.go`. Corrige a regressão do retorno de foco exigido pelo NFR-003 da [033](../033-dialog-system/spec.md), encontrada durante a T019 e corrigida no commit `bc00b0b` ([validation.md](validation.md) Workflow and Quality Checks).

## Dependencies & Execution Order

- T001 estabelece a referência. T002 e T003 precedem T004 a T006. T007 ocorre na primeira
  instalação da release oficial.
- T008 precede T010; T009 precede T012. T013 precede T014, que usa os artefatos de T010 e T011.
  T015 integra T012 e T014.
- T016 usa a documentação da Apple e depende do fluxo da T015. T019 valida a entrega antes da
  integração; T020 é o teste oficial anterior à primeira tag. A T017 depende da aprovação do
  pipeline da release e antecede a conferência final de documentação da T021.

## Implementation Strategy

1. Validar primeiro o `.dmg` local, sem depender de publicação.
2. Integrar builds, SBOMs, checksums e publicação como conjunto; validar primeiro o modo manual.
3. Na primeira release aprovada, confirmar os dois instaladores e os arquivos de verificação e
   atualizar as declarações de disponibilidade e suporte.
