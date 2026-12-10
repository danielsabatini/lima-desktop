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

## Pending

- Download pelo navegador em ambiente limpo e validação gráfica do Gatekeeper (T007). A
  documentação referencia o procedimento oficial da Apple sem afirmar que ele foi exercitado.
- Execução real do modo manual no GitHub em ambiente de teste (T019), e no repositório oficial
  após promoção (T020). Os testes locais não usaram os runners nem publicaram um rascunho real.
- Confirmação da proteção de releases antes da primeira tag com `.dmg` e verificação dos dois
  instaladores publicados (T020 e T021).
