# Research: macOS DMG Release

Verificações realizadas em 2026-12-10 em um Mac Apple Silicon (macOS 27.2.1, `hdiutil` e `spctl` do
sistema), no `release.yml` e nos scripts do repositório, na documentação da ação de SBOM e em um teste do
Syft (em contêiner Linux) sobre um binário Mach-O arm64. O que **não** foi possível verificar daqui está
marcado como tal.

## R1. Baseline of the Release Pipeline

- **Finding**: O `release.yml` tem três jobs: `validate-and-package` (Linux), `validate-macos` (macOS
  Apple Silicon, só valida e empacota o `.app`, sem publicar) e `publish-release` (Linux, permissões
  `contents: write`, `id-token: write`, `attestations: write`). O job do Linux gera o AppImage, o SBOM, o
  `SHA256SUMS.txt` (AppImage e SBOM) e as notas; `publish-release` baixa o `release-bundle`, confere o
  checksum, assina com Cosign o AppImage e o `SHA256SUMS.txt`, atesta a proveniência
  (`subject-checksums: dist/SHA256SUMS.txt`) e publica com `gh release create`. O contrato atual prevê 5
  arquivos de produto, além dos dois `Source code` que o GitHub gera.
- **Decision**: Estender esse desenho em vez de substituí-lo: o macOS passa a **produzir** artefatos que o
  `publish-release` consome, e o `publish-release` continua sendo o único job que assina e publica.

## R2. Creating the DMG

- **Finding** (macOS 27.2.1): `hdiutil create -volname "Lima Desktop" -srcfolder <stage> -ov -format UDZO
  -fs HFS+ <arquivo>.dmg` gerou um volume de 13,8 MB a partir de uma pasta com `Lima Desktop.app` e um
  link simbólico `Applications -> /Applications`. **O comando imprime** `WARNING: 'hdiutil create -volname
  -format ...' is deprecated. Please use 'diskutil image create ...'`, mas funciona.
- **Decision**: Usar `hdiutil create` com formato `UDZO` (compressão) e sistema de arquivos `HFS+`, volume
  de nome fixo (`Lima Desktop`). Gerar a imagem temporária no mesmo sistema de arquivos do destino e
  substituir o `.dmg` final só após o sucesso de `hdiutil`. O empacotamento completo no `macos-15` ainda
  precisa ser conferido. A migração para `diskutil image` fica para quando o runner oferecer a ferramenta.
- **Not verified**: o `diskutil image` não foi testado e não se sabe se existe no `macos-15`; por isso não
  é a escolha agora.
- **Alternatives considered**: `create-dmg` (Homebrew) — rejeitado: ferramenta de terceiros sem
  necessidade, contra "somente recursos nativos" da `036`. Fundo personalizado e posição dos ícones —
  rejeitado: exigem AppleScript e Finder, frágeis em CI e sem requisito.

## R3. Validating the DMG

- **Finding** (macOS 27.2.1): `hdiutil attach <dmg> -readonly -nobrowse -noverify -noautoopen
  -mountpoint <dir>` montou o volume; dentro dele, `codesign --verify --deep --strict` aprovou o
  aplicativo (a cópia preserva a assinatura *ad-hoc*) e `--version` respondeu; `hdiutil detach` desmontou
  e `mount` não listou mais o ponto de montagem.
- **Decision**: O `validate-macos-dmg.sh` monta em um diretório temporário, somente leitura e com a
  verificação padrão de `hdiutil` ativa. Confere conteúdo, assinatura e versão e desmonta em uma `trap`
  de saída, com nova tentativa e `hdiutil detach -force` como último recurso, somente para a imagem
  montada por essa execução. Se a desmontagem falhar, a validação falha e preserva o ponto de montagem
  para diagnóstico.
- **Compatibility**: `validate-macos-app.sh` atualmente exige um nome que inclui versão e arquitetura.
  Acrescentar uma opção explícita para o nome fixo `Lima Desktop.app` que exige a versão esperada.
  As duas formas compartilham as verificações de estrutura, `Info.plist`, arquitetura, assinatura e
  `--version`. Conferir a versão por linha completa, para recusar versões que só compartilham o prefixo.
- **Risk (not verified on the runner)**: runners de CI às vezes recusam o `detach` com "recurso ocupado".
  A nova tentativa com espera é a defesa conhecida; o comportamento no `macos-15` só aparece na primeira
  execução do job.

