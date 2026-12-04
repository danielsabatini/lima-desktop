# Feature Specification: Monitoring Cards Layout

**Feature Branch**: `026-monitoring-cards`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Input**: Correção e redesenho visual do monitoramento entregue em [022-resource-monitoring](../022-resource-monitoring/spec.md), [023-monitoring-activity-history](../023-monitoring-activity-history/spec.md) e [024-instance-host-consumption](../024-instance-host-consumption/spec.md). Nos testes manuais, o checkbox **Enable host monitoring** não marcava de forma confiável e os valores ficavam sobrepostos (títulos sobre valores, seções sobre separadores). O responsável pediu cartões de monitoramento com as mesmas informações das imagens de referência: barras de uso para CPU, memória e armazenamento, grade 2×2 de taxas de disco e rede e uptime.

## Clarifications

### Session 2026-12-04

- Q: O que fazer com os campos da aba **Monitoring** que não aparecem nas imagens de referência (**Host CPU**, **Host memory** e **Host disk used** da instância, **Load average**, **Swap**, **Kernel**, **Network total** e **Last updated**)? → A: Remover de vez da interface.
- Q: Como tratar **Disk Read/Write** e **Network RX/TX** do computador, que não são coletados? → A: Ocultar no cartão do host até que uma especificação própria implemente essa coleta.
- Q: Onde fica o cabeçalho do cartão da instância (nome, sistema e estado)? → A: Na aba **Monitoring**, o nome, o estado e os recursos já aparecem no cabeçalho dos detalhes, logo acima; o cartão da aba não os repete, para preservar o espaço da altura fixa da `019`.

## Background

A `022` apresentou as métricas em grades textuais de três colunas, com rótulos sobrepostos por espaçamento negativo (`tightBox`, `compactBox`). A `023` tornou os títulos clicáveis (`metricTrigger`) e a `024` acrescentou o consumo no host. Com textos longos ou quebrados em duas linhas, os valores selecionáveis cobriam a área clicável dos títulos e as seções invadiam os separadores. Além disso, o checkbox de monitoramento embutia `*widget.Check` sem estender o widget base, e o Fyne não redesenhava o controle presente na árvore ao mudar o estado.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Toggle Monitoring Reliably (Priority: P1)

O usuário clica em **Enable host monitoring** (diálogo **Resources**), **Enable instance monitoring** (aba **Monitoring**) ou nos checkboxes de **Settings → Monitoring** e vê o controle marcado ou desmarcado imediatamente, com os demais controles sincronizados.

**Why this priority**: Sem um checkbox confiável, o monitoramento não pode ser habilitado.

**Independent Test**: Abrir **Resources**, clicar em **Enable host monitoring** e confirmar que o checkbox fica marcado e que **Settings → Monitoring** reflete o mesmo estado; repetir na aba **Monitoring**.

**Acceptance Scenarios**:

1. **Given** o monitoramento desabilitado, **When** o usuário clica no checkbox, **Then** o checkbox fica marcado e a coleta começa.
2. **Given** o estado alterado em um controle, **When** o usuário abre outro controle equivalente, **Then** ele mostra o mesmo estado sem disparar uma nova alteração.

---

### User Story 2 - Read Instance Usage at a Glance (Priority: P1)

O usuário abre a aba **Monitoring** de uma instância Linux em execução e lê o uso em barras, sem textos sobrepostos.

**Why this priority**: É o objetivo do monitoramento da instância.

**Independent Test**: Habilitar o monitoramento, aguardar duas coletas e confirmar as linhas **CPU**, **Memory** e **Storage** com barra, a grade **Disk read**, **Disk write**, **Network RX** e **Network TX** e a linha **Uptime**, sem sobreposição entre títulos e valores em `800 × 600` e `1024 × 768`, nos temas claro e escuro.

**Acceptance Scenarios**:

1. **Given** duas amostras coletadas, **When** o usuário observa a aba, **Then** vê:
   - **CPU ›**: percentual à direita, barra e `<N> vCPUs` abaixo;
   - **Memory ›**: `<used> / <total>` à direita, barra e `<available> available` abaixo;
   - **Storage**: uso do sistema de arquivos raiz no mesmo formato;
   - grade 2×2 com **Disk read ›**, **Disk write ›**, **Network RX ›** e **Network TX ›**;
   - **Uptime**.
2. **Given** a primeira amostra, **When** o usuário observa a aba, **Then** CPU e taxas mostram `Not available` e as barras ficam vazias, nunca `0`.
3. **Given** um título com `›`, **When** o usuário clica ou o aciona pelo teclado, **Then** abre o gráfico correspondente da `023`.

