# Feature Specification: Versioning, Packaging and Release Management

**Feature Branch**: `034-release-management`

**Created**: 2026-12-05

**Status**: Approved (2026-12-05)

**Input**: Estabelecer a estratégia padronizada, segura, automatizada e reproduzível de
versionamento semântico, metadados de versão, build, empacotamento nativo, validação, segurança da
cadeia de distribuição e publicação de releases do Lima Desktop, começando pela plataforma
validada **Linux AMD64 (AppImage)** com versão inicial `v0.1.0` e mantendo o pipeline o mais
simples possível.

## Clarifications

### Session 2026-12-05

- Q: Incluir Linux ARM64, macOS (DMG) e Windows (MSIX) já nesta entrega ou fatiar? → A: Seguir
  nesta especificação apenas com **Linux AMD64 (AppImage)**, a única plataforma atualmente validada
  pelo projeto (Princípio VII da constituição). A matriz completa de formatos pretendidos (Linux
  ARM64 AppImage, macOS DMG, Windows MSIX/alternativa) e a convenção de nomes ficam registradas
  como contrato extensível; cada nova plataforma entra após sua própria especificação de validação.
- Q: Qual será a versão inicial publicada? → A: **`v0.1.0`**, seguindo Semantic Versioning 2.0.0,
  com decisão explícita do mantenedor para cada nova versão.
- Q: Qual mecanismo de assinatura e proveniência adotar no Linux sem exigir certificados pagos? → A:
  **Assinatura sem chave estática (keyless via identidade OIDC do pipeline) e atestação de
  proveniência de build**, combinadas com checksums SHA-256 e SBOM, mantendo o CI/CD o mais simples
  possível e sem segredos estáticos para gerenciar.
- Q: O quality gate do SonarQube vai para o CI ou continua local? → A: **Continua local**, antes de
  promover as alterações na sequência `dev` → `stg` → `main` definida na constituição. O pipeline
  de release executa as validações independentes do ambiente local (testes, verificações de código,
  vulnerabilidades, build, empacotamento, integridade e segurança dos artefatos).

## Background

As funcionalidades principais e o sistema visual do Lima Desktop foram concluídos nas entregas
`001` a `033`, mas o projeto ainda não possui versionamento embutido na aplicação, empacotamento
distribuível nem automação de releases (não há workflows em `.github/workflows/`). Hoje, somente
**Linux AMD64** possui implementação completa e validação automatizada; as implementações de
terminal, console serial e métricas do computador para macOS e Windows permanecem parciais ou não
validadas. Esta especificação estabelece o ciclo de vida oficial de versionamento, empacotamento e
publicação de forma aditiva, segura e simples de operar, inaugurando a distribuição com o artefato
**Linux AMD64 AppImage** (`v0.1.0`) sem impedir a incorporação futura de novas plataformas.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Identify the Installed Application Version (Priority: P1)

Ao abrir a interface gráfica ou consultar a aplicação pela linha de comando, o usuário identifica
com precisão qual versão do Lima Desktop está executando (versão semântica, commit de origem, data
e hora UTC do build, sistema operacional e arquitetura), sem confundi-la com a versão do Lima
instalado no computador.

**Why this priority**: É a base de rastreabilidade para suporte, diagnóstico de falhas e validação
automatizada dos artefatos empacotados.

**Independent Test**: Executar o binário com consulta de versão pela linha de comando sem abrir a
interface gráfica e sem conflitar com uma instância já em execução; abrir a seção **About** dentro
de **Help** e conferir todos os campos exibidos nos temas claro e escuro.

**Acceptance Scenarios**:

1. **Given** um binário oficial construído para a tag `v0.1.0`, **When** o usuário consulta a versão
   pela linha de comando, **Then** a saída informa a versão `0.1.0`, o commit Git, a data e hora do
   build em UTC, o sistema operacional e a arquitetura de destino, encerrando sem abrir a janela
   gráfica e sem interferir em uma instância já aberta.
2. **Given** a aplicação aberta na interface gráfica, **When** o usuário abre a seção **About** (em
   **Help**), **Then** vê a versão do Lima Desktop, o commit, a data/hora UTC e a plataforma de
   destino, claramente distintos da versão do Lima do host exibida no rodapé da **Activity**.
3. **Given** um build local de desenvolvimento sem tag oficial, **When** o usuário consulta a versão
   na CLI ou na interface gráfica, **Then** a aplicação identifica claramente tratar-se de um build
   de desenvolvimento sem forjar uma versão oficial publicada.

