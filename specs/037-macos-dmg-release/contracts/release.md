# Contract: Release Assets and Pipeline

Contrato do que a release publica e de como o pipeline chega lá. Decisões em
[research.md](../research.md). Estende o contrato da
[034](../../034-release-management/contracts/release.md); o que não está aqui não muda.

## Published Assets

Para a tag `vX.Y.Z` (a versão é a mesma em todos os nomes):

| Arquivo | Origem | Verificação |
|---|---|---|
| `lima-desktop_X.Y.Z_linux_amd64.AppImage` | job Linux | checksum, Cosign, proveniência |
| `lima-desktop_X.Y.Z_linux_amd64.AppImage.sigstore.json` | `publish-release` | `cosign verify-blob` |
| `lima-desktop_X.Y.Z_linux_amd64.spdx.json` | job Linux | checksum |
| `lima-desktop_X.Y.Z_darwin_arm64.dmg` | job macOS | checksum, Cosign, proveniência |
| `lima-desktop_X.Y.Z_darwin_arm64.dmg.sigstore.json` | `publish-release` | `cosign verify-blob` |
| `lima-desktop_X.Y.Z_darwin_arm64.spdx.json` | job `sbom-macos` | checksum |
| `SHA256SUMS.txt` | `publish-release` | `sha256sum --check` |
| `SHA256SUMS.txt.sigstore.json` | `publish-release` | `cosign verify-blob` |

- São 8 assets de produto a partir da primeira release com `.dmg`. Os dois links `Source code` são
  gerados pelo GitHub e não fazem parte da lista de assets enviados.
- `SHA256SUMS.txt` lista exatamente: o AppImage, o `.dmg` e os dois SBOMs, uma linha por arquivo.
- O executável usado só para gerar o SBOM do macOS (`macos-binary`) **não** é publicado.

## DMG Layout

| Item | Value |
|---|---|
| Volume | `Lima Desktop` (nome fixo) |
| Conteúdo | `Lima Desktop.app` e o link simbólico `Applications -> /Applications` |
| Formato | `UDZO`, sistema de arquivos `HFS+` |
| Aplicativo | o da [036](../../036-macos-support/contracts/macos.md): mesma versão, assinatura *ad-hoc* |
| Nome do arquivo | `lima-desktop_X.Y.Z_darwin_arm64.dmg` (ou `lima-desktop_dev_darwin_arm64.dmg` no modo manual e em builds locais sem versão) |

## Job Graph

```text
validate-and-package (Linux, contents: read) → release-bundle
  └─ validate-macos (macOS arm64, contents: read) → macos-bundle, macos-binary
       └─ sbom-macos (Linux, contents: read) → release-candidate
            └─ publish-release (Linux, contents: write, id-token: write, attestations: write)
```

- `validate-and-package` define `version` e `tag` (vazia no modo manual). O `release-bundle` contém
  AppImage, SBOM Linux e `SHA256SUMS.linux.txt`. As notas são incluídas somente na execução oficial.
  O `SHA256SUMS.txt` local do script do AppImage continua sendo usado na validação do AppImage.
- `validate-macos` monta e valida o `.dmg`, confere a identidade do executável usado para o SBOM com o
  executável montado e envia `macos-bundle` (`.dmg` e `SHA256SUMS.macos.txt`) e `macos-binary`
  (executável e checksum interno).
- `sbom-macos` depende dos dois builds. Confere o AppImage, o SBOM Linux, o `.dmg` e o executável
  interno contra seus manifestos de origem. Gera o SPDX do macOS e calcula seu checksum, junta as
  quatro linhas de produto em `SHA256SUMS.txt` e compara o manifesto com `sha256sum` executado
  sobre a lista exata de nomes esperados. Isso rejeita nomes inesperados, ausentes, duplicados
  ou hashes divergentes sem usar os nomes do manifesto como caminhos. Envia no `release-candidate`
  os quatro arquivos de produto, o manifesto final e, no fluxo oficial, as notas.
- `publish-release` depende dos três jobs; exige sucesso deles e `push` de tag. Confere novamente o
  manifesto contra os nomes e arquivos esperados, assina o AppImage, o `.dmg` e o `SHA256SUMS.txt` e
  atesta a proveniência (`subject-checksums: dist/SHA256SUMS.txt`). Qualquer falha até aqui impede
  a criação da release.

## Atomic Publication

AppImage e `.dmg` seguem a mesma [política de versionamento](../../../docs/release.md#versioning-policy):
tags e assets publicados são preservados, e correções usam outra versão. O workflow não depende
da configuração de imutabilidade nativa do GitHub.

1. Serializar as execuções oficiais por tag e recusar antecipadamente se já existir uma release ou
   rascunho para aquela tag.
2. Criar um rascunho com `gh release create --draft --verify-tag`, passando os oito caminhos pelo
   nome. Consultar o GitHub e exigir que a release siga como rascunho e tenha exatamente os oito
   nomes esperados, todos com estado `uploaded`.
3. Tornar pública com `gh release edit --draft=false`. Se o upload ou a conferência falhar, uma
   release parcial só pode existir como rascunho. Em caso de resposta incerta na promoção, consultar
   o estado no GitHub antes de tentar novamente. Releases e tags publicadas permanecem imutáveis.

## Triggers

| Trigger | Efeito |
|---|---|
| `push` de tag `v*` | Fluxo completo, com publicação |
| `workflow_dispatch` (manual) | **Modo de teste**: roda validação, empacotamento, SBOM e verificação do manifesto final das duas plataformas com a versão `dev`; `publish-release` é ignorado; nenhuma assinatura Cosign, atestação, release ou tag; permissões do repositório somente de leitura |

- A validação do formato da tag, da ancestralidade na `main`, da inexistência da release e do
  `CHANGELOG.md` vale só para `push`.

## Local Targets

| Target | Behavior |
|---|---|
| `make package-macos-dmg` | Gera o `.app` da mesma `VERSION` como pré-requisito e empacota o `.dmg` em `dist/`; falha fora do macOS arm64 |
| `make validate-macos-dmg` | Monta somente leitura, confere nome, conteúdo, assinatura e `--version`; só retorna sucesso depois de desmontar |

## Release Notes

As notas ganham: a linha do macOS na tabela de plataformas, a instalação (abrir o `.dmg` e arrastar para
**Applications**), o aviso do Gatekeeper **com o motivo** (aplicativo sem notarização) e os comandos de
verificação do `.dmg`. O texto do passo do usuário em **Ajustes do Sistema** deve ser verificado
antes da primeira publicação, com um download por navegador ([research.md](../research.md), R4).
