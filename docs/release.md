# Release Management and Packaging

Guia operacional para versionamento, build local, empacotamento Linux AppImage, validação,
segurança da cadeia de distribuição e publicação de releases oficiais do **Lima Desktop**.

## Versioning Policy

- O projeto adota exclusivamente **Semantic Versioning 2.0.0** (`MAJOR.MINOR.PATCH`, representado
  por `X.Y.Z`).
- **MAJOR**: alterações incompatíveis com versões anteriores.
- **MINOR**: novas funcionalidades compatíveis com versões anteriores.
- **PATCH**: correções de defeitos e melhorias compatíveis sem novas funcionalidades públicas.
- A versão do Lima Desktop é independente da versão do Lima instalado no computador.
- A versão é **única para todas as plataformas**: o AppImage do Linux e o `.app` do macOS usam o mesmo
  `X.Y.Z` da tag, passado como `VERSION` aos scripts de empacotamento. Uma plataforma pode ser
  publicada depois das outras, mas nunca com outro número.
- A tag Git `vX.Y.Z` na branch `main` é a única fonte autoritativa da versão de uma release
  oficial. Não existe arquivo `VERSION` paralelo no repositório.
- O incremento de versão é sempre uma decisão explícita do mantenedor, registrada previamente em
  [`CHANGELOG.md`](../CHANGELOG.md) antes da promoção para a `main`.
- Releases publicadas são **imutáveis**: nunca mova uma tag publicada nem substitua artefatos.
  Qualquer correção posterior gera uma nova versão (por exemplo, `v0.1.1`).

## Version Metadata

A aplicação incorpora os seguintes metadados em tempo de build (`internal/buildinfo`):

- Versão semântica (`Version`, padrão `dev` em builds sem `-ldflags`);
- Commit Git (`Commit`, padrão `unknown`);
- Data e hora do build em UTC no formato RFC 3339 (`BuildTime`, padrão `unknown`);
- Sistema operacional e arquitetura de destino (`GOOS`/`GOARCH`).

Formas de consulta disponíveis ao usuário:

- **CLI:** `lima-desktop --version` (executa antes do lock de instância única, sem abrir a
  interface gráfica e sem gerar arquivos de log).
- **Interface gráfica:** **Help → About & Docs**, no bloco **About Lima Desktop**, separado da
  versão do Lima no host exibida no rodapé da **Activity**.

## Platform Support Matrix and Artifact Naming

Convenção oficial de nomes: `lima-desktop_X.Y.Z_OS_ARCH.EXT`.

| Platform | Architecture | Target Format | Artifact Name | Status |
|---|---|---|---|---|
| Linux | AMD64 (`linux/amd64`) | AppImage | `lima-desktop_X.Y.Z_linux_amd64.AppImage` | Publicado (`034`) |
| Linux | ARM64 (`linux/arm64`) | AppImage | `lima-desktop_X.Y.Z_linux_arm64.AppImage` | Reservado (aguarda validação própria) |
| macOS | ARM64 (`darwin/arm64`) | Aplicativo (`.app`) | `lima-desktop_X.Y.Z_darwin_arm64.app` | Gerado e validado localmente (`036`); **não publicado** |
| macOS | AMD64 | — | — | Fora do escopo (o macOS 27 só roda em Apple Silicon) |
| Windows | AMD64 / ARM64 | MSIX (ou alternativa assinada) | `lima-desktop_X.Y.Z_windows_<arch>.msix` | Reservado (aguarda validação própria) |

Conforme o Princípio VII da constituição, artefatos só passam a ser publicados após validação
completa na plataforma em especificação própria.

## Linux AMD64 AppImage Compatibility

O binário Linux AMD64 é compilado com `CGO_ENABLED=1` e liga dinamicamente apenas contra
bibliotecas de base do sistema (`glibc`, OpenGL/GLVND, X11 e Wayland). O AppImage **não embute**
bibliotecas do sistema nem define `LD_LIBRARY_PATH`, preservando o ambiente limpo ao executar
`limactl`, o terminal do sistema, `remote-viewer` e o console serial (`--serial-console`).

