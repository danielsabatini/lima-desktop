# Validation: Versioning, Packaging and Release Management

Validação em 2026-12-06, Linux AMD64.

## Automated

- `make verify` aprovado (`exit 0`), com:
  - `gofmt`, `go vet ./...` e `go vet` multiplataforma (`darwin`, `windows`, incluindo
    `internal/buildinfo`);
  - `golangci-lint`: `0 issues`;
  - testes unitários com `-race` (`internal/buildinfo` 88,9%, `cmd/lima-desktop`,
    `internal/platform` 83,4%, `internal/ui` 96,3% e demais pacotes);
  - testes de integração com Lima `2.0.0` e `2.3.0`;
  - `govulncheck`: nenhuma vulnerabilidade encontrada;
  - SonarQube: `QUALITY GATE STATUS: PASSED` (0 novas violações, cobertura em código novo > 90%).

## AppImage Build and Validation

- `VERSION=0.1.0 make package-appimage` gerou `dist/lima-desktop_0.1.0_linux_amd64.AppImage`
  (13 MiB) e `dist/SHA256SUMS.txt` usando `AppImage/appimagetool` `1.9.1` validado por SHA-256.
- `VERSION=0.1.0 make validate-appimage` aprovado sem FUSE (`--appimage-extract-and-run` e
  `--appimage-extract`): verificados arquitetura `ELF 64-bit x86-64`, checksum SHA-256,
  `lima-desktop.desktop`, ícone SVG, ausência de `LD_LIBRARY_PATH` e ausência de bibliotecas do
  sistema em `usr/lib`.
- `./dist/lima-desktop_0.1.0_linux_amd64.AppImage --appimage-extract-and-run --version` retornou:
  `Lima Desktop 0.1.0` / `Commit: 97008f2` / `Built: 2026-12-06T01:02:46Z` / `Platform: linux/amd64`.

## Results

| Criterion | Evidence | Result |
|---|---|---|
| FR-001, FR-002: SemVer 2.0, tag `vX.Y.Z` na `main`, versão independente do Lima | `TestBuildReleaseRejectsInvalidVersion`, `.github/workflows/release.yml`, `docs/release.md` | Aprovado |
| FR-003–FR-005, SC-001: metadados em `--version` e **Help → About & Docs** | `TestCurrentDefaultsToDevelopmentMetadata`, `TestInjectedReleaseMetadataAndFormatCLI`, `TestHandleVersionFlag`, `TestHelpAboutShowsApplicationVersionMetadata` | Aprovado |
| FR-006–FR-008, FR-010, FR-012, SC-002: matriz, build local e Linux AMD64 AppImage | `TestPackageAndValidateAppImageContract`, execução real de `make package-appimage` e `make validate-appimage` | Aprovado |
| FR-011, FR-013–FR-015, SC-003: pipeline de release, changelog, SBOM, Cosign e proveniência | `TestExtractChangelog`, `.github/workflows/release.yml` | Aprovado (execução do workflow pendente da tag real no GitHub) |
| FR-009, FR-016, SC-004, SC-005: documentação e preservação de `~/.lima` | `CONTRIBUTING.md`, `docs/release.md`, `docs/user-guide.md`, `docs/architecture.md`, `docs/diagrams/*.mmd`, `README.md`, `CHANGELOG.md` | Aprovado |

## Not Verified

- Execução real do workflow `.github/workflows/release.yml` no GitHub Actions (ocorre no primeiro
  push de tag `v0.1.0` na `main`, quando Cosign OIDC e `actions/attest-build-provenance` terão o
  emissor OIDC do GitHub).
- Abertura gráfica do `.AppImage` em sessão desktop com **Shell** e **Console** reais (validada a
  extração/execução CLI sem FUSE e a estrutura do `AppDir`).

> Nota de encerramento de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): o workflow
> `.github/workflows/release.yml` foi executado no GitHub Actions para a tag `v0.1.0` (run
> `47661181654`, commit `e54500e`), com `golangci-lint` `0 issues`, e a `v0.1.0` foi publicada pelo
> pipeline, conforme a [036](../036-macos-support/validation.md) (T006). Não há registro, nesta spec ou
> na `036`, da verificação dos assets da `v0.1.0` com `sha256sum`, `cosign verify-blob` e
> `gh attestation verify`. A abertura gráfica do `.AppImage` em sessão desktop continua sem evidência
> registrada.
