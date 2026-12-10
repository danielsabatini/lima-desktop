# Feature Specification: macOS DMG Release

**Feature Branch**: `037-macos-dmg-release`

**Created**: 2026-12-10

**Status**: Approved (2026-12-10)

**Input**: User description: "Publicar o `.dmg` do macOS nas releases do GitHub, junto com o AppImage do Linux e o checksum, com a mesma versão nas duas plataformas." Depois da [036-macos-support](../036-macos-support/spec.md), que gera e valida o `.app` somente de forma local e deixa a publicação para uma especificação própria.

## Clarifications

### Session 2026-12-10

- Q: O `.dmg` é assinado e notarizado pela Apple? → A: Não. Esta entrega publica um `.dmg` com a assinatura *ad-hoc* já usada no `.app` local, sem conta Apple Developer e sem segredos novos. A primeira abertura passa pelo Gatekeeper, e a documentação descreve o caminho do usuário. Assinatura com Developer ID e notarização ficam para uma especificação futura.
- Q: A versão do `.dmg` pode diferir da do AppImage? → A: Não. A versão é única para todas as plataformas (`docs/release.md`): o `.dmg` usa o `X.Y.Z` da tag.
- Q: Quais arquivos de verificação acompanham o `.dmg`? → A: Os mesmos do AppImage, no mesmo padrão: checksum SHA-256 no `SHA256SUMS.txt`, assinatura Cosign própria e SBOM do binário publicado (premissa a confirmar na aprovação; ver Assumptions).
- Q: Como testar o pipeline do macOS sem criar uma release pública imutável? → A: Com uma execução manual de teste (*dry-run*) que roda tudo, menos a publicação. Uma tag de teste que passasse publicaria de verdade e não poderia ser desfeita (decisão tomada no plano, a partir da pesquisa).
- Q: O que acontece se o `.dmg` não puder ser gerado ou validado? → A: A release não é publicada: a publicação é atômica e depende de todas as plataformas (princípio da `034`).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Install on a Mac from the Release (Priority: P1)

Quem usa um Mac com Apple Silicon baixa o `.dmg` da página da release, abre o volume, arrasta o **Lima Desktop** para **Applications** e o executa.

**Why this priority**: É o valor da entrega: hoje o usuário de Mac precisa compilar o aplicativo.

**Independent Test**: Em um Mac que nunca viu o projeto, baixar o `.dmg` da release, seguir somente a documentação da release e chegar à janela principal do aplicativo.

**Acceptance Scenarios**:

1. **Given** uma release publicada, **When** o usuário abre a lista de arquivos, **Then** encontra `lima-desktop_X.Y.Z_darwin_arm64.dmg` ao lado de `lima-desktop_X.Y.Z_linux_amd64.AppImage`, com o mesmo `X.Y.Z`.
2. **Given** o `.dmg` baixado, **When** o usuário o abre, **Then** vê o aplicativo e um atalho para **Applications**, e consegue arrastá-lo sem privilégios de administrador além dos que o Finder já pede para gravar em **Applications**.
3. **Given** o aplicativo copiado, **When** o usuário o abre pela primeira vez, **Then** a documentação da release já descreveu o aviso do Gatekeeper e o caminho para liberar a abertura, e depois da liberação o aplicativo abre e `--version` mostra a versão da release.
4. **Given** uma instância do Lima em execução, **When** o usuário substitui o aplicativo por uma versão nova, **Then** as VMs, discos e redes continuam intactos.

---

### User Story 2 - Publish Both Platforms Atomically (Priority: P1)

Quem mantém o projeto cria a tag `vX.Y.Z` e o pipeline valida, empacota e publica o AppImage e o `.dmg` na mesma release, ou não publica nada.

**Why this priority**: Uma release com só uma plataforma quebraria a regra de versão única e a imutabilidade das releases.

**Independent Test**: Criar uma tag em um repositório de teste e conferir que a release só aparece com todos os arquivos; simular a falha do empacotamento do macOS e conferir que nenhuma release é criada.

**Acceptance Scenarios**:

1. **Given** uma tag `vX.Y.Z` válida na `main`, **When** o pipeline termina com sucesso, **Then** a release contém o AppImage, o `.dmg`, os arquivos de verificação de ambos e as notas extraídas do `CHANGELOG.md`.
2. **Given** a falha ao gerar ou validar o `.dmg`, **When** o pipeline roda, **Then** nenhuma release e nenhum arquivo são publicados.
3. **Given** o `.dmg` gerado, **When** o pipeline o valida, **Then** monta o volume somente leitura, confere o conteúdo e a assinatura do aplicativo, executa `--version` e desmonta o volume, mesmo se uma conferência falhar.
4. **Given** uma release já publicada, **When** alguém tenta publicar de novo a mesma versão, **Then** o pipeline recusa, como hoje.

