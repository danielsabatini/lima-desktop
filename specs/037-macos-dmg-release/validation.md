# Validation: macOS DMG Release

**Date**: 2026-12-10 | **Branch**: `037-macos-dmg-release`

## Baseline

O [pipeline da `v0.2.0`](https://github.com/danielsabatini/lima-desktop/actions/runs/48583607976)
aprovou `make check` no Linux AMD64 e no macOS ARM64, com Lima `2.0.0` e `2.3.0`. Antes desta
implementação, a branch da `037` e a tag tinham os mesmos `cmd/`, `internal/`, `scripts/`,
`Makefile`, workflow de release e dependências Go.

## Local Packaging

Em macOS 27.2.1 no Apple Silicon, com Go 1.27.5, foram geradas e validadas duas imagens:

| Command | Result |
|---|---|
| `make package-macos-dmg validate-macos-dmg VERSION=dev` | `dist/lima-desktop_dev_darwin_arm64.dmg` |
| `make package-macos-dmg validate-macos-dmg VERSION=0.0.0` | `dist/lima-desktop_0.0.0_darwin_arm64.dmg` |
| `make package-macos-dmg validate-macos-dmg VERSION=0.3.0` | `dist/lima-desktop_0.3.0_darwin_arm64.dmg` (candidato local) |
| `go test -race -count=1 -run 'Test(PackageAndValidateMacOS\|PackageMacOS\|ValidateMacOS)' ./internal/platform` | Aprovado: versões numérica e `dev`, casos inválidos e desmontagem |

Os validadores confirmaram o volume somente leitura, a assinatura *ad-hoc*, o atalho
`Applications -> /Applications`, a versão do `.app` e a desmontagem. `hdiutil` emitiu avisos de
depreciação para criar, montar e desmontar, sem impedir o fluxo.

## Workflow and Quality Checks

- `make verify` no macOS: aprovado, inclusive o SonarQube `PASSED` e os testes de integração com
  Lima `2.0.0` e `2.3.0`. O scanner reportou limitações de *blame* nos arquivos de teste alterados
  e de análise de texto para arquivos não rastreados ou modificados.
- `make check` no Linux AMD64 em contêiner emulado: aprovado, com integração no Lima `2.0.0` e
  `2.3.0`, recusa dos scripts do macOS, regressão do AppImage `dev` com fixture e publicação
  simulada com `gh`. A primeira execução não incluía as fixtures visuais da `002`; a execução
  completa incluiu esses arquivos.
- Teste adicional de `make package-appimage validate-appimage VERSION=dev` no mesmo contêiner:
  a compilação passou e o `appimagetool` baixado passou pelo checksum, mas o sistema recusou
  executar o empacotador (`Exec format error`). O AppImage oficial da `v0.2.0` também foi
  recusado com o mesmo erro nesse contêiner. O pacote real em `dev` fica para confirmação
  no runner Linux do GitHub.
- `actionlint` 1.7.12 aprovou o workflow. Fixtures locais executaram as etapas Bash do modo
  `dev`, da montagem do candidato e da verificação do manifesto. Manifestos com entradas
  faltantes, duplicadas, extras ou divergentes e arquivos ausentes foram recusados.
- O GitHub aceitou o [disparo manual](https://github.com/danielsabatini/lima-desktop/actions/runs/48601443594)
  no repositório oficial, a partir da branch `037-macos-dmg-release` (`9257fff`), antes da
  integração. O job do Linux passou (`8m52s`), incluindo empacotamento e SBOM em `dev`; o job
  `Validate and Package (macos/arm64)` falhou na fila após `15m1s` sem conseguir um runner
  `macos-15` disponível (`The job was not acquired by Runner of type hosted even after multiple attempts`),
  impedindo `sbom-macos` e `publish-release` (ambos ignorados, zero arquivos publicados).
- Correção adicional fora do escopo funcional da `037` (necessária à corretude da UI):
  `disk_dialog.go` e `network_dialog.go` passavam `&d.*.Button` em vez do `*keyButton` como
  `opener`, causando `Failed to focus object which is not part of the canvas’ content, menu or overlays.`
  ao fechar os sub-diálogos. Corrigido com testes de regressão em `disk_test.go` e
  `network_test.go`.
- Após a correção (`bc00b0b`), `make verify` (macOS + SonarQube `PASSED`) e `make check` completo
  em Linux AMD64 (contêiner emulado, com integração Lima `2.0.0` e `2.3.0`) foram aprovados.
- Segundo [dry-run `48607745440`](https://github.com/danielsabatini/lima-desktop/actions/runs/48607745440)
  na branch `037-macos-dmg-release` (`bc00b0b`): `Validate, Build and Package (linux/amd64)` (`3m20s`),
  `Validate and Package (macos/arm64)` (`6m32s`) e `Generate macOS SBOM and Verify Release Candidate`
  (`31s`) foram aprovados; `Sign, Attest and Publish GitHub Release` foi ignorado, sem criar tag nem
  release. O artefato `release-candidate` baixado trouxe `AppImage`, `.dmg`, os dois SBOMs (`SPDX-2.3`,
  66 pacotes no macOS) e `SHA256SUMS.txt` aprovado em `shasum -a 256 -c --strict`; o `.dmg` gerado no
  `macos-15` passou em `scripts/validate-macos-dmg.sh`.
- O responsável confirmou o mesmo padrão da `v0.2.0` do Linux: preservar as releases existentes
  e manter a configuração do GitHub de imutabilidade nativa como está.
- O responsável confirmou `v0.3.0` como versão única para os dois instaladores.
- Em macOS 27.2.1, `spctl --assess --type execute` rejeitou o `.app` local com assinatura
  *ad-hoc*. O DMG foi servido em loopback e o SHA-256 da resposta coincidiu com o arquivo em
  `dist/`. O responsável abriu o candidato no Mac e confirmou por captura de tela que
  **Help → About & Docs** mostra `Version: dev` e `darwin/arm64`. A imagem montada e a cópia em
  `/Applications` não tinham o atributo `com.apple.quarantine`, então a abertura não comprova o
  procedimento de autorização individual do Gatekeeper.
- O responsável optou por usar `go run` no desenvolvimento e validar graficamente a instalação
  com o `.dmg` oficial. A checagem do Gatekeeper foi movida para depois da publicação, mantendo
  os testes automatizados e o *dry-run* antes da tag.
- **Dry-run na `main` (T020)**: [run `48612561485`](https://github.com/danielsabatini/lima-desktop/actions/runs/48612561485)
  aprovado no commit `62d2aa4` (`linux/amd64` em `13m13s`, `macos/arm64` em `12m41s`, `sbom-macos`
  em `16s`), com `publish-release` ignorado e sem criar tag nem release.
- **Release oficial `v0.3.0` (T021)**: publicada em
  [`https://github.com/danielsabatini/lima-desktop/releases/tag/v0.3.0`](https://github.com/danielsabatini/lima-desktop/releases/tag/v0.3.0)
  pelo [run `48617974300`](https://github.com/danielsabatini/lima-desktop/actions/runs/48617974300)
  (`linux/amd64` `3m15s`, `macos/arm64` `10m49s`, `sbom-macos` `15s`, `publish-release` `23s`).
  - Assets publicados (8, todos `uploaded`, `isDraft: false`):
    `lima-desktop_0.3.0_linux_amd64.AppImage`,
    `lima-desktop_0.3.0_linux_amd64.AppImage.sigstore.json`,
    `lima-desktop_0.3.0_linux_amd64.spdx.json`,
    `lima-desktop_0.3.0_darwin_arm64.dmg`,
    `lima-desktop_0.3.0_darwin_arm64.dmg.sigstore.json`,
    `lima-desktop_0.3.0_darwin_arm64.spdx.json`,
    `SHA256SUMS.txt`,
    `SHA256SUMS.txt.sigstore.json`.
  - Verificações locais sobre os arquivos baixados: `shasum -a 256 -c --strict SHA256SUMS.txt` (`OK`
    nos 4 arquivos), `cosign verify-blob` (`Verified OK` no AppImage, `.dmg` e `SHA256SUMS.txt`),
    `gh attestation verify` (`1` atestação verificada para os 4 sujeitos em `refs/tags/v0.3.0`),
    `scripts/validate-macos-dmg.sh` aprovado no `.dmg` `0.3.0` e rejeição de cópia adulterada do `.dmg`
    nos três comandos (`shasum`, `cosign verify-blob` e `gh attestation verify`).
- **Abertura gráfica da `v0.3.0` (parcial de T007)**: o responsável instalou e abriu o
  `lima-desktop_0.3.0_darwin_arm64.dmg` no macOS 27.2.1 e enviou captura confirmando
  **Help → About & Docs** (`Version: 0.3.0`, `Commit: 62d2aa4862e6555a1c140e228db8746aff769fb8`,
  `Built (UTC): 2026-12-10T18:49:05Z`, `Platform: darwin/arm64`) e a instância existente
  `smarkee-dev-1` preservada em `~/.lima`. `xattr -p com.apple.quarantine` retornou ausente tanto em
  `~/Downloads/lima-desktop_0.3.0_darwin_arm64.dmg` quanto em `/Applications/Lima Desktop.app`,
  portanto o alerta gráfico de quarentena do Gatekeeper ainda não foi observado em um download
  quarentenado.
- Documentação pós-release atualizada em `README.md`, `SECURITY.md`, `docs/release.md` e
  `docs/user-guide.md` sem afirmar assinatura Developer ID ou notarização (T017).

## Success Criteria

Seção acrescentada em 2026-12-11 ([038](../038-docs-consistency-review/spec.md)), somente com a
evidência já registrada acima.

| Criterion | Status | Evidence |
|---|---|---|
| SC-001 (Mac novo chega à janela principal em até 5 minutos, com a liberação do Gatekeeper) | Atendido (declaração do responsável, 2026-12-11) | O responsável informou que a checagem do Gatekeeper com o `.dmg` oficial da `v0.3.0` passou, seguindo só a documentação, com a janela principal em até 5 minutos. O atributo `com.apple.quarantine` no arquivo baixado, o caminho gráfico usado e o tempo exato não foram registrados |
| SC-002 (AppImage e `.dmg` com o mesmo `X.Y.Z`) | Atendido na `v0.3.0` | Release `v0.3.0` com `lima-desktop_0.3.0_linux_amd64.AppImage` e `lima-desktop_0.3.0_darwin_arm64.dmg` ([run `48617974300`](https://github.com/danielsabatini/lima-desktop/actions/runs/48617974300)) |
| SC-003 (três verificações passam no `.dmg` e falham no adulterado) | Atendido | `shasum -a 256 -c --strict` (equivalente ao `sha256sum --check`), `cosign verify-blob` e `gh attestation verify` aprovados nos arquivos da `v0.3.0` e recusados na cópia adulterada do `.dmg` |
| SC-004 (falha no macOS resulta em zero arquivos publicados) | Atendido, com ressalva | [Run `48601443594`](https://github.com/danielsabatini/lima-desktop/actions/runs/48601443594): o job do macOS falhou (sem runner `macos-15`) e `publish-release` foi ignorado, com zero arquivos publicados. A falha foi de fila do runner, não de empacotamento; a recusa de publicação com conjunto incompleto também é coberta pelos testes com `gh` simulado (T009) |
| SC-005 (nenhum volume montado após a validação) | Atendido | Validadores e testes de `internal/platform` confirmam a desmontagem após sucesso e após falha ([Local Packaging](#local-packaging)) |
| SC-006 (documentação não afirma assinatura ou notarização da Apple) | Atendido | Documentação pós-release atualizada sem afirmar Developer ID ou notarização (T017) |
| SC-007 (`make verify` com SonarQube `PASSED` e execução de teste sem release nem tag) | Atendido | `make verify` com SonarQube `PASSED`; *dry-runs* [`48607745440`](https://github.com/danielsabatini/lima-desktop/actions/runs/48607745440) e [`48612561485`](https://github.com/danielsabatini/lima-desktop/actions/runs/48612561485) sem criar tag nem release |

## Pending

- Nenhuma pendência de T007. Em 2026-12-11, o responsável informou a conclusão da checagem do
  Gatekeeper (T007; FR-009; SC-001). Ficam **não registrados**: o resultado de `xattr -p
  com.apple.quarantine` no download que passou na checagem, o caminho gráfico de liberação e o tempo
  exato. A abertura anterior da `v0.3.0` no macOS 27.2.1 (sem atributo de quarentena) permanece
  registrada acima como evidência parcial.