---

### User Story 2 - Download, Verify and Run the Linux AppImage Safely (Priority: P1)

Um usuário em Linux AMD64 baixa o arquivo `lima-desktop_0.1.0_linux_amd64.AppImage` de uma release
oficial, verifica sua integridade e autenticidade com os arquivos publicados junto à release e
executa o Lima Desktop diretamente, sem instalação privilegiada e sem afetar suas VMs, discos ou
configurações existentes do Lima.

**Why this priority**: Entrega o primeiro artefato oficial utilizável pelo usuário final na
plataforma de referência definida pela constituição.

**Independent Test**: Baixar ou gerar o AppImage em um ambiente Linux AMD64 limpo com Lima
instalado, validar checksum SHA-256, assinatura/proveniência, execução com e sem FUSE
(`--appimage-extract-and-run`), diagnóstico de ambiente, listagem de instâncias, abertura de
**Shell** e **Console** e preservação de `~/.lima` após substituir ou apagar o arquivo AppImage.

**Acceptance Scenarios**:

1. **Given** o artefato `lima-desktop_0.1.0_linux_amd64.AppImage` e o arquivo de checksums SHA-256
   da release, **When** o usuário verifica a integridade e a autenticidade/proveniência seguindo as
   instruções documentadas, **Then** todas as verificações são aprovadas e apontam para o commit e
   para a release oficiais.
2. **Given** um computador Linux AMD64 sem privilégios de administrador, **When** o usuário torna o
   AppImage executável e o inicia, **Then** a aplicação abre com ícone e metadados próprios,
   detecta o `limactl` do host, lista instâncias existentes e permite operações normais (inclusive
   abrir **Shell**, **Console** e **Display** sem conflito de bibliotecas com programas do host).
3. **Given** um ambiente Linux sem FUSE disponível, **When** o usuário executa o AppImage pelo modo
   de extração documentado (`--appimage-extract-and-run`), **Then** a aplicação inicia e opera
   normalmente, inclusive na consulta de versão pela linha de comando.
4. **Given** instâncias em execução, discos adicionais e configurações em `~/.lima`, **When** o
   usuário substitui o AppImage por uma versão mais nova ou remove o arquivo AppImage, **Then**
   nenhuma VM é interrompida e nenhum dado ou configuração do Lima é alterado ou excluído.

---

### User Story 3 - Publish an Official Release Automatically From a Git Tag (Priority: P2)

Após aprovar o quality gate local e promover as mudanças na sequência `dev` → `stg` → `main`, o
mantenedor cria e envia explicitamente uma tag `vX.Y.Z` na `main`; o pipeline de release executa
todas as verificações, constrói e empacota o artefato, gera checksums, SBOM, assinatura,
proveniência e release notes, valida o artefato final e só publica a GitHub Release se todas as
etapas obrigatórias forem bem-sucedidas.

**Why this priority**: Torna o processo de distribuição repetível, auditável e independente da
máquina pessoal do desenvolvedor.

**Independent Test**: Acionar o workflow de release em cenário controlado com uma tag válida em
`main` (e com cenários de erro: tag fora da `main`, falha de teste ou etapa de segurança) e
confirmar que apenas a execução íntegra resulta em publicação e que qualquer falha bloqueia a
release.

**Acceptance Scenarios**:

1. **Given** um commit na branch `main` com o `CHANGELOG.md` atualizado para a versão `X.Y.Z`,
   **When** o mantenedor envia a tag `vX.Y.Z`, **Then** o pipeline valida a branch, executa testes
   e verificações de qualidade e vulnerabilidades, constrói e empacota o artefato Linux AMD64
   AppImage, gera SHA-256, SBOM, assinatura/proveniência e release notes, valida o artefato e
   publica a GitHub Release completa.
2. **Given** uma tag `vX.Y.Z` criada fora da branch `main` ou fora do padrão SemVer 2.0, **When** o
   pipeline é acionado, **Then** a execução falha imediatamente e nenhuma release é publicada.
3. **Given** uma falha em qualquer etapa obrigatória (testes, vulnerabilidades, build, validação do
   artefato, assinatura ou geração de SBOM), **When** o pipeline falha, **Then** nenhuma release
   parcial ou inconsistente é publicada para os usuários finais.
4. **Given** uma tag oficial já publicada, **When** surge uma correção posterior, **Then** o
   processo documentado exige criar uma nova versão (por exemplo `v0.1.1`) em vez de mover a tag ou
   substituir artefatos publicados.

---

