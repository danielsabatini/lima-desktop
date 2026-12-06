# Implementation Plan: Versioning, Packaging and Release Management

**Branch**: `034-release-management` | **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

## Summary

Implementar metadados de versão embutidos no build (`internal/buildinfo`, flag CLI `--version` e
bloco **About** em **Help → About & Docs**), scripts versionados de build, empacotamento e
validação de **Linux AMD64 AppImage** (com `Makefile` para uso local sem credenciais), workflow
enxuto de release no GitHub Actions disparado por tag `vX.Y.Z` na `main` (validação de branch e
tag, `make check`, build/AppImage, validação do artefato, `SHA256SUMS.txt`, SBOM SPDX, assinatura
*keyless* Cosign, proveniência GitHub e publicação atômica no GitHub Releases) e documentação
operacional completa.

## Technical Context

- **Language/Version**: Go 1.27 (conforme `go.mod`)
- **Primary Dependencies**: Fyne v2.8.3 (`CGO_ENABLED=1`), biblioteca padrão — **sem novas
  dependências Go**
- **Packaging / CI Tools**: `appimagetool` (fixado por versão e SHA-256), GitHub Actions (ações
  fixadas por SHA/versão), `anchore/sbom-action` (SPDX), `sigstore/cosign-installer` (*keyless*
  OIDC), `actions/attest-build-provenance`, `gh` CLI
- **Storage**: nenhum
- **Testing**: testes unitários em `internal/buildinfo`, testes de CLI em `cmd/lima-desktop`,
  testes de UI em `internal/ui/topbar_test.go`, testes automatizados dos scripts de changelog e
  validação de AppImage, `make verify` local (SonarQube `PASSED`)
- **Target Platform**: Linux AMD64 (única plataforma validada nesta entrega; demais reservadas na
  matriz)
- **Project Type**: Aplicação desktop + pipeline de release
- **Constraints**: zero credenciais estáticas no repositório; SonarQube mantido local; build local
  funcional sem credenciais de assinatura; pipeline o mais simples possível

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Sem root, sem credenciais no repositório, menor privilégio por job, ações/ferramentas fixadas, `govulncheck`, assinatura + proveniência + SBOM | Conforme | Conforme | [research.md](research.md) (R4, R5) |
| II — Simplicity & Additive Evolution | Zero novas dependências Go; scripts enxutos + GitHub Actions nativo sem GoReleaser; entrega aditiva focada na plataforma validada | Conforme | Conforme | [research.md](research.md) (R2) |
| III — Idiomatic Go | Pacote pequeno `internal/buildinfo` só com biblioteca padrão; nomes e comentários em inglês; `gofmt` | Conforme | Conforme | [research.md](research.md) (R3) |
| IV — Native Lima Integration | Versão do app independente da versão do Lima; AppImage não altera `LD_LIBRARY_PATH` nem recursos em `~/.lima` | Conforme | Conforme | [research.md](research.md) (R1) |
| V — Operational Robustness & Resilience | `--version` antes do lock de instância única; falhas bloqueiam publicação atômica; imutabilidade de releases | Conforme | Conforme | [research.md](research.md) (R3, R6) |
| VI — Quality & Testability | Testes antes do código; cobertura >= 80% no código novo; `make verify` com SonarQube `PASSED` local; `make check` no CI | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | Apenas Linux AMD64 publicado (única validada); macOS/Windows reservados para specs próprias; **About** no padrão visual da `033` | Conforme | Conforme | [contracts/release.md](contracts/release.md) |
| VIII — Spec-Driven Development | Spec `034` aprovada em 2026-12-05; `plan.md`, `research.md`, `contracts/release.md`, `quickstart.md` e `tasks.md` antes do código | Conforme | Conforme | `specs/034-release-management/` |
| IX — Language & Documentation | UI e código em inglês; docs e artefatos Spec Kit em pt-BR; atualização de `docs/architecture.md`, `README.md`, `CHANGELOG.md`, `docs/release.md` e `docs/learning/034-release-management.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/buildinfo/
├── buildinfo.go                   # Version, Commit, BuildTime, Info, Current, FormatCLI, IsRelease
└── buildinfo_test.go              # testes unitários de metadados e formatação
cmd/lima-desktop/
├── main.go                        # flag --version antes de acquireInstance(); injeta buildinfo no UI
└── version_test.go                # testes da consulta de versão via CLI
internal/ui/
├── app.go                         # campo VersionInfo (ou buildinfo.Info) em Services
├── help_dialog.go                 # bloco About Lima Desktop em Help → About & Docs
└── topbar_test.go                 # testes do About em Help (claro/escuro, 800×600 e 1024×768)
scripts/
├── build-release.sh               # build reproduzível com -trimpath e -ldflags
├── package-appimage.sh            # montagem AppDir + empacotamento AppImage (appimagetool fixado)
├── validate-appimage.sh           # validação do artefato (integridade, ELF/arch, --version, extração, SHA-256)
└── extract-changelog.sh           # extração e validação da seção [X.Y.Z] do CHANGELOG.md para release notes
.github/workflows/
└── release.yml                    # pipeline de release por tag vX.Y.Z na main (menor privilégio)
Makefile                           # alvos build, package-appimage, validate-appimage
.gitignore, sonar-project.properties  # ignorar /dist/ de builds locais
docs/
├── architecture.md                # registra internal/buildinfo, scripts, docs/diagrams/, CONTRIBUTING.md e .github/workflows/
├── diagrams/                      # diagramas Mermaid (*.mmd) integrados à documentação
├── user-guide.md                  # manual do usuário final, atalhos e limitações (separado do README.md)
├── release.md                     # guia operacional completo de versionamento, build, release e recuperação
└── learning/034-release-management.md
CONTRIBUTING.md                    # guia completo para contribuidores
README.md                          # porta de entrada enxuta para usuário final apontando para as docs oficiais
CHANGELOG.md                       # seção Unreleased atualizada
```

## Complexity Tracking

Nenhuma violação da constituição.