- **Baseline `glibc`:** builds oficiais são compilados em `ubuntu-22.04` (`glibc >= 2.35`).
- **Display server:** compatível com Wayland e X11.
- **FUSE:** utiliza AppImage Type 2; em sistemas sem `libfuse2` / FUSE disponível, execute com:
  ```sh
  ./lima-desktop_X.Y.Z_linux_amd64.AppImage --appimage-extract-and-run
  ```
- **Empacotador fixado:** `AppImage/appimagetool` versão `1.9.1`, verificado por SHA-256 em
  `scripts/package-appimage.sh` e armazenado em `bin/tools/`.

## macOS Application Bundle (Local)

No macOS em Apple Silicon, o `.app` é gerado e conferido somente com ferramentas do sistema, sem
credenciais:

```sh
VERSION=0.2.0 make package-macos-app validate-macos-app
```

- `scripts/package-macos-app.sh` monta `dist/lima-desktop_X.Y.Z_darwin_arm64.app` (`Info.plist`,
  `LSMinimumSystemVersion` `13.5`, ícone `.icns` renderizado de `internal/ui/assets/icon.svg` com
  `swift`, `sips` e `iconutil`) e aplica a assinatura *ad-hoc* (`codesign --sign -`), que o Apple
  Silicon exige para executar código.
- `scripts/validate-macos-app.sh` confere nome, estrutura, `Info.plist`, arquitetura, ícone, assinatura
  e a saída de `--version`.
- **Não há notarização nem publicação:** o `.app` é para uso local. O job `validate-macos` do
  `release.yml` roda os quality gates e gera e valida o `.app` em um runner `macos-15`, e o
  `publish-release` só prossegue se ele passar; nenhum artefato do macOS é anexado à release. Publicar
  para o macOS (assinatura Developer ID e notarização) exige uma especificação própria.

## Local Build and Validation

Builds locais funcionam sem credenciais de assinatura ou acesso ao GitHub:

```sh
# 1. Compilar binário local (padrão VERSION=dev)
make build
./dist/lima-desktop --version

# 2. Simular versão de release e gerar AppImage + SHA256SUMS.txt
VERSION=0.2.0 make package-appimage

# 3. Validar integridade, arquitetura, AppDir e --version sem FUSE
VERSION=0.2.0 make validate-appimage
```

Todos os artefatos locais são gravados em `dist/` (ignorado pelo Git) sem alterar arquivos
versionados.

## Official Release Procedure

Visão geral do fluxo de promoção e publicação (fonte em
[`diagrams/release-pipeline.mmd`](diagrams/release-pipeline.mmd)):

```mermaid
flowchart LR
    Dev["dev<br/>(integration)"] --> Verify["Local Gate<br/>make verify + SonarQube PASSED"]
    Verify --> Stg["stg<br/>(staging)"]
    Stg --> Main["main<br/>(production)"]
    Main -->|explicit tag vX.Y.Z| Gate1["Tag &amp; Branch Gate<br/>SemVer, origin/main, immutable, CHANGELOG"]
    Gate1 --> Gate2["Quality &amp; Security Gate<br/>make check (tests, vet, lint, vuln)"]
    Gate2 --> Build["Build &amp; Package<br/>build-release.sh + AppImage (linux/amd64)"]
    Build --> Val["Artifact Validation<br/>validate-appimage.sh (--version, extract, SHA-256)"]
    Val --> Supply["Supply Chain<br/>SBOM (SPDX) + Cosign keyless + SLSA Provenance"]
    Supply --> Publish["Atomic GitHub Release<br/>AppImage, checksums, signatures, SBOM, notes"]
```

Execute exatamente nesta ordem:

1. **Preparar a release na `dev`:**
   - Renomeie a seção `[Unreleased]` em [`CHANGELOG.md`](../CHANGELOG.md) para `## [X.Y.Z] - YYYY-MM-DD`
     (mantendo uma nova seção `## [Unreleased]` vazia acima para as próximas entregas).
   - Confira se não há referências a capacidades inexistentes na documentação.