### User Story 4 - Build Locally and Operate Releases Without Undocumented Knowledge (Priority: P3)

Outro mantenedor consegue gerar um build e um AppImage localmente para validação (sem precisar de
credenciais de publicação) e executar todo o fluxo de uma release oficial seguindo apenas a
documentação versionada do projeto.

**Why this priority**: Elimina dependência de conhecimento tácito e garante continuidade do projeto
open source.

**Independent Test**: Seguir exclusivamente a documentação publicada para gerar um build local,
verificar metadados e executar os procedimentos de validação e checklist de release.

**Acceptance Scenarios**:

1. **Given** um ambiente Linux AMD64 sem credenciais de assinatura ou publicação, **When** um
   contribuidor executa o comando documentado de build local, **Then** obtém um binário (e, quando
   solicitado, o pacote AppImage) funcional com metadados de desenvolvimento, sem alterar arquivos
   versionados.
2. **Given** a documentação de release do repositório, **When** um mantenedor prepara uma nova
   versão, **Then** encontra passo a passo a política de versionamento, preparação do changelog,
   verificação local (`make verify`), promoção `dev` → `stg` → `main`, criação da tag, validação
   dos artefatos publicados e procedimento de recuperação em caso de falha.

### Edge Cases

- **AppImage executado com outra instância já aberta:** a consulta de versão na linha de comando
  MUST responder normalmente sem ser bloqueada pelo controle de instância única; a abertura da GUI
  MUST continuar respeitando a instância única.
- **Console serial dentro do AppImage:** abrir **Console** dispara um subprocesso do próprio
  executável (`--serial-console`); o pacote MUST garantir que esse caminho funcione mesmo a partir
  do ponto de montagem do AppImage.
- **Variáveis de ambiente injetadas pelo AppImage:** ao executar `limactl`, o terminal do sistema
  ou o visualizador VNC do host, o ambiente injetado pelo empacotamento MUST NOT quebrar bibliotecas
  dinâmicas dos binários externos do host.
- **Tag pré-existente ou release duplicada:** tentar publicar novamente uma versão já publicada
  MUST falhar em vez de sobrescrever artefatos ou checksums existentes.
- **Versão sem seção correspondente no `CHANGELOG.md`:** o pipeline MUST falhar ou impedir a
  publicação de release notes vazias/inconsistentes.
- **Build fora de repositório Git ou com árvore modificada localmente:** builds locais MUST lidar
  com metadados ausentes ou estado *dirty* de forma explícita, sem falhar o build local nem forjar
  uma versão oficial.
- **Plataformas não validadas na matriz (Linux ARM64, macOS, Windows):** o pipeline MUST NOT
  publicar artefatos para plataformas ou arquiteturas cuja validação não tenha sido concluída em
  especificação própria.
- **Ausência de permissões OIDC / falha na assinatura:** em release oficial, a falha na geração da
  assinatura ou da proveniência MUST impedir a publicação; em builds locais, a ausência de
  assinatura MUST NOT impedir a geração do binário/pacote para desenvolvimento.

## Requirements *(mandatory)*

### Functional Requirements

#### Versioning and Metadata

- **FR-001**: O projeto MUST adotar exclusivamente Semantic Versioning 2.0.0 no formato `X.Y.Z`,
  com tags Git no formato `vX.Y.Z` na branch `main` como fonte autoritativa da versão de cada
  release oficial, sendo a versão inicial `v0.1.0` e toda mudança de versão uma decisão explícita
  do mantenedor.
- **FR-002**: A versão do Lima Desktop MUST ser independente da versão do Lima instalado no host e
  MUST ser idêntica em todos os artefatos de uma mesma release.
- **FR-003**: A aplicação MUST incorporar em tempo de build, sem modificar arquivos versionados, os
  seguintes metadados: versão semântica (ou indicador de build de desenvolvimento), Git commit,
  data e hora do build em UTC, sistema operacional de destino e arquitetura de destino.
- **FR-004**: A aplicação MUST expor seus metadados de versão na interface gráfica, em seção
  **About** acessível a partir de **Help**, diferenciando claramente a versão do Lima Desktop da
  versão do Lima no host.
- **FR-005**: A aplicação MUST expor seus metadados de versão via linha de comando (`--version`),
  sem abrir a interface gráfica, sem criar arquivos de log e sem ser bloqueada por uma instância já
  em execução.

#### Platform Matrix, Naming and Packaging

