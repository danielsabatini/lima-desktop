# Feature Specification: Documentation and Specification Consistency

**Feature Branch**: `035-docs-consistency`

**Created**: 2026-12-10

**Status**: Approved (2026-12-10)

**Input**: Uma avaliação da documentação do produto e dos artefatos em `specs/` encontrou divergências em relação à constituição, ao `CONTRIBUTING.md` e entre documentos. O responsável pediu: "corrija os problemas identificados".

## Clarifications

### Session 2026-12-10

- Q: Como tratar a falta do `plan.md` na `031-dead-code-cleanup`? → A: Criar um `plan.md` retroativo, identificado como tal, com o Constitution Check classificado pela evidência que já existe em `spec.md`, `tasks.md` e `validation.md`.
- Q: Como tratar a falta de `validation.md` na `026-monitoring-cards`, se os resultados não foram registrados na entrega? → A: Criar um `validation.md` retroativo que declara a ausência do registro original e cita somente a evidência verificável (tarefas, commits e validação das entregas seguintes), sem inventar resultados.
- Q: Como tratar a tarefa `T009` aberta na `016-settings-window`? → A: Mantê-la aberta, como registro fiel de que o `make sonar` não foi executado naquela entrega, e registrar em `validation.md` que o quality gate do SonarQube foi aprovado nas entregas seguintes, sobre o mesmo código.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Consistent Project Records (Priority: P1)

Quem mantém ou contribui com o projeto encontra em `specs/` os artefatos exigidos pela constituição para cada entrega, com status, títulos e registros coerentes.

**Why this priority**: A constituição classifica a falta do Constitution Check como violação de regra MUST.

**Independent Test**: Conferir que toda spec com implementação tem `plan.md` com Constitution Check, `validation.md` e status `Approved`, e que não há títulos com texto em português.

**Acceptance Scenarios**:

1. **Given** a `031-dead-code-cleanup`, **When** o mantenedor abre o diretório, **Then** encontra um `plan.md` retroativo com Constitution Check.
2. **Given** a `026-monitoring-cards`, **When** o mantenedor abre o diretório, **Then** encontra um `validation.md` que distingue a evidência registrada da não registrada.
3. **Given** a `001-instance-manager`, **When** o mantenedor lê a `spec.md`, **Then** o status é `Approved`.

### User Story 2 - Accurate Requirements for Users (Priority: P2)

O usuário que lê os requisitos do `README.md` sabe que o Lima 2.0.0 oficial não cria instâncias.

**Why this priority**: Evita uma instalação que parece suportada mas não cria instâncias.

**Independent Test**: Ler a tabela de requisitos do `README.md` e conferir que ela concorda com **Known Limitations** do `docs/user-guide.md`.

**Acceptance Scenarios**:

1. **Given** o `README.md`, **When** o usuário lê o requisito do Lima, **Then** encontra a recomendação do 2.0.1 ou posterior para criar instâncias.

### Edge Cases

- Uma correção não pode declarar como executada uma verificação que não foi registrada.
- Checklists retroativos avaliam a `spec.md` atual, não a da época da entrega.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A `031-dead-code-cleanup` MUST ter `plan.md` com Constitution Check, identificado como retroativo.
- **FR-002**: A `026-monitoring-cards` MUST ter `validation.md`, sem resultados que não tenham evidência.
- **FR-003**: A `spec.md` da `001-instance-manager` MUST ter status `Approved`, identificado como registro retroativo.
- **FR-004**: O `validation.md` da `016-settings-window` MUST registrar a situação da `T009`.
- **FR-005**: O `README.md` MUST indicar que criar instâncias exige Lima 2.0.1 ou posterior, conforme `docs/user-guide.md`.
- **FR-006**: As specs `029`, `030` e `031` MUST ter `checklists/requirements.md`.
- **FR-007**: Os títulos de `specs/` MUST estar inteiramente em inglês (Princípio IX).
- **FR-008**: O comportamento do produto e o código MUST permanecer inalterados.
- **FR-009**: A `029-global-monitoring-toggle` SHOULD ter nota em `docs/learning/` com os conceitos de Go e Fyne usados no código vigente (Princípio IX).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Toda spec com implementação tem `plan.md` com Constitution Check e `validation.md`.
- **SC-002**: Nenhuma `spec.md` tem status `Draft`.
- **SC-003**: Nenhum título de `specs/` contém caracteres acentuados do português.
- **SC-004**: Os links relativos dos arquivos `.md` versionados continuam íntegros.

## Assumptions

- As notas em `docs/learning/` são SHOULD. As entregas `030` e `031` só removem código e ficam sem nota.
- Nenhuma mudança visível ao usuário no aplicativo: o `CHANGELOG.md` não muda.
