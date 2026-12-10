# Contributing

Obrigado pelo interesse em contribuir com o **Lima Desktop**. Este guia reúne os requisitos de
ambiente, as regras de arquitetura e qualidade, o fluxo de trabalho e os padrões para envio de
alterações.

## Code of Conduct and Core Rules

Antes de propor alterações relevantes, consulte os documentos normativos do projeto:

- [`.specify/memory/constitution.md`](.specify/memory/constitution.md) — princípios obrigatórios
  de segurança, simplicidade, Go idiomático, integração nativa com o Lima, resiliência, qualidade,
  UX/portabilidade, Spec-Driven Development e idioma.
- [`docs/architecture.md`](docs/architecture.md) — pacotes, responsabilidades e dependências
  permitidas entre camadas.
- [`docs/release.md`](docs/release.md) — política de versionamento, build de release e
  empacotamento.

Qualquer contribuição precisa respeitar os quatro pilares do projeto em ordem de prioridade:
**1. Segurança**, **2. Simplicidade**, **3. Robustez** e **4. Resiliência**.

## Prerequisites

Ambientes validados: **Linux AMD64** (referência) e **macOS em Apple Silicon**.

| Tool | Version | Purpose |
|---|---|---|
| Go | `1.27` (conforme `go.mod`) | Compilação e testes |
| GCC e headers gráficos do Fyne | `libgl1-mesa-dev`, `xorg-dev`, `libwayland-dev`, `libxkbcommon-dev` | Compilação CGO do Fyne |
| `golangci-lint` | `2.15.0` (ou compatível com `.golangci.yml` v2) | Análise estática e segurança (`gosec`) |
| `govulncheck` | `v1.10.0` (ou mais recente) | Verificação de vulnerabilidades em dependências |
| Lima (`limactl`) | `>= 2.0.0` (testado em `2.0.0` e `2.3.0`) | Testes de integração e execução |
| QEMU | `>= 6.2.0` (recomendado) | Testes de integração e execução local de VMs |
| Docker + SonarQube | `sonarsource/sonar-scanner-cli` (fixado no `Makefile`) | Quality gate local (`make verify`) |
| `file` | padrão do sistema | Validação de artefatos empacotados |

No Debian/Ubuntu, instale as dependências de sistema do Fyne com:

```sh
sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev file
```

### macOS (Apple Silicon)

