# Feature Specification: Documentation and Specification Consistency Review

**Feature Branch**: `038-docs-consistency-review`

**Created**: 2026-12-11

**Status**: Approved (2026-12-11)

**Input**: Uma nova avaliação da documentação do produto e dos artefatos em `specs/`, posterior à [035-docs-consistency](../035-docs-consistency/spec.md), encontrou divergências em relação à constituição, ao `AGENTS.md`, ao código e entre documentos. O responsável pediu: "faça as correções".

## Clarifications

### Session 2026-12-11

- Q: Como classificar o uso justificado de arquivos internos do Lima (Princípio IV, NON-NEGOTIABLE)? → A: Como **Conforme**, com evidência apontando para a justificativa no `research.md`; o próprio Princípio IV admite o uso com justificativa documentada, e a Governance não admite exceção a princípio NON-NEGOTIABLE.
- Q: Como tratar a remoção do `.github/workflows/ci.yml` (commit `22df13e`)? → A: Registrar a remoção nas specs afetadas e apontar os gates vigentes (`make verify` local e `release.yml`); uma spec de CI por push ou pull request fica fora do escopo.
- Q: Qual o nome do atalho no `.dmg`? → A: **Applications**, que é o nome criado por `scripts/package-macos-dmg.sh`.
- Q: Qual a data da versão `0.1.0` no `CHANGELOG.md`? → A: A da tag `v0.1.0`, 2026-12-06.
- Q: IDs de requisitos e tarefas fora de ordem devem ser renumerados? → A: Não; renumerar quebraria referências entre artefatos e commits.
- Q: Como corrigir registros históricos? → A: Com notas datadas de encerramento ou de supersessão que apontam para esta spec, sem reescrever o que foi registrado e sem declarar resultados sem evidência.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Traceable and Compliant Records (Priority: P1)

Quem mantém ou contribui com o projeto encontra em `specs/` registros rastreáveis e Constitution Checks completos, classificados somente com as categorias da constituição e com evidência permanente.

**Why this priority**: A constituição classifica violações de regras MUST (rastreabilidade, exceção a princípio NON-NEGOTIABLE, Constitution Check sem evidência) como `CRITICAL`.

**Independent Test**: Conferir que nenhum `plan.md` classifica uma obrigação como exceção ou desvio, que nenhuma evidência aponta para `.workspace/` e que toda alteração de código da `037` tem tarefa.

**Acceptance Scenarios**:

1. **Given** a `037-macos-dmg-release`, **When** o mantenedor procura a correção de foco em `disk_dialog.go` e `network_dialog.go`, **Then** encontra uma tarefa e um Constitution Check coerentes com ela.
2. **Given** um `plan.md` que usa arquivo interno do Lima, **When** o mantenedor lê o Constitution Check, **Then** encontra o Princípio IV como `Conforme`, com a justificativa do `research.md`.
3. **Given** a `001-instance-manager`, **When** o mantenedor lê sobre o CI, **Then** encontra o registro da remoção e os gates vigentes.

### User Story 2 - Closed and Superseded Records (Priority: P2)

Quem lê uma spec antiga sabe quais requisitos foram substituídos por specs posteriores e quais validações ficaram pendentes ou foram encerradas.

**Why this priority**: Sem as notas, requisitos MUST revogados parecem vigentes e validações pendentes parecem esquecidas.

**Independent Test**: Ler `022` a `024`, `036` e as validações com pendências e encontrar nota de supersessão ou de encerramento.

**Acceptance Scenarios**:

1. **Given** a `036-macos-support`, **When** o mantenedor lê o `validation.md`, **Then** encontra o encerramento com a evidência da `037`.
2. **Given** a `022-resource-monitoring`, **When** o mantenedor lê a spec, **Then** sabe que a `026`, a `027`, a `029` e a `030` substituíram parte dela.

### User Story 3 - Accurate Product Documentation (Priority: P3)

O usuário e o contribuidor encontram na documentação do produto informações que correspondem ao código e às releases publicadas.

**Why this priority**: O Princípio IX exige que a documentação reflita o comportamento implementado.

**Independent Test**: Conferir o caminho de log do macOS, os links do `CHANGELOG.md`, o nome do atalho do `.dmg` e os caminhos citados em `docs/learning/`.

**Acceptance Scenarios**:

1. **Given** um usuário de macOS, **When** procura o log no `docs/user-guide.md`, **Then** encontra `~/Library/Logs/lima-desktop`.
2. **Given** uma nota em `docs/learning/`, **When** o leitor abre um caminho citado, **Then** o arquivo existe.

### Edge Cases

- Uma correção não pode declarar como executada uma verificação que não foi registrada; sem evidência, a pendência permanece explícita.
- Menções a `.workspace/` que só descrevem onde um experimento ocorreu permanecem; somente evidências de Constitution Check e de validação deixam de apontar para lá.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A `037` MUST registrar em `tasks.md` a correção de foco em `disk_dialog.go` e `network_dialog.go`, e o `plan.md` MUST ser coerente com ela.
- **FR-002**: Nenhuma tarefa concluída MUST declarar atendido um critério de sucesso sem evidência; o SC-001 da `037` MUST permanecer pendente até a `T007`.
- **FR-003**: Os Constitution Checks MUST usar somente as categorias `Conforme`, `N/A` e `Não conforme`; o uso justificado de arquivo interno do Lima MUST ser `Conforme`.
- **FR-004**: Os Constitution Checks das specs `003` a `007`, `020` e `021` MUST classificar todos os princípios, com evidência.
- **FR-005**: Nenhuma evidência de Constitution Check ou de validação MUST apontar para `.workspace/` (AGENTS.md 4.11).
- **FR-006**: As specs `001` e `036` MUST registrar a remoção do CI e os gates vigentes.
- **FR-007**: Validações com pendência (`022`, `023`, `024`, `025`, `032`, `034`, `036`) MUST ter nota de encerramento que separa o que tem evidência do que continua pendente.
- **FR-008**: Specs que substituem requisitos de specs anteriores MUST declarar a substituição, e as specs `022` a `024` MUST indicar que foram parcialmente substituídas.
- **FR-009**: Caminhos de código citados em `tasks.md` e `plan.md` que não existem MUST receber nota com o caminho real ou o rastro da remoção.
- **FR-010**: As notas em `docs/learning/` MUST citar somente arquivos e símbolos existentes.
- **FR-011**: `docs/user-guide.md`, `docs/release.md`, `CHANGELOG.md`, `SECURITY.md` e `docs/diagrams/` MUST corresponder ao código, aos scripts e às tags publicadas.
- **FR-012**: Critérios de sucesso e requisitos não funcionais sem rastreamento MUST ser ligados a tarefas ou evidências existentes.
- **FR-013**: O comportamento do produto e o código MUST permanecer inalterados.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Nenhum `plan.md` contém as classificações "Exceção" ou "Desvio aprovado".
- **SC-002**: Nenhum `plan.md` ou `validation.md` usa caminho em `.workspace/` como evidência.
- **SC-003**: Todo caminho de código citado em `docs/learning/` existe.
- **SC-004**: Os links relativos dos arquivos `.md` versionados continuam íntegros.
- **SC-005**: Somente arquivos `.md` e `.mmd` são alterados.

## Assumptions

- Nenhuma mudança visível ao usuário no aplicativo; as correções no `CHANGELOG.md` só ajustam registros existentes e não criam entrada nova.
- A criação de CI por push ou pull request e um amendment da constituição sobre a classificação de arquivos internos ficam fora do escopo.