- **FR-006**: O projeto MUST registrar a matriz de distribuição pretendida e a convenção de nomes
  `lima-desktop_X.Y.Z_OS_ARCH.EXT` (usando `OS` e `ARCH` do ecossistema Go, além de `universal`
  quando consolidado em macOS):

  | Platform | Architecture | Target Format | Status in 034 |
  |---|---|---|---|
  | `linux` | `amd64` | `AppImage` | Publicado nesta entrega |
  | `linux` | `arm64` | `AppImage` | Reservado (após validação própria) |
  | `darwin` | `amd64` / `arm64` (ou `universal`) | `dmg` | Reservado (após validação própria) |
  | `windows` | `amd64` / `arm64` | `msix` (ou alternativa validada) | Reservado (após validação própria) |

- **FR-007**: A publicação de qualquer combinação da matriz MUST ser condicionada à sua validação
  prévia conforme o Princípio VII da constituição; nesta entrega, somente `linux/amd64`
  (`lima-desktop_X.Y.Z_linux_amd64.AppImage`) MUST ser publicado.
- **FR-008**: O pacote Linux AMD64 AppImage MUST ser executável sem instalação convencional e sem
  privilégios administrativos, incluir o ícone oficial e os metadados de integração desktop,
  preservar o acesso ao `limactl`, terminal, visualizador VNC e console serial do host, e
  documentar explicitamente os requisitos de compatibilidade de `glibc`, `FUSE`, Wayland e X11.
- **FR-009**: A instalação, execução, atualização ou remoção do artefato empacotado MUST NOT
  interromper VMs em execução nem alterar ou excluir instâncias, discos, redes ou configurações do
  Lima do usuário.

#### Build, Release Workflow and Immutability

- **FR-010**: O repositório MUST fornecer build local reproduzível para desenvolvimento e validação
  (binário e AppImage), utilizando a versão de Go e dependências travadas do projeto, sem exigir
  credenciais de assinatura ou publicação e sem alterar arquivos versionados.
- **FR-011**: O pipeline automatizado de release MUST ser disparado por tags `vX.Y.Z`, validar que
  o commit da tag pertence à branch `main`, executar testes automatizados, análises estáticas e
  verificação de vulnerabilidades, produzir todos os artefatos a partir do mesmo commit e impedir a
  publicação em caso de falha em qualquer etapa obrigatória.
- **FR-012**: Antes da publicação, o pipeline MUST validar o artefato empacotado quanto à
  integridade do arquivo, arquitetura esperada, consistência dos metadados de versão (`--version`),
  estrutura do pacote e verificação de checksum.
- **FR-013**: Cada release oficial MUST gerar e publicar no **GitHub Releases**, de forma atômica
  (somente após todas as etapas obrigatórias passarem):
  - o(s) artefato(s) empacotado(s) das plataformas habilitadas;
  - arquivo de checksums SHA-256;
  - assinatura digital verificável dos artefatos (assinatura *keyless* via identidade do pipeline);
  - SBOM no formato SPDX (ou CycloneDX);
  - atestação de proveniência vinculando artefato, versão e commit;
  - release notes estruturadas (versão, novidades, melhorias, correções, alterações incompatíveis,
    problemas conhecidos, requisitos de compatibilidade, plataformas suportadas e instruções de
    instalação e verificação).
- **FR-014**: Releases e tags oficiais publicadas MUST ser tratadas como imutáveis: o fluxo MUST
  recusar sobrescrever artefatos ou republicar uma versão já existente; qualquer correção posterior
  MUST gerar uma nova versão SemVer.
- **FR-015**: O pipeline MUST operar com princípio de menor privilégio (permissões mínimas
  explícitas por etapa), sem credenciais ou segredos armazenados no repositório e com ações e
  ferramentas com versões controladas.

#### Documentation

- **FR-016**: A documentação versionada do projeto MUST ser atualizada para cobrir: política de
  versionamento, build local, empacotamento Linux AppImage (incluindo `FUSE`, `glibc`, Wayland/X11),
  fluxo completo de release (incluindo o gate local do SonarQube antes da promoção para `main`),
  matriz de compatibilidade, verificação de integridade/assinatura/proveniência pelo usuário final,
  instalação/remoção segura e tratamento de falhas durante uma release.

### Non-Functional Requirements

- **NFR-001 (Security)**: Permissões do pipeline restritas ao mínimo necessário; ferramentas e
  ações fixadas por versão/digest; nenhuma credencial estática de assinatura no repositório;
  verificação de vulnerabilidades obrigatória antes da publicação.