No macOS, o compilador e os cabeçalhos do Fyne vêm do **Xcode Command Line Tools**
(`xcode-select --install`), que também fornecem `swift`, usado só para gerar o ícone do aplicativo.
Instale o restante com o [Homebrew](https://brew.sh/):

```sh
brew install go                    # Go 1.27
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
export PATH="$HOME/go/bin:$PATH"   # coloque também no ~/.zshrc
brew install qemu                  # opcional: sem ele, os testes que dependem dele são ignorados
brew install --cask docker         # somente para o SonarQube (make sonar e make verify)
```

- O Lima (`brew install lima`) só é necessário para **usar** o aplicativo; os testes de integração
  baixam os binários oficiais para `bin/lima/` (macOS arm64, validados por SHA-256).
- Os testes de integração criam o diretório do Lima em `/tmp`, porque o macOS limita o caminho de um
  socket Unix a 104 caracteres e o diretório temporário do sistema já consome metade disso.
- O QEMU não é necessário para usar o aplicativo, e instâncias `vz` (padrão no macOS) não o usam.
  Nos testes de integração, só os que dependem dele (snapshots, VNC e console serial) são ignorados,
  com o motivo registrado, quando ele não está instalado; os demais usam o driver padrão do
  computador.
- O `.app` com assinatura *ad-hoc* e sem notarização pode ser empacotado em `.dmg`.
  `make package-macos-dmg validate-macos-dmg` gera e monta a imagem para validar o conteúdo em
  modo somente leitura. Para gerar só o `.app`, use `make package-macos-app validate-macos-app`.

**SonarQube local no macOS:** o scanner roda em um contêiner Docker que alcança o computador por
`host.docker.internal` (o padrão de `SONAR_HOST_URL` no macOS, que não usa `--network host`).
Suba o SonarQube Community em `http://localhost:9000`, gere um token em **My Account → Security** e
exporte-o, sem versioná-lo:

```sh
export SONAR_TOKEN=<seu-token-local>
make verify
```

O projeto usa a chave `lima-desktop` (`sonar-project.properties`). Se ele ainda não existir no seu
SonarQube, crie-o com essa chave ou use um token com permissão para criar projetos.

## Getting Started

1. Faça *fork* (ou clone diretamente) e verifique a versão do Go:
   ```sh
   git clone https://github.com/danielsabatini/lima-desktop.git
   cd lima-desktop
   go version
   ```
2. Execute a suíte de verificação base (sem SonarQube):
   ```sh
   make check
   ```
   Na primeira execução, `make test-integration` baixa os binários oficiais do Lima (`2.0.0` e
   `2.3.0`, validados por SHA-256) para `bin/lima/`, sem instalar nada no sistema e usando
   diretórios temporários isolados (`LIMA_HOME`).
3. Execute a aplicação em modo de desenvolvimento:
   ```sh
   go run ./cmd/lima-desktop
   ```

## Architecture and Coding Standards

- **Linguagem e toolkit:** todo código de aplicação é escrito em **Go** com **Fyne** (sem
  frameworks web, JavaScript, Electron, servidores HTTP locais, bancos de dados ou daemons).
- **Fronteiras de pacote:** respeite estritamente o grafo de importações em
  [`docs/architecture.md`](docs/architecture.md). Somente `cmd/lima-desktop` e `internal/ui`
  importam o Fyne; somente `internal/lima` executa `limactl`; diferenças de sistema operacional
  ficam isoladas em `internal/platform`.
- **Segurança:** execute processos externos apenas com argumentos explícitos e separados (nunca
  interpolação em shell), valide todas as entradas externas, nunca registre segredos em logs e
  preserve configurações desconhecidas do Lima ao editar instâncias.
- **Concorrência:** alterações em widgets do Fyne ocorrem somente na goroutine da interface
  (`fyne.Do`), e cada goroutine deve ter cancelamento e encerramento definidos.
- **Estilo e idioma:**
  - Código, pacotes, identificadores, comentários e mensagens de commit em **inglês**.
  - Títulos e subtítulos de documentação em **inglês**; conteúdo textual da documentação em
    **português do Brasil** (`pt-BR`).
  - Comentários explicam decisões, restrições e porquês, sem repetir o código.
  - Supressões `//nolint` exigem linter específico e justificativa clara.
- **Dependências:** não adicione novas dependências externas sem necessidade concreta, análise de
  licença compatível com a [Apache License 2.0](LICENSE) e registro de justificativa na
  especificação.

## Spec-Driven Development (Spec Kit)

Todo desenvolvimento no projeto **MUST** seguir a metodologia **Spec-Driven Development (SDD)**
com o **GitHub Spec Kit** (Princípio VIII da constituição). Nenhuma funcionalidade, mudança de
comportamento ou alteração visual relevante deve ser implementada diretamente sem especificação
aprovada.

Fluxo obrigatório do Spec Kit em `specs/NNN-nome/` (fonte em
[`docs/diagrams/sdd-workflow.mmd`](docs/diagrams/sdd-workflow.mmd)):

```mermaid
flowchart LR
    Specify["1. Specify<br/>spec.md + checklist<br/>(approval required)"] --> Clarify["2. Clarify<br/>resolve ambiguities<br/>(interactive prototype if UI)"]
    Clarify --> Plan["3. Plan<br/>Constitution Check + plan.md<br/>research.md + contracts/ + quickstart.md"]
    Plan --> Tasks["4. Tasks<br/>tasks.md<br/>(tests before code)"]
    Tasks --> Implement["5. Implement<br/>TDD + code + docs<br/>(traceable to FR/task)"]
    Implement --> Validate["6. Validate<br/>make verify (SonarQube PASSED)<br/>validation.md + merge into dev"]
```

Etapas obrigatórias do workflow:

1. **Specify (`spec.md` + `checklists/requirements.md`):**
   - Criar a branch `NNN-nome` a partir da `dev` e o diretório `specs/NNN-nome/` a partir dos
     templates em `.specify/templates/`.
   - Definir **User Stories** priorizadas (`Given`/`When`/`Then`), **Edge Cases**, **Functional
     Requirements**, **Non-Functional Requirements** e **Success Criteria** mensuráveis (títulos em
     inglês, conteúdo em português do Brasil).
   - Validar o checklist de qualidade e obter **aprovação explícita** (`Status: Approved`) antes de
     planejar ou codar.
2. **Clarify (e protótipo HTML em mudanças visuais):**
   - Resolver todas as ambiguidades e registrar as decisões na seção `Clarifications` da `spec.md`.
   - Para mudanças visuais ou de layout relevantes, gerar protótipo HTML interativo descartável nos
     temas claro e escuro (paleta oficial de
     [`specs/002-visual-identity/contracts/visual.md`](specs/002-visual-identity/contracts/visual.md))
     e obter aprovação antes da especificação final.
3. **Plan (`plan.md`, `research.md`, `contracts/`, `quickstart.md`):**
   - Preencher o **Constitution Check** antes da pesquisa e reavaliá-lo após o design.
   - Fundamentar decisões técnicas em evidência verificada e documentação oficial em `research.md`;
     qualquer exceção arquitetural exige registro em `Complexity Tracking` e aprovação explícita.
4. **Tasks (`tasks.md`):**
   - Decompor o plano em tarefas ordenadas por User Story, garantindo que **cada tarefa de teste
     preceda a implementação correspondente**.
5. **Implement (rastreabilidade total):**
   - Seguir as tarefas de `tasks.md` com TDD, mantendo cada alteração de código rastreável a um
     requisito (`FR-*`) ou tarefa (`T*`) e complexidade cognitiva `<= 15` por função.
   - Divergências descobertas na implementação atualizam `spec.md`/`research.md` antes de seguir.
6. **Validate (`validation.md` + `make verify`):**
   - Executar `make verify` (incluindo SonarQube `PASSED` e cobertura `>= 80%` no código novo),
     executar o `quickstart.md` e registrar todas as evidências e pendências em
     `specs/NNN-nome/validation.md` antes de integrar na `dev`.

## Development Workflow

Fluxo de branches e promoção (fonte em [`docs/diagrams/branch-workflow.mmd`](docs/diagrams/branch-workflow.mmd)):

```mermaid
flowchart LR
    Dev1["dev"] -->|branch from dev| Feat["NNN-feature<br/>(spec -&gt; plan -&gt; tasks -&gt; code)"]
    Feat -->|make verify PASSED| Dev2["dev<br/>(merge --no-ff)"]
    Dev2 -->|promote + make verify| Stg["stg<br/>(merge --no-ff)"]
    Stg -->|promote + make verify| Main["main<br/>(merge --no-ff)"]
    Main -->|maintainer tag| Tag["vX.Y.Z<br/>(official release)"]
```

1. **Branches:**
   - Crie uma branch `NNN-nome` **sempre a partir da `dev`** (nunca a partir de `stg` ou `main`),
     vinculada ao diretório correspondente em `specs/NNN-nome/`.
   - Integre mudanças somente na `dev` (via `--no-ff`).
   - Promoções seguem estritamente `dev` → `stg` → `main`, sem commits diretos em `stg` ou `main`.
2. **Testes primeiro (TDD):** escreva os testes automatizados antes da implementação correspondente.
   - Lógica de negócio e regras de estado em `internal/inventory` e `internal/lima` devem ser
     testáveis sem Fyne e sem instalação real do Lima.
   - Saídas reais do `limactl` usadas em contratos devem ser anonimizadas.
   - Alterações de código novo exigem cobertura mínima de **80%**.

## Commit Messages

Siga [Conventional Commits 1.0.0](https://www.conventionalcommits.org/):

```text
<type>(<optional-scope>)!: <imperative description up to 72 chars>
```

- Tipos aceitos: `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`,
  `style`, `revert`.
- Escopo referente ao pacote ou área (`ui`, `lima`, `inventory`, `platform`, `specs`, `release`,
  `repo`, etc.).
- Mudanças incompatíveis devem usar `!` ou rodapé `BREAKING CHANGE:`.
- Referencie a especificação relacionada quando aplicável (por exemplo, `Refs: specs/034-release-management`).

## Quality Gates Before Merging

Toda alteração deve passar integralmente antes de ser integrada:

| Command | Verification |
|---|---|
| `make fmt-check` | Formatação `gofmt` em `cmd/` e `internal/` |
| `make vet` | `go vet ./...` |
| `make vet-portable` | `go vet` multiplataforma (`darwin` e `windows`) nos pacotes sem Fyne |
| `make lint` | `golangci-lint run` (inclui `gosec`, `errorlint`, `revive`, `misspell`, `nolintlint`) |
| `make test` | Testes unitários com `-race` e geração de `coverage.out` |
| `make test-integration` | Testes de integração com Lima `2.0.0` e `2.3.0` |
| `make vuln` | `govulncheck ./...` |
| `make verify` | Executa `make check` seguido de `make sonar` (`SONAR_TOKEN` no ambiente; SonarQube `PASSED`) |
| `make package-macos-app` e `make validate-macos-app` | Somente macOS arm64: geram e conferem o `.app` local (estrutura, `Info.plist`, ícone, assinatura *ad-hoc* e `--version`) |
| `make package-macos-dmg` e `make validate-macos-dmg` | Somente macOS arm64: geram o `.dmg` e conferem montagem somente leitura, conteúdo, versão, assinatura do `.app` e desmontagem |

Se o SonarQube local não estiver configurado no seu ambiente, informe explicitamente no pull
request o que foi executado (`make check`) e o que ficou pendente (`make sonar`).

## Documentation and Changelog

Ao concluir uma alteração visível ao usuário ou estrutural:

- Atualize [`README.md`](README.md) se comportamento, requisitos ou comandos mudarem.
- Registre mudanças visíveis ao usuário em [`CHANGELOG.md`](CHANGELOG.md) na seção `[Unreleased]`
  (formato Keep a Changelog 1.1).
- Atualize [`docs/architecture.md`](docs/architecture.md) se a estrutura de pacotes ou dependências
  mudar.
- Registre uma nota de aprendizado em `docs/learning/<feature>.md` quando criar uma nova
  funcionalidade.

## Reporting Bugs and Security Issues

- **Defeitos (bugs):** abra uma issue informando a saída de `lima-desktop --version` (ou os dados de
  **Help → About & Docs**), a versão do Lima (`limactl --version`), o sistema operacional e logs
  devidamente anonimizados (sem caminhos pessoais ou segredos).
- **Vulnerabilidades de segurança:** **não** abra issue pública; siga o processo de relato privado
  descrito em [`SECURITY.md`](SECURITY.md).
- Nunca envie credenciais, chaves SSH ou dados sensíveis em issues, pull requests ou arquivos do
  repositório.
