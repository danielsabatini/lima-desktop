# Research: Versioning, Packaging and Release Management

Verificações realizadas em 2026-12-05 no repositório (`Makefile`, `cmd/lima-desktop/main.go`,
`docs/architecture.md`, `internal/platform/`, `internal/ui/help_dialog.go`,
`scripts/desktop-integration.sh`, `internal/ui/assets/icon.svg`, `go.mod`) e no binário compilado
de `cmd/lima-desktop` em Linux AMD64 (`go build` + `ldd` + `file`).

## R1. Dynamic Library Dependencies on Linux AMD64 (`ldd` Evidence)

- **Finding**: O binário compilado com Go 1.27 e Fyne v2.8.3 (`ELF 64-bit LSB executable, x86-64`)
  liga dinamicamente apenas contra bibliotecas nativas do sistema gráfico e da `glibc`:
  `libc.so.6`, `libm.so.6`, `libGL.so.1`, `libGLdispatch.so.0`, `libGLX.so.0`,
  `libwayland-client.so.0`, `libffi.so.8`, `libX11.so.6`, `libxcb.so.1`, `libXau.so.6`,
  `libXdmcp.so.6`, `libbsd.so.0`, `libmd.so.0`. Todo o código Go, Fyne e GLFW é compilado
  estaticamente dentro do executável.
- **Decision**: Empacotar o AppImage **sem embutir bibliotecas compartilhadas do sistema** (nada em
  `usr/lib` e sem exportar `LD_LIBRARY_PATH` no `AppRun`), mantendo o `AppRun` enxuto
  (`exec "${APPDIR}/usr/bin/lima-desktop" "$@"`).
- **Rationale**: Bibliotecas de vídeo (`libGL`, `libGLX`), protocolo de janela (`libX11`,
  `libwayland-client`) e `libc` pertencem à lista de exclusão do AppImage e precisam vir do host.
  Sem `LD_LIBRARY_PATH` customizado, os processos externos lançados pelo Lima Desktop (`limactl`,
  terminal do host, `remote-viewer`) herdam o ambiente limpo do host sem risco de conflito de
  `glibc`/`libstdc++`.
- **Compatibility Policy (`glibc`, `FUSE`, Wayland/X11)**:
  - Compilar o artefato oficial em runner `ubuntu-22.04` (ou baseline LTS documentado com versão
    mínima de `glibc` explícita, verificada por `objdump`/`ldd` no CI).
  - **FUSE**: AppImage Type 2 usa FUSE2 (`libfuse2` / `libfuse2t64`); em sistemas sem FUSE,
    funciona nativamente com `--appimage-extract-and-run` (documentado e validado na pipeline).
  - **Wayland / X11**: Fyne v2.8.3 seleciona automaticamente Wayland ou X11 conforme a sessão do
    usuário, sem exigir configuração adicional.

## R2. Orchestration: GitHub Actions + Versioned Scripts vs. GoReleaser

- **Decision**: Adotar **GitHub Actions (`.github/workflows/release.yml`) + scripts POSIX
  versionados em `scripts/`** (`build-release.sh`, `package-appimage.sh`, `extract-changelog.sh`,
  `validate-appimage.sh`), sem introduzir GoReleaser.
- **Rationale**:
  1. Fyne exige `CGO_ENABLED=1`, impossibilitando cross-compilation Go pura; cada OS/arquitetura
     futuro precisará de seu próprio runner nativo.
  2. O GoReleaser gratuito não oferece consolidação nativa entre runners separados (*split/merge* é
     recurso pago/Pro) e também não empacota AppImage nativamente (dependeria dos mesmos scripts).
  3. Scripts pequenos e versionados funcionam igualmente no computador local (`make build`,
     `make package-appimage`) e no CI, sem dependências externas extras, mantendo o pipeline o mais
     simples possível (Princípio II e solicitação do mantenedor).
- **Alternatives considered**: GoReleaser Free (complexidade extra sem resolver CGO multi-runner ou
  AppImage); `fyne-cross` (depende de containers extras, não cobre assinatura/SBOM/proveniência e
  complica builds locais).

## R3. Version Metadata Injection and Exposure

- **Decision**: Criar o pacote `internal/buildinfo` (sem dependências externas) contendo
  `Version`, `Commit`, `BuildTime` (injetados via `-ldflags "-X lima-desktop/internal/buildinfo..."`),
  além de `GOOS` e `GOARCH` (`runtime.GOOS`, `runtime.GOARCH`). Valores padrão quando compilado sem
  `-ldflags`: `Version = "dev"`, `Commit = "unknown"`, `BuildTime = "unknown"`.
  - **CLI**: em `cmd/lima-desktop/main.go`, tratar `--version` (antes de `acquireInstance()`,
    abertura de log e Fyne), imprimindo os metadados em formato estruturado e saindo com código `0`.
  - **UI**: adicionar bloco **About Lima Desktop** em **Help → About & Docs**
    (`internal/ui/help_dialog.go`), mantendo a estética Flat Editorial da `033` e separando
    explicitamente a versão do aplicativo da versão do Lima no host.