- **NFR-002 (Simplicity)**: Pipeline enxuto sem serviços, bancos de dados ou hospedagem própria,
  reaproveitando os alvos e verificações já existentes no `Makefile` e no GitHub.
- **NFR-003 (Traceability)**: Todo artefato publicado MUST ser rastreável de ponta a ponta até o
  commit Git, a tag `vX.Y.Z`, o checksum SHA-256, o SBOM e a atestação de proveniência.
- **NFR-004 (Reproducibility & Isolation)**: O build oficial MUST rodar em ambiente controlado e
  limpo, independente da estação pessoal do mantenedor, gerando resultados consistentes a partir do
  mesmo commit.
- **NFR-005 (Maintainability)**: Outro mantenedor MUST conseguir executar uma release oficial do
  início ao fim usando apenas a documentação do repositório.

### Key Entities

- **Version Metadata**: conjunto imutável de versão semântica, commit Git, data/hora UTC do build,
  sistema operacional e arquitetura embutido na aplicação.
- **Release Artifact**: pacote distribuível gerado para uma combinação validada de sistema
  operacional e arquitetura seguindo `lima-desktop_X.Y.Z_OS_ARCH.EXT`.
- **Release Bundle**: conjunto indivisível publicado no GitHub Releases para uma tag `vX.Y.Z`
  (artefatos, checksums SHA-256, assinatura digital, SBOM, proveniência e release notes).
- **Platform Support Matrix**: registro versionado das combinações de plataforma/arquitetura,
  formato alvo e estado de validação (`publicado` vs. `reservado`).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% dos metadados obrigatórios (versão, commit, data UTC, OS e arquitetura) são
  exibidos de forma consistente tanto em `--version` quanto em **Help → About & Docs**, sem
  confusão com a versão do Lima do host.
- **SC-002**: O artefato `lima-desktop_X.Y.Z_linux_amd64.AppImage` passa em 100% das verificações
  automatizadas (integridade, arquitetura, `--version`, checksum SHA-256, assinatura e
  proveniência) e inicia sem root em ambiente Linux AMD64 representativo (com e sem FUSE).
- **SC-003**: 100% das falhas simuladas em etapas obrigatórias (tag fora da `main`, formato de tag
  inválido, falha de teste ou ausência de release notes) interrompem o pipeline sem publicar
  artefatos parciais.
- **SC-004**: A atualização ou remoção do AppImage preserva 100% das instâncias, discos, redes e
  configurações existentes em `~/.lima`, sem interromper VMs em execução.
- **SC-005**: `make verify` (local, com SonarQube `PASSED` e cobertura >= 80% no código novo)
  aprovado antes da integração na `dev`, e documentação suficiente para outro mantenedor operar uma
  release sem conhecimento tácito.

## Assumptions

- O projeto permanece hospedado no GitHub (`github.com/danielsabatini/lima-desktop`), com suporte a
  GitHub Actions, GitHub Releases e GitHub Artifact Attestations (OIDC).
- O quality gate do SonarQube continua sendo executado localmente pelo mantenedor (`make verify`)
  antes das promoções `dev` → `stg` → `main`.
- Os formatos-alvo de macOS (`dmg`, avaliando Universal Binary) e Windows (`msix` Full Trust ou
  alternativa assinada caso o MSIX seja incompatível com o Lima/WSL2) serão detalhados, validados e
  habilitados em especificações próprias após a validação dessas plataformas, conforme o Princípio
  VII da constituição.
- A escolha das ferramentas concretas de build, empacotamento AppImage, geração de SBOM e
  orquestração (por exemplo, scripts + GitHub Actions nativo vs. GoReleaser, considerando CGO do
  Fyne) será decidida com evidências na fase de planejamento técnico (`plan.md` e `research.md`).

## Out of Scope

- Publicação de pacotes para Linux ARM64, macOS (DMG) e Windows (MSIX/MSI/EXE) nesta entrega —
  ficam reservados para especificações próprias após validação de cada plataforma.
- Desenvolvimento de novas funcionalidades de administração de VMs ou refatorações não relacionadas
  a versionamento, metadados de versão, empacotamento e release.
- Atualização automática dentro da aplicação (*auto-updater*).
- Publicação em lojas de aplicativos ou gerenciadores de pacotes (Flatpak, Snap, Homebrew, Winget,
  Chocolatey).
- Gerenciamento automático de versões do backend Lima.
- Criação de infraestrutura própria para hospedagem de artefatos ou canais Alpha, Beta ou Nightly.
- Migração do SonarQube local para servidor remoto ou SonarCloud.