2. **Validar o quality gate completo localmente:**
   ```sh
   export SONAR_HOST_URL=http://localhost:9000
   export SONAR_TOKEN=<seu-token-local>
   make verify
   ```
   A release só pode avançar com `make verify` aprovado e SonarQube `PASSED`.
3. **Promover `dev` → `stg` → `main`:**
   ```sh
   git switch stg && git merge --no-ff -m "chore(repo): promote dev to stg" dev && git push origin stg
   git switch main && git merge --no-ff -m "chore(repo): promote stg to main" stg && git push origin main
   ```
   Nunca pule etapas nem faça commits diretos em `stg` ou `main`.
4. **Criar e enviar a tag oficial na `main`:**
   ```sh
   git tag -a vX.Y.Z -m "Release vX.Y.Z"
   git push origin vX.Y.Z
   ```
5. **Acompanhar o workflow `.github/workflows/release.yml`:**
   - Job `validate-and-package` (`contents: read`): valida formato SemVer `vX.Y.Z`, confirma que o
     commit pertence a `origin/main`, garante que a release ainda não existe, extrai as notas de
     `CHANGELOG.md`, executa `make check`, compila e empacota o AppImage, executa
     `validate-appimage.sh`, gera o SBOM SPDX (`anchore/sbom-action`) e `SHA256SUMS.txt`.
   - Job `publish-release` (`contents: write`, `id-token: write`, `attestations: write`): assina
     `.AppImage` e `SHA256SUMS.txt` via Sigstore Cosign *keyless* (OIDC), gera atestação de
     proveniência (`actions/attest-build-provenance`) e publica a GitHub Release atomicamente.
6. **Validar a release publicada:**
   Baixar os arquivos da GitHub Release e executar a verificação descrita na próxima seção, além de
   abrir o AppImage em sessão gráfica real.

## Verifying Published Artifacts

Usuários e mantenedores devem verificar integridade, assinatura e proveniência após baixar os
arquivos da release:

```sh
# Checksum SHA-256
sha256sum --check --ignore-missing SHA256SUMS.txt

# Assinatura digital Cosign (keyless via OIDC do GitHub Actions)
cosign verify-blob \
  --bundle lima-desktop_X.Y.Z_linux_amd64.AppImage.sigstore.json \
  --certificate-identity-regexp "^https://github.com/danielsabatini/lima-desktop/" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
  lima-desktop_X.Y.Z_linux_amd64.AppImage

# Proveniência de build (SLSA via GitHub CLI)
gh attestation verify lima-desktop_X.Y.Z_linux_amd64.AppImage --repo danielsabatini/lima-desktop
```

## Installation, Upgrade and Removal Safety

- O AppImage não requer instalação privilegiada nem altera `~/.lima` (ou `$LIMA_HOME`).
- **Atualização:** substitua o arquivo `.AppImage` por uma versão mais nova após encerrar a janela
  do Lima Desktop. VMs em execução continuam rodando no Lima.
- **Remoção:** apague o arquivo `.AppImage` (e, se tiver usado `make install-icon`, execute
  `make uninstall-icon`). Instâncias, discos e redes do Lima permanecem intactos.

## Failure Handling During Release

- **Falha antes da publicação (`validate-and-package` ou assinatura):** nenhuma GitHub Release é
  criada. Corrija o problema seguindo `dev` → `stg` → `main` ou ajuste o workflow/ambiente. Se a
  tag ainda não foi publicada em uma release oficial, ela pode ser removida e recriada somente após
  correção na `main`; nunca reutilize uma tag que já teve artefatos publicados.
- **Falha detectada após publicação da release:** mantenha a release publicada imutável (ou marque-a
  como inadequada nas notas), corrija o defeito em uma nova entrega na `dev` e publique uma nova
  versão PATCH (`vX.Y.(Z+1)`).
