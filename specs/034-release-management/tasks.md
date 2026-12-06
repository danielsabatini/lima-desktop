---

description: "Task list for Versioning, Packaging and Release Management (034)"
---

# Tasks: Versioning, Packaging and Release Management

**Input**: Design documents from `specs/034-release-management/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [contracts/release.md](contracts/release.md), [quickstart.md](quickstart.md)

**Tests**: obrigatórios pelo Princípio VI; cada tarefa de teste MUST ser escrita e falhar antes da implementação correspondente. Complexidade cognitiva `<= 15` por função.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode executar em paralelo
- **[Story]**: História de usuário atendida (`[US1]`, `[US2]`, `[US3]`, `[US4]`)

---

## Phase 1: User Story 1 - Identify the Installed Application Version (Priority: P1) 🎯 MVP

- [X] T001 [US1] Escrever testes unitários em `internal/buildinfo/buildinfo_test.go`: defaults de desenvolvimento (`dev`, `unknown`), metadados injetados, `IsRelease()`, `FormatCLI()` e `GOOS`/`GOARCH` (FR-002, FR-003)
- [X] T002 [US1] Implementar `internal/buildinfo/buildinfo.go` (depende de T001; [research.md](research.md) R3)
- [X] T003 [P] [US1] Escrever testes da flag `--version` em `cmd/lima-desktop/version_test.go`: saída estruturada em `stdout`, código `0` sem abrir GUI e sem bloquear por instância única (FR-005)
- [X] T004 [P] [US1] Escrever testes do bloco **About Lima Desktop** em `internal/ui/topbar_test.go`: exibição de versão, commit, build UTC e plataforma em **Help → About & Docs**, nos temas claro e escuro e em `800 × 600` / `1024 × 768` (FR-004)
- [X] T005 [US1] Integrar `buildinfo` em `cmd/lima-desktop/main.go` (`--version` antes de `acquireInstance()` e passagem para `ui.Services`) e adicionar o bloco **About Lima Desktop** em `internal/ui/app.go` e `internal/ui/help_dialog.go` (depende de T002, T003, T004)

## Phase 2: User Story 2 - Download, Verify and Run the Linux AppImage Safely (Priority: P1)

- [X] T006 [US2] Escrever testes dos scripts de build, empacotamento e validação (incluindo checagem do `.desktop`, `AppRun`, ausência de `LD_LIBRARY_PATH` e contrato de nomes) em `internal/platform/release_scripts_linux_test.go` (FR-006, FR-008, FR-010, FR-012)
- [X] T007 [US2] Implementar `scripts/build-release.sh` (build com `-trimpath` e `-ldflags` injetando `internal/buildinfo`, sem alterar arquivos versionados) e `scripts/package-appimage.sh` (AppDir com `AppRun`, ícone `icon.svg`, `.desktop`, `appimagetool` fixado por versão e SHA-256, nome `lima-desktop_X.Y.Z_linux_amd64.AppImage`) (depende de T005, T006; [research.md](research.md) R1, R4)
- [X] T008 [US2] Implementar `scripts/validate-appimage.sh` (integridade, arquitetura x86-64, `--version` via `--appimage-extract-and-run`, verificação de `.desktop`/ícone e checksum `SHA256SUMS.txt`), adicionar alvos `build`, `package-appimage` e `validate-appimage` no `Makefile` e ignorar `/dist/` em `.gitignore` e `sonar-project.properties` (depende de T007; [contracts/release.md](contracts/release.md))

## Phase 3: User Story 3 - Publish an Official Release Automatically From a Git Tag (Priority: P2)

- [X] T009 [US3] Escrever testes do extrator de release notes em `internal/platform/release_scripts_linux_test.go`: extração válida de `## [X.Y.Z]`, erro em versão inexistente, erro em seção vazia e rejeição de tags fora do SemVer 2.0 (FR-001, FR-013, FR-014)
- [X] T010 [US3] Implementar `scripts/extract-changelog.sh` (depende de T009; [research.md](research.md) R6)
- [X] T011 [US3] Implementar `.github/workflows/release.yml`: disparo por tag `v*`, validação de formato SemVer e ancestralidade em `origin/main`, proteção contra release duplicada, `make check`, build/empacotamento/validação do AppImage, `SHA256SUMS.txt`, SBOM SPDX, assinatura Cosign *keyless* (OIDC), GitHub Build Provenance, montagem das release notes e publicação atômica no GitHub Releases com permissões mínimas por job (depende de T008, T010; [research.md](research.md) R5–R7)

## Phase 4: User Story 4 - Build Locally and Operate Releases Without Undocumented Knowledge (Priority: P3)

- [X] T012 [P] [US4] Criar `docs/release.md` (política de versionamento, build local, empacotamento AppImage, compatibilidade `glibc`/`FUSE`/Wayland/X11, fluxo completo `dev → stg → main` + `make verify` local + tag, verificação SHA-256/Cosign/proveniência, preservação de `~/.lima` e tratamento de falhas) (FR-009, FR-016, NFR-005)
- [X] T013 [P] [US4] Atualizar `docs/architecture.md` (registrar `internal/buildinfo`, scripts de release, `docs/diagrams/`, `CONTRIBUTING.md` e `.github/workflows/`), `README.md` (enxuto para usuário final apontando para cada fonte da verdade), criar `CONTRIBUTING.md`, `docs/user-guide.md` e os diagramas `docs/diagrams/*.mmd`, atualizar `CHANGELOG.md` e criar `docs/learning/034-release-management.md` (FR-016)

## Phase 5: Polish & Cross-Cutting Concerns

- [X] T014 Executar `make verify` local (SonarQube `PASSED`, cobertura >= 80% no código novo), executar build + empacotamento + validação local do AppImage conforme [quickstart.md](quickstart.md) e registrar as evidências em `specs/034-release-management/validation.md` (SC-001–SC-005)

## Dependencies

- Phase 1 (US1: metadados de versão) é pré-requisito para o empacotamento (US2), pois a validação do AppImage verifica `--version`.
- Phase 2 (US2: scripts de build/AppImage) é pré-requisito para o workflow (US3).
- Phase 4 (US4: documentação) depende da definição final dos comandos e do workflow; T012 e T013 podem rodar em paralelo.
- Phase 5 depende de todas as fases anteriores.

## Implementation Strategy

1. US1 (MVP): `internal/buildinfo`, `--version` na CLI e **About Lima Desktop** em **Help**.
2. US2: build local reproduzível e pacote Linux AMD64 AppImage validado com e sem FUSE.
3. US3: extrator de release notes e `.github/workflows/release.yml` enxuto com segurança completa da cadeia de suprimentos.
4. US4 + validação final com `make verify` e teste prático do AppImage local.
