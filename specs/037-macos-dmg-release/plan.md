# Implementation Plan: macOS DMG Release

**Branch**: `037-macos-dmg-release` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/037-macos-dmg-release/spec.md`

## Summary

Publicar o `.dmg` do macOS na release, com a mesma versão do AppImage, sem notarização. O trabalho é
de pipeline e de scripts: dois scripts para gerar e validar o `.dmg`, um job de leitura para gerar
o SBOM do macOS e conferir o manifesto com os dois instaladores e os dois SBOMs, e o job de publicação
que assina, atesta e libera a release após conferir os 8 assets no rascunho. O modo de teste manual
executa todo o fluxo até o candidato de release verificado. Decisões em [research.md](research.md) e
contrato em [contracts/release.md](contracts/release.md).

## Technical Context

**Language/Version**: Bash e YAML (GitHub Actions); testes em Go 1.27 (`go.mod`); sem código de aplicação

**Primary Dependencies**: ferramentas do macOS (`hdiutil`, `codesign`, `shasum`); ações do pipeline já
fixadas por hash (`upload-artifact`, `download-artifact`, `sbom-action`, `cosign-installer`,
`attest-build-provenance`). Nenhum módulo Go e nenhuma ação nova.

**Storage**: Nenhum; artefatos temporários do pipeline.

**Testing**: testes de scripts em `internal/platform`, testes da lógica de publicação com respostas
simuladas do GitHub, análise do workflow, *dry-run* e verificação do Gatekeeper na primeira instalação
com o `.dmg` oficial baixado pelo navegador.

**Target Platform**: macOS 13.5+ em Apple Silicon (empacotamento no runner `macos-15`); Linux AMD64 sem
mudança de comportamento.

**Project Type**: Pipeline de release de uma aplicação desktop.

**Performance Goals**: o job do macOS fica dentro de poucos minutos (a `036` empacota o `.app` em ~20 s
localmente; o `.dmg` acrescenta segundos).

**Constraints**: sem segredos novos, sem credenciais da Apple, sem permissão de escrita fora do
`publish-release`, publicação atômica e preservação de tags e assets já publicados.

**Scale/Scope**: 15 requisitos funcionais; 2 scripts de empacotamento e validação, 1 workflow, 1
`Makefile` e documentação de release.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem segredos novos; job do macOS e SBOM com `contents: read`; ferramenta de terceiros fora do job com escrita; assinatura e proveniência cobrem o `.dmg`; o `.dmg` não é apresentado como notarizado | Conforme | Conforme | research R6, R8; [contracts/release.md](contracts/release.md) Job Graph |
| II — Simplicity & Additive Evolution | Ferramentas nativas (`hdiutil`), sem `create-dmg`; ações já fixadas; Linux inalterado; um modo de teste só porque a alternativa é publicar de verdade | Conforme | Conforme | research R2, R8; Complexity Tracking |
| III — Idiomatic Go | Sem código de aplicação; os testes seguem o estilo existente | N/A | N/A | — |
| IV — Native Lima Integration | Sem relação | N/A | N/A | — |
| V — Operational Robustness & Resilience | Desmontagem com nova tentativa e falha explícita; checksum conferido entre jobs; conjunto de assets conferido antes de publicar | Conforme | Conforme | research R3, R5, R7 |
| VI — Quality & Testability | Testes automatizados no macOS dos scripts e dos casos recusados; `make verify`; execução de teste do pipeline | Conforme | Conforme | research R9; [quickstart.md](quickstart.md) |
| VII — UX & Portability | macOS declarado suportado só depois da primeira release validada; aviso do Gatekeeper documentado; sem mudança visual | Conforme | Conforme | [spec.md](spec.md) FR-009, FR-011 |
| VIII — Spec-Driven Development | Spec `037` aprovada em 2026-12-10; decisões em `research.md` | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | Títulos em inglês; conteúdo em pt-BR; documentação não afirma notarização | Conforme | Conforme | FR-010; SC-006 |

> Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): o Princípio III foi avaliado
> como `N/A` antes da correção de foco em `internal/ui/disk_dialog.go` e `internal/ui/network_dialog.go`
> (T022), que alterou código de aplicação. Reavaliado como **Conforme**: a correção é Go idiomático
> com Fyne, passa o `*keyButton` já existente como `opener`, sem estado global nem dependência nova,
> e inclui testes de regressão em `internal/ui/disk_test.go` e `internal/ui/network_test.go` (Princípio
> VI). Evidência: commit `bc00b0b`; `make verify` (SonarQube `PASSED`) e `make check` aprovados após a
> correção ([validation.md](validation.md) Workflow and Quality Checks).

## Project Structure

### Documentation (this feature)

```text
specs/037-macos-dmg-release/
├── spec.md
├── plan.md
├── research.md
├── quickstart.md
├── contracts/release.md
├── checklists/requirements.md
└── tasks.md             # /speckit.tasks
```

`data-model.md` não se aplica: não há dados nem entidades persistidas.

### Source Code (repository root)

```text
scripts/
├── package-macos-dmg.sh                     # novo: cria o .dmg a partir do .app
├── validate-macos-dmg.sh                    # novo: monta, confere e desmonta
├── validate-macos-app.sh                    # reaproveita a validação do .app montado
└── publish-release.sh                       # novo: cria, confere e promove o rascunho
Makefile                                     # package-macos-dmg, validate-macos-dmg
.github/workflows/release.yml                # jobs, checksums por job, SBOM do macOS, publicação, dry-run
internal/platform/
├── release_scripts_darwin_test.go           # testes dos scripts do .dmg
└── release_scripts_linux_test.go            # recusa de plataforma, AppImage dev e publicação simulada
README.md, CONTRIBUTING.md, SECURITY.md, CHANGELOG.md,
docs/release.md, docs/user-guide.md          # documentação (FR-010)
docs/diagrams/release-pipeline.mmd           # fonte do diagrama de release
docs/learning/037-macos-dmg-release.md       # nota de aprendizado
```

**Structure Decision**: Manter o desenho da `034` e da `036`: scripts versionados em `scripts/`,
alvos de empacotamento no `Makefile` e orquestração no `release.yml`. Extrair a sequência de
rascunho, conferência e promoção para um script testável com `gh` simulado. Nenhum pacote Go
muda fora dos testes.

> Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): a frase "nenhum pacote Go muda
> fora dos testes" deixou de valer na implementação. Durante a validação, `internal/ui/disk_dialog.go` e
> `internal/ui/network_dialog.go` foram corrigidos para devolver o foco ao botão de origem (regressão
> do NFR-003 da [033](../033-dialog-system/spec.md)), com testes de regressão em
> `internal/ui/disk_test.go` e `internal/ui/network_test.go` (commit `bc00b0b`, tarefa T022 em
> [tasks.md](tasks.md)).

## Validation Order

1. Validar os scripts no macOS, a recusa fora dele e a regressão Linux. Exercitar a montagem do
   manifesto e a publicação com fixtures locais, incluindo falhas e assets ausentes ou extras.
2. Executar `make verify` e o *dry-run* na branch da `037` no GitHub antes da integração. Após a promoção,
   repetir o *dry-run* na `main` antes da primeira tag com `.dmg`. Registrar cada fase em
   `validation.md`.
3. Na primeira release, verificar os assets e a instalação pública. Registrar o fluxo observado no
   Gatekeeper sem alterar a proteção global. As notas iniciais usam as instruções da Apple; a
   documentação do produto registra a disponibilidade e o fluxo observado após as verificações.

## Complexity Tracking

| Exception | Concrete need | Simpler alternative rejected |
|---|---|---|
| Gatilho `workflow_dispatch` (modo de teste, sem publicação) | O pipeline só roda em tags, e uma tag de teste que passasse criaria uma release pública sujeita à política de imutabilidade | Testar com tags reais — rejeitado: usaria o fluxo oficial para um teste |
| Job Linux extra (`sbom-macos`) | O SBOM do binário do macOS precisa de uma ferramenta de terceiros, que não deve rodar no job com permissão de escrita, e o suporte da ação em runner macOS não está documentado | Gerar no `publish-release` — rejeitado (superfície do job privilegiado); no runner macOS — rejeitado (não documentado) |

Nenhuma violação da constituição.

> Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): as duas linhas acima não
> registram violações da constituição; são decisões de desenho informativas, com a justificativa em
> [research.md](research.md) (R8 para o `workflow_dispatch` e R6 para o `sbom-macos`). O cabeçalho
> `Exception` da tabela é mantido como registro histórico. Nenhuma violação da constituição.
