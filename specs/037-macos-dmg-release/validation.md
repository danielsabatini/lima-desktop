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

## Pending

- Download do `.dmg` oficial pelo navegador em ambiente limpo e validação do Gatekeeper (T007). A
  documentação referencia o procedimento oficial da Apple sem afirmar que ele foi exercitado.
- Repetir o *dry-run* na `main` após a promoção (T020).
- Verificação dos dois instaladores e dos arquivos de verificação da primeira release publicada
  (T021).