---

### User Story 3 - Read Host Usage at a Glance (Priority: P2)

O usuário abre **Resources** e lê o uso do computador em um cartão **Host overview** e o resumo das instâncias em um cartão **Instances summary**.

**Why this priority**: Visão consolidada do computador, já entregue em formato textual.

**Independent Test**: Habilitar **Host monitoring**, aguardar duas coletas e confirmar o cartão **Host overview** (sistema, arquitetura e CPUs lógicas no subtítulo; estado da coleta à direita; **CPU ›**, **Memory ›** e **Storage** com barras) e o cartão **Instances summary** (contagem no subtítulo; **Allocated vCPUs** e **Allocated memory** com barras, que ficam com a cor de alerta quando excedem o host; consumo agregado e instâncias medidas).

**Acceptance Scenarios**:

1. **Given** o monitoramento do host desabilitado, **When** o usuário abre **Resources**, **Then** o cartão do host mostra a nota de desabilitado e o resumo das instâncias continua visível.
2. **Given** recursos alocados acima da capacidade do host, **When** o usuário observa o resumo, **Then** a barra correspondente usa a cor de alerta e o texto mantém `exceeds host`.

### Edge Cases

- Valores longos (por exemplo `104.2 GiB / 233.9 GiB`) não invadem o título nem a linha seguinte.
- Instância parada, convidado não-Linux ou falha de coleta mantêm as mensagens de estado da `022`.
- Troca de tema atualiza as cores das barras e das molduras.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Os checkboxes de monitoramento MUST ser o widget nativo presente na árvore da interface, e atualizações programáticas MUST NOT disparar a ação de alteração.
- **FR-002**: Títulos clicáveis e valores MUST NOT se sobrepor, nem em área visível nem em área de clique.
- **FR-003**: A aba **Monitoring** MUST mostrar somente **CPU**, **Memory**, **Storage** (com barra e linha de detalhe), **Disk read**, **Disk write**, **Network RX**, **Network TX** e **Uptime**, mantendo o checkbox e o estado da coleta fixos acima da rolagem e a altura fixa da `019` (FR-008).
- **FR-004**: A aba **Monitoring** MUST NOT exibir **Host CPU**, **Host memory**, **Host disk used**, **Load average**, **Swap**, **Kernel**, **Network total** nem **Last updated**. Este requisito substitui os requisitos de exibição correspondentes da `022`, da `023` e da `024`.
- **FR-005**: O diálogo **Resources** MUST mostrar o cartão **Host overview** com **CPU**, **Memory** e **Storage** (armazenamento do Lima) e MUST NOT mostrar taxas de disco e rede do computador enquanto elas não forem coletadas.
- **FR-006**: O diálogo **Resources** MUST manter o resumo das instâncias da `022` e da `024` (alocação e consumo agregado) em um cartão **Instances summary**.
- **FR-007**: As barras MUST seguir o tema claro ou escuro e MUST usar a cor de alerta quando a alocação exceder o host.
- **FR-008**: Valores de memória e armazenamento MUST usar `<used> / <total>` em unidades IEC, com o espaço disponível na linha de detalhe.

### Key Entities

- **Usage row**: título (clicável ou não), valor à direita, barra de uso e linha de detalhe.
- **Metric tile**: título e valor em destaque, usado na grade 2×2.
- **Card**: moldura com cabeçalho (ícone, título, subtítulo e estado) e conteúdo.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Um clique no checkbox o deixa marcado na primeira tentativa, em 100% dos testes automatizados de **Resources** e da aba **Monitoring**.
- **SC-002**: Nenhum título clicável intersecta o retângulo do seu valor em `800 × 600` e `1024 × 768`, nos temas claro e escuro.
- **SC-003**: `make verify` aprovado, com SonarQube `PASSED`.

## Assumptions

- O consumo no host por instância continua calculado no domínio (`internal/inventory`) para o consumo agregado de **Resources**; apenas a exibição por instância é removida.
- A coleta de taxas de disco e rede do computador e o resumo de uso por instância na lista ficam para especificações próprias.

## Out of Scope

- Coleta de **Disk Read/Write** e **Network RX/TX** do computador.
- Resumo de uso abaixo de cada instância na lista e diálogo dedicado de monitoramento da instância.
- Remoção da coleta e do histórico de consumo no host por instância (`ChartInstanceHostCPU`, `ChartInstanceHostMemory`), que deixam de ser exibidos.