- **Rationale**: Responder `--version` antes do lock de instância única permite validar o binário e
  o AppImage em ambiente headless (CI) e enquanto outra cópia do aplicativo estiver aberta.
- **Alternatives considered**: `runtime/debug.ReadBuildInfo()` sozinho (não traz a versão SemVer
  limpa sem `v` nem a data UTC padronizada quando o build ocorre com `-trimpath` ou fora de
  `go install`).

## R4. AppImage Packaging and Desktop Integration

- **Decision**: Usar o `appimagetool` oficial (`AppImage/appimagetool`) fixado por versão e
  checksum SHA-256 no script de empacotamento (`scripts/package-appimage.sh`). Estrutura do
  `AppDir`:
  - `AppRun` (`0755`, `exec "${APPDIR}/usr/bin/lima-desktop" "$@"`);
  - `usr/bin/lima-desktop` (binário compilado com `-trimpath` e `-ldflags "-s -w ..."`);
  - `lima-desktop.desktop` (com `Name=Lima Desktop`, `Exec=lima-desktop`, `Icon=lima-desktop`,
    `Categories=System;Utility;`, `Terminal=false`);
  - `lima-desktop.svg`, `.DirIcon` e `usr/share/icons/hicolor/scalable/apps/lima-desktop.svg`
    copiados de `internal/ui/assets/icon.svg`.
- **Serial Console Check (`os.Executable()`)**: Dentro de um AppImage montado via FUSE (ou
  extraído via `--appimage-extract-and-run`), `os.Executable()` resolve para o binário executável
  atual; o Linux mantém o ponto de montagem ativo enquanto o subprocesso do terminal usar o
  binário. A validação manual e automatizada cobre esse caminho.

## R5. Supply Chain Security (Free, Keyless, Auditable)

- **Decision**:
  - **Checksums**: `sha256sum` gerando `SHA256SUMS.txt` contendo o `.AppImage` e o SBOM.
  - **SBOM**: `anchore/sbom-action` (formato `spdx-json`) gerando
    `lima-desktop_X.Y.Z_linux_amd64.spdx.json`, fixado por commit SHA no workflow.
  - **Assinatura digital**: `sigstore/cosign-installer` (fixado) executando
    `cosign sign-blob --yes --bundle <arquivo>.sigstore.json` via OIDC *keyless* do GitHub Actions
    sobre o `.AppImage` e `SHA256SUMS.txt` (sem chaves privadas estáticas).
  - **Proveniência**: `actions/attest-build-provenance` (oficial do GitHub, fixado) gerando
    atestação SLSA vinculada ao repositório, workflow e commit.
  - **Permissões (menor privilégio)**: `permissions: {}` no nível do workflow e permissões mínimas
    por job (`contents: read` no job de validação/build; `contents: write`, `id-token: write`,
    `attestations: write` apenas no job final de assinatura e publicação).
- **Rationale**: Atende todos os requisitos de integridade, autenticidade, SBOM e proveniência com
  custo zero e zero credenciais estáticas para rotacionar.

## R6. Release Notes and Tag Validation

- **Decision**:
  - Validar que a tag segue estritamente `^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`
    (SemVer 2.0 sem sufixos de pré-release, conforme Out of Scope) e que o commit da tag é ancestral
    de `origin/main` (`git merge-base --is-ancestor`).
  - Verificar antes da publicação que ainda não existe GitHub Release para a tag (imutabilidade).
  - Extrair a seção `## [X.Y.Z]` de `CHANGELOG.md` via `scripts/extract-changelog.sh` (falhando se
    a seção não existir ou estiver vazia), acrescentando tabela de artefatos, requisitos de
    compatibilidade Linux e comandos de verificação (`sha256sum`, `cosign`, `gh attestation`).
- **Rationale**: Mantém `CHANGELOG.md` (Keep a Changelog 1.1, exigido pela constituição) como fonte
  única das notas humanas, sem gerar bumps nem notas inconsistentes automaticamente.

## R7. Local SonarQube vs. CI Pipeline

- **Decision**: Manter `make verify` (incluindo `make sonar` em `http://localhost:9000`) como gate
  local obrigatório antes das promoções `dev` → `stg` → `main` (documentado no guia de release). No
  GitHub Actions, executar `make check` sem Docker/SonarQube (`fmt-check`, `vet`, `vet-portable`,
  `lint`, `test`, `test-integration` e `vuln`).
- **Rationale**: Decisão explícita do mantenedor na Clarification; evita falhas no CI por tentar
  acessar `localhost:9000` e mantém o workflow simples.
