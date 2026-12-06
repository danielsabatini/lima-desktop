# Feature Specification: Global Monitoring Toggle

**Feature Branch**: `029-global-monitoring-toggle`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Input**: Nos testes manuais, os checkboxes **Enable host monitoring** e **Enable instance monitoring** dentro de **Resources** e de **Instance monitoring** davam a impressão de uma configuração por tela ou por VM, embora a habilitação seja global. O responsável pediu: habilitar somente em **Settings → Monitoring**; destacar os botões de monitoramento em verde escuro quando habilitados, como **Snapshots**; e corrigir o layout quebrado de **Settings → Monitoring**.

## Clarifications

### Session 2026-12-04

- Q: A habilitação passa a ser por VM? → A: Não. Continua global, em **Settings → Monitoring**.
- Q: Como mostrar que o monitoramento está habilitado? → A: O botão de monitoramento da barra de ações fica verde escuro quando **Instance monitoring** está habilitado e verde claro quando não; o botão **Resources** da barra superior fica verde escuro quando **Host monitoring** está habilitado e sem fundo quando não.
- Q: Qual padrão usar para os botões de ícone, que tinham fundo verde claro na barra da VM e nenhum fundo na barra superior? → A: Sem fundo em todos: ícone escuro quando disponível, cinza quando indisponível e verde escuro quando a função está ligada (snapshots existentes, monitoramento habilitado). Verde claro fica só para a opção selecionada (tema). Delete, Start, Stop e Restart mantêm as cores próprias, e os botões com texto (Shell, Console, Display, CLI) não mudam.
- Q: O que as telas mostram com o monitoramento desabilitado? → A: O cartão com o cabeçalho e, logo abaixo, no lugar das métricas, a nota `<Kind> monitoring is disabled. Enable it in Settings.` e o botão **Open Settings**, que abre **Settings** na seção **Monitoring**.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Enable Monitoring in One Place (Priority: P1)

O usuário abre **Resources** ou **Instance monitoring** com o monitoramento desabilitado, lê a nota no cartão, clica em **Open Settings** e habilita o monitoramento em **Settings → Monitoring**.

**Why this priority**: Deixa claro que a habilitação é global e libera espaço nas telas.

**Independent Test**: Com o monitoramento desabilitado, abrir cada tela, conferir a nota e o botão, clicar em **Open Settings** e conferir que **Settings** abre na seção **Monitoring**; habilitar e conferir as métricas.

**Acceptance Scenarios**:

1. **Given** o monitoramento desabilitado, **When** o usuário abre a tela, **Then** vê o cabeçalho do cartão, a nota e **Open Settings**, sem checkbox e sem métricas.
2. **Given** a nota, **When** o usuário clica em **Open Settings**, **Then** a tela fecha e **Settings** abre na seção **Monitoring**.
3. **Given** o monitoramento habilitado, **When** o usuário abre a tela, **Then** vê as métricas, sem a nota.

---

### User Story 2 - See at a Glance Whether Monitoring Is On (Priority: P2)

O usuário vê pela cor dos botões de monitoramento se cada tipo está habilitado.

**Independent Test**: Alternar **Host monitoring** e **Instance monitoring** em **Settings** e conferir as cores; reabrir o app e conferir que as cores refletem as preferências salvas.

**Acceptance Scenarios**:

1. **Given** **Instance monitoring** habilitado, **When** o usuário olha a barra de ações, **Then** o botão de monitoramento fica verde escuro, como **Snapshots** com snapshots; desabilitado, verde claro.
2. **Given** **Host monitoring** habilitado, **When** o usuário olha a barra superior, **Then** **Resources** fica verde escuro; desabilitado, sem fundo.

---

### User Story 3 - Readable Monitoring Settings (Priority: P2)

O usuário abre **Settings → Monitoring** e vê os checkboxes com suas descrições, o campo **Collection interval** compacto com **Apply** ao lado e a mensagem de validação sem sobrepor outros textos.

**Acceptance Scenarios**:

1. **Given** um intervalo inválido, **When** o usuário clica em **Apply**, **Then** a mensagem aparece ao lado do botão, sem sobrepor a legenda.

### Edge Cases

- Outro diálogo aberto ao clicar em **Open Settings**: a tela atual fecha antes de **Settings** abrir.
- Janela em `800 × 600` e `1024 × 768`, temas claro e escuro.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: **Resources** e **Instance monitoring** MUST NOT ter checkboxes de habilitação; a habilitação MUST ficar somente em **Settings → Monitoring**. Este requisito substitui o checkbox das telas definido na `026`, na `027` e no `028`.
- **FR-002**: Com o monitoramento desabilitado, o cartão MUST mostrar, abaixo do cabeçalho e no lugar das métricas, `Host monitoring is disabled. Enable it in Settings.` ou `Instance monitoring is disabled. Enable it in Settings.` e o botão **Open Settings**.
- **FR-003**: **Open Settings** MUST fechar a tela atual e abrir **Settings** na seção **Monitoring**.
- **FR-004**: O botão de monitoramento da instância MUST usar o destaque principal quando **Instance monitoring** está habilitado e nenhum fundo quando não; **Resources** MUST usar o destaque principal quando **Host monitoring** está habilitado e o baixo quando não, inclusive ao iniciar com preferências salvas.
- **FR-006**: Os botões de ícone da barra de ações da instância (proteção, Edit, Clone, Snapshots e monitoramento) MUST seguir o padrão da barra superior: sem fundo, ícone cinza quando indisponível e destaque principal quando a função está ligada. Delete, Start, Stop e Restart mantêm suas cores.
- **FR-005**: **Settings → Monitoring** MUST agrupar cada checkbox com sua descrição e mostrar **Collection interval** com **Apply** e a mensagem de validação na mesma linha, sem sobreposição; as descrições MUST dizer que as configurações valem para todas as telas de monitoramento.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Nenhuma tela de monitoramento contém checkbox de habilitação.
- **SC-002**: **Open Settings** abre **Settings** na seção **Monitoring** em 100% dos testes.
- **SC-003**: As cores dos botões refletem o estado em 100% dos testes, inclusive após reabrir o app, e os botões de ícone das duas barras usam o mesmo padrão.
- **SC-004**: `make verify` aprovado, com SonarQube `PASSED`, e telas sem sobreposição em `800 × 600` e `1024 × 768`, nos temas claro e escuro.

## Out of Scope

- Habilitação por VM.