---

### User Story 3 - Verify the Downloaded Files (Priority: P2)

Quem baixa os arquivos confere integridade, assinatura e proveniência do `.dmg` pelos mesmos comandos do AppImage.

**Why this priority**: A cadeia de suprimentos da `034` é uma promessa do `SECURITY.md`; o `.dmg` não pode ficar de fora dela.

**Independent Test**: Seguir o `docs/release.md` para o `.dmg` de uma release e obter sucesso em `sha256sum --check`, `cosign verify-blob` e `gh attestation verify`.

**Acceptance Scenarios**:

1. **Given** os arquivos da release, **When** o usuário roda a verificação do checksum, **Then** o `SHA256SUMS.txt` lista o AppImage e o `.dmg` e confere os dois.
2. **Given** o `.dmg` e seu arquivo de assinatura, **When** o usuário roda `cosign verify-blob`, **Then** a verificação passa com a identidade do repositório e do emissor do GitHub Actions.
3. **Given** o `.dmg`, **When** o usuário roda `gh attestation verify`, **Then** a proveniência de build é confirmada.
4. **Given** um `.dmg` adulterado, **When** o usuário o verifica, **Then** o checksum e a assinatura falham.

---

### User Story 4 - Documentation That Matches the Release (Priority: P2)

Quem lê o `README.md`, o `docs/release.md`, o `docs/user-guide.md` e o `SECURITY.md` encontra a instalação no macOS e a verificação do `.dmg` descritas como o pipeline realmente as faz.

**Why this priority**: A constituição exige que a documentação reflita o comportamento implementado (Princípio IX), e hoje ela diz que o macOS não é publicado.

**Independent Test**: Ler os documentos depois da primeira release com `.dmg` e conferir que nenhuma frase diz que o macOS "não é publicado".

**Acceptance Scenarios**:

1. **Given** a primeira release com `.dmg`, **When** o usuário lê o `README.md`, **Then** a instalação no macOS aponta para o `.dmg` da release, e o aviso do Gatekeeper está explicado com o motivo (aplicativo sem notarização).
2. **Given** o `docs/release.md`, **When** o mantenedor o consulta, **Then** a matriz de plataformas mostra o `.dmg` como publicado e a tabela de verificação inclui o `.dmg`.
3. **Given** o `SECURITY.md`, **When** o usuário o lê, **Then** ele afirma o que os arquivos de macOS têm (checksum, assinatura Cosign, proveniência e SBOM) e **não** afirma assinatura ou notarização da Apple.

### Edge Cases

- **Quarentena do Gatekeeper:** um `.dmg` baixado pelo navegador carrega o atributo de quarentena, e o aplicativo copiado dele também. A documentação diz o que o usuário vê e como liberar, sem pedir que ele desligue o Gatekeeper do sistema.
- **Falha na desmontagem do volume:** o pipeline desmonta o volume em qualquer caso e não deixa um volume montado no runner.
- **Versão `dev`:** o empacotamento do `.dmg` continua aceitando `VERSION=dev` para uso local, mas o pipeline só publica `X.Y.Z`.
- **Execução fora do macOS:** o empacotamento e a validação do `.dmg` recusam rodar fora do macOS Apple Silicon, como os do `.app`.
- **Nome do volume e do arquivo:** nenhum caractere do nome é controlado pelo usuário; o volume tem nome fixo.
- **Release do Linux sem o macOS:** não existe; a regra de atomicidade impede publicar só o AppImage.
- **Arquivo `.dmg` já existente em `dist/`:** o empacotamento o substitui e não deixa lixo de montagem.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O projeto MUST gerar `lima-desktop_X.Y.Z_darwin_arm64.dmg` com o aplicativo `Lima Desktop.app` da `036` e um atalho para **Applications**, usando somente ferramentas do macOS.
- **FR-002**: O `.dmg` MUST usar o mesmo `X.Y.Z` do AppImage e da tag, e o aplicativo dentro dele MUST ter a assinatura *ad-hoc* verificável e `--version` igual à versão da release.
- **FR-003**: O pipeline MUST validar o `.dmg` antes de publicar: nome, tamanho não nulo, montagem somente leitura, conteúdo do volume, assinatura e `--version` do aplicativo, e desmontagem garantida.
- **FR-004**: A release MUST ser publicada de forma atômica, e uma falha na geração ou na validação do `.dmg` MUST impedir a publicação de qualquer arquivo.
- **FR-005**: O `SHA256SUMS.txt` MUST listar o AppImage, o `.dmg` e os SBOMs (os arquivos que ele já lista hoje, mais os do macOS) e MUST ser conferido, arquivo a arquivo, antes da assinatura.
- **FR-006**: O `.dmg` MUST ter uma assinatura Cosign *keyless* própria, publicada como arquivo `.sigstore.json`, e a atestação de proveniência de build MUST cobrir o `.dmg`.
- **FR-007**: A release MUST incluir um SBOM do binário de cada plataforma, no mesmo formato do já publicado para o Linux.
- **FR-008**: O trabalho no macOS MUST rodar com permissões mínimas (`contents: read`), sem segredos novos e sem credenciais da Apple; a assinatura e a publicação MUST continuar no job existente com as permissões atuais.
- **FR-009**: As notas da release MUST incluir a instalação no macOS, o aviso do Gatekeeper com o motivo (sem notarização) e os comandos de verificação do `.dmg`.
- **FR-010**: O `README.md`, o `docs/release.md`, o `docs/user-guide.md`, o `SECURITY.md`, o `CONTRIBUTING.md` e o `CHANGELOG.md` MUST ser atualizados para refletir o `.dmg` publicado e MUST NOT afirmar assinatura da Apple ou notarização.
- **FR-011**: O macOS MUST ser declarado **suportado** na documentação somente depois que a primeira release com o `.dmg` passar por todas as validações do pipeline.
- **FR-012**: O empacotamento e a validação do `.dmg` MUST ter testes automatizados que executem no macOS, com cobertura dos casos recusados.
- **FR-013**: O comportamento da release do Linux (nome, conteúdo e verificação do AppImage) MUST permanecer inalterado.
- **FR-014**: Releases e tags publicadas MUST permanecer imutáveis; a correção de uma release com defeito MUST gerar nova versão.
- **FR-015**: O pipeline MUST poder ser executado manualmente em modo de teste, que valida, empacota e verifica as duas plataformas e **nunca** assina nem publica; esse modo MUST rodar somente com permissão de leitura.

