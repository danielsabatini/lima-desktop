# Feature Specification: Quality Gates in CI on Push and Pull Request

**Feature Branch**: `039-ci-on-push-and-pr`

**Created**: 2026-12-11

**Status**: Draft. Registrada para ser planejada e implementada junto com a próxima mudança de código do produto; ainda não foi aprovada.

**Input**: A avaliação de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)) constatou que o único workflow do repositório é o `.github/workflows/release.yml`, disparado por tag `v*` ou `workflow_dispatch`. O CI por push e pull request foi removido sem spec no commit `22df13e` (2026-11-30), e a remoção só foi registrada na 038. O responsável decidiu registrar a proposta e adiá-la até haver uma mudança de código.

## Clarifications

### Session 2026-12-11

- Q: Quando implementar? → A: Junto com a próxima mudança de código do produto. Uma entrega somente de documentação não justifica a implementação.
- Q: O SonarQube entra no CI? → A: Não. O servidor do projeto é self-hosted e não é exposto ao CI público (`specs/001-instance-manager/research.md`, R19); a análise continua local, com `make verify`.

## Context

- Hoje os gates (`gofmt`, `go vet`, `golangci-lint`, `go test`, integração com o Lima e `govulncheck`, reunidos em `make check`) rodam localmente e no pipeline de release, depois que a tag já existe. A tag é imutável, então uma falha detectada ali deixa uma tag apontando para um commit ruim.
- Os testes no macOS só rodam no job `validate-macos` do `release.yml`. O Princípio VII exige testes automatizados na plataforma para declará-la suportada, e hoje eles só aparecem na hora de publicar.
- O `ci.yml` removido rodava `make check` em Linux (`ubuntu-latest`), em push para `dev`, `stg` e `main` e em pull requests, com permissão `contents: read`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Early Failure Detection (Priority: P1)

O mantenedor descobre uma falha de qualidade ou de segurança ao enviar a alteração, antes de promover as branches e muito antes de criar a tag.

**Why this priority**: A tag é imutável e a promoção `dev` → `stg` → `main` exige gates aprovados em cada etapa (constituição, Development Workflow).

**Independent Test**: Enviar uma alteração com um teste falhando e conferir que o workflow falha e aponta o passo.

**Acceptance Scenarios**:

1. **Given** um push para `dev`, `stg` ou `main`, **When** o workflow termina, **Then** o resultado de `make check` fica visível no GitHub.
2. **Given** uma pull request, **When** a verificação falha, **Then** a falha é visível na própria pull request.

### User Story 2 - Early macOS Verification (Priority: P2)

O mantenedor descobre uma regressão no macOS antes do release.

**Why this priority**: Evita descobrir a falha no job `validate-macos` com a tag já criada.

**Independent Test**: Enviar uma alteração que quebre um teste somente no macOS e conferir que o workflow falha no job do macOS.

**Acceptance Scenarios**:

1. **Given** uma alteração que afeta código do macOS, **When** o workflow roda, **Then** `make check` é executado em macOS Apple Silicon.

### Edge Cases

- Alterações somente em `.md`, `.mmd` ou `specs/**` não precisam disparar a verificação completa.
- Uma falha de fila do runner do macOS (como a registrada na [037](../037-macos-dmg-release/validation.md)) não deve ser lida como falha de código.
- O workflow não pode receber segredos nem permissão de escrita (Princípio I).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O repositório MUST ter um workflow que execute `make check` em push para `dev`, `stg` e `main` e em pull requests.
- **FR-002**: O workflow MUST rodar em Linux AMD64 e em macOS Apple Silicon, com as versões do Lima usadas hoje (`LIMA_TEST_VERSIONS`).
- **FR-003**: O workflow MUST usar somente a permissão `contents: read`, ações fixadas por *hash* de commit e as versões das ferramentas já fixadas no `release.yml`.
- **FR-004**: O workflow MUST NOT executar o SonarQube nem usar segredos; o gate do SonarQube continua local (`make verify`).
- **FR-005**: As versões das ferramentas e as dependências de sistema MUST ter uma única fonte, compartilhada com o `release.yml`, para que os dois não divirjam.
- **FR-006**: A documentação (`CONTRIBUTING.md`, `docs/release.md`, diagramas) MUST descrever o CI e o gate local que continua obrigatório.
- **FR-007**: O comportamento do produto e o código MUST permanecer inalterados.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Um push com falha proposital em `make check` é reprovado no workflow em Linux e, quando a falha é específica do macOS, também no job do macOS.
- **SC-002**: Nenhum job do workflow usa segredo ou permissão de escrita.
- **SC-003**: As versões de Go, `golangci-lint`, `govulncheck` e Lima do CI e do `release.yml` são idênticas.

## Assumptions

- A implementação segue o fluxo do Spec Kit (`/speckit.clarify`, `/speckit.plan`, `/speckit.tasks`) e só começa depois de a spec ser aprovada.
- O custo de minutos de runner do macOS foi considerado aceitável pelo responsável; se não for, o job do macOS pode rodar somente em pull requests para `main`. A decisão fica para a fase de planejamento.
- Pelo Princípio VIII e pela Governance, a criação do workflow exige um Constitution Check no `plan.md` e o registro, na `research.md`, da decisão de reativar o CI removido em `22df13e`.