## R4. What Gatekeeper Does with It

- **Finding** (macOS 27.2.1, `spctl --status`: `assessments enabled`): `spctl --assess` rejeitou o
  `.app` *ad-hoc* e o `.dmg` (`source=no usable signature`). Isso não comprova o fluxo gráfico nem a
  propagação da quarentena. A [Apple](https://support.apple.com/pt-br/102445) descreve a exceção
  individual em **Privacidade e Segurança** depois de tentar abrir o aplicativo.
- **Decision**: O responsável confirmou que a abertura gráfica será testada com o `.dmg` oficial
  baixado pelo navegador. O *dry-run* e os testes automatizados continuam antes da publicação.
  Confirmar a quarentena no `.dmg` e no `.app` copiado, o alerta real e o fluxo individual da Apple
  em um perfil sem aprovação prévia. Até lá, as notas referenciam a orientação oficial da Apple.
  Se a abertura falhar pelo procedimento suportado, registrar a limitação e corrigi-la em nova versão.
- **Alternatives considered**: download por CLI, gravação manual ou remoção do atributo de quarentena
  não reproduzem o fluxo do usuário; não servem de evidência nem de instrução de instalação.

## R5. Checksums Across Two Build Jobs

- **Finding**: O `SHA256SUMS.txt` atual é gerado no Linux. Para o `.dmg`, o macOS tem `shasum -a 256`,
  que gera linhas compatíveis com `sha256sum`; a versão local também aceita `-c --ignore-missing`.
- **Decision**: Cada job registra o checksum dos arquivos que produziu: o Linux do AppImage e do seu
  SBOM, o macOS do `.dmg` e do Mach-O interno, e o `sbom-macos` do SBOM do macOS. O `sbom-macos`
  verifica os arquivos baixados contra os checksums de origem e monta `SHA256SUMS.txt` com exatamente
  os quatro arquivos de produto cobertos, sem o Mach-O interno. O `publish-release` confere novamente
  o manifesto antes de assinar. O formato público não muda.

## R6. SBOM of the macOS Binary

- **Finding**: O Syft (usado pela ação `anchore/sbom-action` que o pipeline já fixa por hash) leu um
  binário Mach-O arm64 do Lima Desktop com `go.mod` e `go.sum` e gerou um SBOM SPDX 2.3 com 66 pacotes,
  incluindo `fyne.io/fyne/v2`, `golang.org/x/sys` e `golang.org/x/mod`. A documentação da ação **não**
  diz se ela roda em runner macOS (cita Linux e Windows).
- **Decision**: Gerar o SBOM do macOS em um job **Linux** próprio (`sbom-macos`, `contents: read`), a
  partir do executável do `.app` empacotado e dos `go.mod` e `go.sum` do mesmo commit, com a mesma ação
  já usada para o Linux. O job do macOS confirma que o executável transferido tem os mesmos bytes do
  executável dentro da imagem montada. A
  [ação fixada](https://github.com/anchore/sbom-action/blob/dfcb83b97731532d72be422cbc51ee64adb6fd56/action.yml)
  habilita upload de artefato e de release por padrão; ambos ficam explícitos como `false` nas duas
  chamadas, pois o workflow controla os uploads e o SBOM não pode ser anexado fora do job de publicação.
- **Alternatives considered**: rodar a ação no próprio runner macOS — rejeitado: não documentado; gerar o
  SBOM no `publish-release` — rejeitado: aumenta a superfície do job privilegiado (FR-008).

## R7. Moving Files Between Jobs

- **Finding**: O pipeline já passa o `release-bundle` entre jobs com `actions/upload-artifact` e
  `actions/download-artifact`, ambos fixados por hash.
- **Decision**: O job do macOS envia `macos-bundle` (`.dmg` e seu manifesto) e `macos-binary`
  (executável e seu manifesto, só para o SBOM). O `sbom-macos` reúne os arquivos verificados em um
  único `release-candidate` interno, também disponível no *dry-run*. Todos os uploads internos usam
  `if-no-files-found: error`, com validação individual dos caminhos necessários.
- **Decision**: O [`gh release create`](https://cli.github.com/manual/gh_release_create#immutable-releases)
  usa chamadas separadas de criação, upload e publicação. Tornar explícita a fronteira: enviar os oito
  arquivos por nome com `--draft --verify-tag`, conferir no GitHub a lista exata de assets com upload
  concluído e só então promover o rascunho. Um upload interrompido pode deixar um rascunho privado;
  uma nova execução recusa uma release ou rascunho existente para a tag e indica a pendência.
- **Repository setting**: Em 2026-12-10, `GET /repos/danielsabatini/lima-desktop/immutable-releases`
  retornou `enabled: false`. A configuração nativa do
  [GitHub](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/establish-provenance-and-integrity/prevent-release-changes)
  bloquearia alterações de tags e assets em releases futuras. O responsável decidiu manter o
  mesmo padrão já usado no Linux: preservar releases existentes pela política do projeto e pelo
  fluxo de publicação, sem exigir nem alterar essa configuração.

## R8. Dry Run Without Publishing

- **Finding**: O pipeline só dispara em `push` de tag `v*`; uma tag de teste que passasse criaria uma
  release pública sujeita à política de imutabilidade do projeto (`docs/release.md`).
- **Decision**: Acrescentar o gatilho `workflow_dispatch`: ele executa os jobs de validação e empacotamento
  das duas plataformas, o SBOM e a montagem e conferência do manifesto final. `publish-release` exige
  `push` de tag e sucesso dos jobs anteriores. A validação da tag, versão existente, ancestralidade
  na `main` e geração das notas valem só para `push`. No *dry-run*, a versão é `dev` e todos os jobs
  executados usam `contents: read`, sem OIDC nem atestação.
- **Compatibility**: `build-release.sh`, `package-appimage.sh`, `validate-appimage.sh` e os alvos do
  `Makefile` já aceitam `dev`; o validador espera essa mesma versão no nome e no `--version`. No `.app`,
  `Info.plist` usa `0.0.0` para `dev`, mas o nome externo e o binário usam `dev`, conforme a `036`.
  Os dois casos devem ser exercitados no runner; a compatibilidade do fluxo completo ainda não foi executada.
- **Risk**: um gatilho manual novo é superfície nova. Mitigação: sem permissão de escrita e sem segredos
  neste modo; só quem tem permissão de escrita no repositório pode disparar o `workflow_dispatch`.
- **Verified**: O [GitHub](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch)
  exige que o arquivo do workflow exista na branch padrão. O disparo via `gh workflow run --ref`
  foi aceito no próprio repositório oficial com a branch `037-macos-dmg-release`, mesmo quando
  a `main` ainda não declarava `workflow_dispatch`. O responsável optou por usar somente esse
  repositório. Repetir após a promoção, antes de criar a primeira tag com `.dmg`.

## R9. Local Tools and Tests

- **Decision**: `scripts/package-macos-dmg.sh` e `scripts/validate-macos-dmg.sh`, no mesmo estilo dos do
  `.app`, e os alvos `make package-macos-dmg` e `make validate-macos-dmg`. Os testes ficam em
  `internal/platform/release_scripts_darwin_test.go`, reaproveitando o programa de teste
  `testdata/fakeapp` (um executável Mach-O real e mínimo, necessário para `codesign`). Os casos recusados
  (nome, versão, ausência do `.app`, volume sem o atalho, assinatura quebrada, execução fora do macOS) têm
  teste próprio; um teste confere que nenhum volume fica montado. O teste de recusa fora do macOS é
  executado no Linux, sem fingir que um runner macOS é outro sistema.

## R10. Workflow Linting

- **Finding**: O repositório não valida a sintaxe do workflow; a `036` só conferiu o YAML com um parser.
- **Decision**: Validar o `release.yml` com um parser YAML e, se couber na pesquisa de dependências, com
  `actionlint` (imagem oficial `rhysd/actionlint`, usada apenas localmente e fixada por *digest*).
  Se não couber, o *dry-run* do R8 cobre o erro de sintaxe.

## R11. Pillar Conflicts

- **Security × Simplicity** (R6): um job Linux extra só para o SBOM do macOS é mais um job, mas mantém a
  ferramenta de terceiros fora do job com permissão de escrita; prevalece a segurança.
- **Security × Simplicity** (R8): o gatilho manual permite testar com permissão somente de leitura,
  sem criar uma tag nem tornar pública uma release de teste.
