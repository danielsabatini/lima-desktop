# Quickstart: macOS DMG Release

Roteiro de validação do [contrato de release](contracts/release.md). Os cenários 1 a 4 antecedem
a primeira release com `.dmg`; o cenário 5 valida a distribuição pública.

## Prerequisites

- Mac Apple Silicon com os pré-requisitos do [`CONTRIBUTING.md`](../../CONTRIBUTING.md).
- `gh` autenticado, com acesso de escrita ao repositório usado para disparar o *dry-run*. A abertura
  gráfica deve usar um ambiente Apple Silicon sem autorização prévia desse aplicativo no Gatekeeper.

## 1. Build and Validate the DMG Locally (US2, FR-001 a FR-003)

```sh
VERSION=0.0.0 make package-macos-dmg validate-macos-dmg
VERSION=dev make package-macos-dmg validate-macos-dmg
```

Esperado: `dist/lima-desktop_0.0.0_darwin_arm64.dmg` e `dist/lima-desktop_dev_darwin_arm64.dmg`.
A validação monta cada volume somente leitura, confere conteúdo, assinatura e `--version`, e
confirma que o ponto de montagem foi removido (SC-005).

## 2. Refused Inputs (FR-004, FR-012, FR-013)

No Mac, `make test` comprova que entradas inválidas, `.app` ausente, volume sem o atalho e assinatura
quebrada são recusados sem deixar a imagem montada. No Linux AMD64, `make test` cobre a recusa fora da
plataforma, a regressão de empacotamento AppImage em `dev` e a publicação simulada: falha de upload,
rascunho ou release existente, e assets faltantes, extras ou com upload incompleto impedem a promoção.

## 3. Verify Gatekeeper Before the First Release (US1, FR-009, SC-001)

1. Servir o `.dmg` de teste diretamente de uma origem controlada, por exemplo um servidor HTTP
   temporário em loopback que sirva apenas o diretório do candidato. Baixar pelo navegador, conferir
   seu SHA-256 contra o do candidato e verificar se o navegador adicionou `com.apple.quarantine`.
   Se o download nessa origem não ficar em quarentena, repetir com uma origem de teste que o
   navegador marque; esse caso não valida o fluxo.
2. No Finder, abrir o `.dmg`, instalar em **Applications** e confirmar o comportamento de
   quarentena na cópia. Na primeira abertura, registrar o alerta e a autorização individual
   prevista pela [Apple](https://support.apple.com/pt-br/102445), se disponível. Depois de abrir a
   janela principal, conferir a versão e repetir seguindo somente as instruções preparadas, em um
   ambiente sem aprovação anterior. Não alterar a política global do Gatekeeper.
3. Registrar em `validation.md` a versão do macOS, o fluxo e o tempo até a janela principal. Usar
   a evidência para preparar a documentação e as notas antes da primeira tag. Se o aplicativo não
   abrir pelo procedimento suportado, a release fica pendente.

## 4. Pipeline Dry Run (US2, FR-015, SC-004, SC-007)

Usar o fork de teste com o gatilho manual na branch padrão antes da integração. Depois da promoção,
repetir no repositório oficial antes da tag.

```sh
gh workflow run release.yml --repo <owner/repo> --ref <branch>
gh run list --repo <owner/repo> --workflow release.yml --event workflow_dispatch
gh run watch <run-id> --repo <owner/repo> --exit-status
```

Esperado: os jobs de validação, empacotamento, SBOM e conferência concluem. O `release-candidate`
interno tem os instaladores e os SBOMs `dev` e um `SHA256SUMS.txt` válido para os quatro arquivos.
`publish-release` é ignorado e nenhum job gera assinatura Cosign ou atestação. Comparar tags e
releases no mesmo repositório antes e depois, inclusive rascunhos visíveis ao mantenedor.

No fork, repetir com uma falha forçada no empacotamento do macOS em uma branch de teste: o job
de montagem do candidato não roda e nenhuma release é criada. Conferir também que o fluxo por
tag exige sucesso do job do macOS; o modo manual por si só sempre pula `publish-release`.

## 5. First Real Release (US1, US3, US4, SC-001 a SC-003, SC-006)

1. Comparar os nomes dos assets da release com a tabela do [contrato](contracts/release.md). Conferir
   que AppImage e `.dmg` têm a versão da tag, que são os únicos instaladores e que a release não é
   rascunho. Os links automáticos de código-fonte ficam fora da lista.
2. Baixar o `.dmg` pelo navegador e seguir a documentação até a janela principal em até 5 minutos.
   Conferir `--version` e, em ambiente de teste com dados do Lima, verificar que substituir o `.app`
   preserva VMs, discos e redes.
3. Verificar o manifesto com seu bundle Cosign; depois, conferir os hashes baixados com
   `sha256sum --check --ignore-missing SHA256SUMS.txt` (GNU) ou
   `shasum -a 256 -c --ignore-missing SHA256SUMS.txt` (macOS). O resultado deve listar o `.dmg` como
   `OK`. Conferir também `cosign verify-blob` e `gh attestation verify` para o `.dmg`. Em uma cópia
   de teste modificada, com o mesmo nome, as três verificações da imagem devem falhar.
4. Depois de aprovadas as validações da primeira release, conferir que as páginas do produto
   apontam para o `.dmg` publicado e descrevem corretamente a ausência de Developer ID e notarização.