### Key Entities

- **macOS release artifact**: o `.dmg` publicado, com o nome `lima-desktop_X.Y.Z_darwin_arm64.dmg`, que contém o aplicativo e o atalho para **Applications**.
- **Release asset set**: o conjunto atômico de arquivos de uma release: um artefato por plataforma, o `SHA256SUMS.txt`, as assinaturas e os SBOMs.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em um Mac novo, o aplicativo da release chega à janela principal em até 5 minutos seguindo só a documentação, incluindo a liberação do Gatekeeper.
- **SC-002**: 100% das releases publicadas depois desta entrega têm AppImage e `.dmg` com o mesmo `X.Y.Z`; nenhuma release tem apenas uma plataforma.
- **SC-003**: Os três comandos de verificação (`sha256sum --check`, `cosign verify-blob`, `gh attestation verify`) passam para o `.dmg` e falham para um `.dmg` adulterado.
- **SC-004**: Uma falha simulada no empacotamento do macOS resulta em zero arquivos publicados.
- **SC-005**: Depois da validação, nenhum volume fica montado no runner.
- **SC-006**: Nenhuma frase da documentação afirma assinatura ou notarização da Apple para o `.dmg`.
- **SC-007**: `make verify` aprovado, com SonarQube `PASSED`, e uma execução de teste do pipeline conclui sem erro e sem criar release nem tag.

## Assumptions

- Somente Apple Silicon (`darwin/arm64`), como na `036`; macOS 13.5 ou posterior, validado no macOS 27.
- **Aprovada em 2026-12-10 ao seguir para o plano, sem objeção:** cada plataforma publica o seu SBOM, e o `.dmg` ganha o seu `.sigstore.json`. A release passa a ter 8 arquivos (AppImage, `.dmg`, duas assinaturas, dois SBOMs, `SHA256SUMS.txt` e a sua assinatura), contra 5 hoje. Se a lista for considerada longa, outra forma de entregar a mesma verificação (por exemplo, atestações guardadas no GitHub em vez de arquivos) exige decisão própria, porque reduz o que a `034` promete.
- O Gatekeeper trata o aplicativo copiado do `.dmg` como não notarizado; o passo exato do usuário em **Ajustes do Sistema** é confirmado no macOS 27 durante a validação, e a documentação só descreve o que foi verificado.
- O runner do GitHub de Apple Silicon (`macos-15`) fornece `hdiutil`, `codesign` e `swift`, como o Mac usado na `036`.
- Atualização automática, Homebrew cask e instalador `.pkg` ficam fora do escopo.

## Out of Scope

- Assinatura com Developer ID e notarização da Apple (especificação futura, quando houver conta Apple Developer e segredos no repositório).
- macOS em Intel, binário universal, Linux ARM64 e Windows.
- Atualização automática do aplicativo e distribuição por gerenciadores de pacotes.
- Qualquer mudança no comportamento do aplicativo.
