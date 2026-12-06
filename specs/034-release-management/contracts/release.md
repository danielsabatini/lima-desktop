# Release Contract: Versioning, Packaging and Release Management

## CLI Version Output (`--version`)

Executado com `lima-desktop --version` (ou `<artefato>.AppImage --version`):

- Não abre janela gráfica, não abre arquivo de log e não consulta nem bloqueia o canal de instância
  única.
- Código de saída: `0`.
- Formato em `stdout`:

```text
Lima Desktop 0.1.0
Commit: 97008f2
Built: 2026-12-05T18:00:00Z
Platform: linux/amd64
```

Em builds locais sem `-ldflags`:

```text
Lima Desktop dev
Commit: unknown
Built: unknown
Platform: linux/amd64
```

## GUI Version Metadata (**Help → About & Docs**)

Bloco **About Lima Desktop** (caixa suave `modalTintedBox`, seguindo a `033`):

- `Version`: `0.1.0` (ou `dev`)
- `Commit`: `<commit>` (ou `unknown`)
- `Built (UTC)`: `<RFC3339 UTC>` (ou `unknown`)
- `Platform`: `<GOOS>/<GOARCH>`

A versão do Lima instalado no host continua exclusivamente no rodapé da **Activity** e nunca é
misturada ao bloco **About Lima Desktop**.

## Artifact Naming Convention

```text
lima-desktop_<X.Y.Z>_<OS>_<ARCH>.<EXT>
```

| Platform | Architecture | Filename Example | Status |
|---|---|---|---|
| `linux` | `amd64` | `lima-desktop_0.1.0_linux_amd64.AppImage` | Active (034) |
| `linux` | `arm64` | `lima-desktop_0.1.0_linux_arm64.AppImage` | Reserved |
| `darwin` | `amd64` | `lima-desktop_0.1.0_darwin_amd64.dmg` | Reserved |
| `darwin` | `arm64` | `lima-desktop_0.1.0_darwin_arm64.dmg` | Reserved |
| `darwin` | `universal` | `lima-desktop_0.1.0_darwin_universal.dmg` | Reserved |
| `windows` | `amd64` | `lima-desktop_0.1.0_windows_amd64.msix` | Reserved |
| `windows` | `arm64` | `lima-desktop_0.1.0_windows_arm64.msix` | Reserved |

## Release Bundle (GitHub Releases for `vX.Y.Z`)

Arquivos publicados atomicamente após aprovação de todas as etapas:

| File | Purpose |
|---|---|
| `lima-desktop_X.Y.Z_linux_amd64.AppImage` | Executável empacotado Linux AMD64 |
| `lima-desktop_X.Y.Z_linux_amd64.AppImage.sigstore.json` | Bundle de assinatura Cosign (*keyless* OIDC) |
| `lima-desktop_X.Y.Z_linux_amd64.spdx.json` | SBOM em formato SPDX JSON |
| `SHA256SUMS.txt` | Checksums SHA-256 do AppImage e do SBOM |
| `SHA256SUMS.txt.sigstore.json` | Bundle de assinatura Cosign de `SHA256SUMS.txt` |
| GitHub Build Provenance Attestation | Atestação SLSA vinculada ao commit e workflow |

## Pipeline Blocking Gates (`.github/workflows/release.yml`)

1. **Tag & Branch Gate:** tag corresponde a `^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`,
   commit pertence a `origin/main`, release `vX.Y.Z` ainda não existe, seção `## [X.Y.Z]` existe e
   não está vazia em `CHANGELOG.md`.
2. **Quality & Security Gate:** `make check` (`fmt-check`, `vet`, `vet-portable`, `lint`, `test`,
   `test-integration`, `vuln`).
3. **Build, Package & Validate Gate:** `scripts/build-release.sh` → `scripts/package-appimage.sh` →
   `scripts/validate-appimage.sh` (integridade, arquitetura x86-64, `--version` via extração sem
   FUSE, presença de `.desktop`/ícone, verificação de `SHA256SUMS.txt`).
4. **Supply Chain & Publish Gate:** geração do SBOM SPDX, `SHA256SUMS.txt`, assinatura Cosign
   *keyless*, atestação de proveniência e publicação final da GitHub Release com as release notes.
