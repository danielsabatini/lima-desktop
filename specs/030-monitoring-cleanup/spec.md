# Feature Specification: Monitoring Cleanup

**Feature Branch**: `030-monitoring-cleanup`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Input**: Depois da `026`–`029`, o monitoramento passou a exibir somente os cartões de **Resources** e **Instance monitoring** e o resumo da lista de instâncias. O responsável pediu: "faça todas as limpezas, não vamos manter nada que não é utilizado". Esta entrega remove a coleta, o cálculo, o estado e as preferências que não chegam mais à interface.

## Clarifications

### Session 2026-12-04

- Q: Até onde vai a limpeza? → A: Tudo o que o monitoramento calcula ou coleta e não aparece na interface, em todas as camadas (coleta no convidado, leitura de processos no computador, domínio, preferências e UI).
- Q: A limpeza inclui código sem uso fora do monitoramento? → A: Não; fica fora do escopo e é listado para decisão do responsável.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Same Screens With Less Work (Priority: P1)

O usuário usa **Resources**, **Instance monitoring**, a lista de instâncias e **Settings → Monitoring** exatamente como na `029`, enquanto o aplicativo deixa de coletar, calcular e guardar dados que não mostra.

**Why this priority**: Menos leitura no convidado e no computador, menos memória e menos código para manter (Princípio II).

**Independent Test**: Comparar as telas e os testes de UI da `029` com os desta entrega: mesmo conteúdo visível; o comando do convidado deixa de ler load, kernel e swap; nenhuma série de histórico é guardada.

**Acceptance Scenarios**:

1. **Given** o monitoramento habilitado, **When** o usuário usa as telas, **Then** vê os mesmos valores da `029`.
2. **Given** uma coleta no convidado, **When** o comando roda, **Then** lê somente CPU, memória, uptime, sistema de arquivos raiz, discos e rede.
3. **Given** **Host monitoring** habilitado, **When** o ciclo do host roda, **Then** a leitura de processos serve somente ao resumo da lista, sem consumo agregado nem classificação de precisão.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST NOT manter histórico de métricas nem janela de retenção; **Settings** e as preferências MUST guardar somente os interruptores e o intervalo de coleta. Substitui o histórico da `023` (FR-007–FR-015).
- **FR-002**: A coleta no convidado MUST ler somente CPU agregada e número de vCPUs, memória, uptime, sistema de arquivos raiz, discos e interfaces de rede. Remove load average, swap, kernel e CPU por vCPU (`022`, `023`).
- **FR-003**: A rede do convidado MUST calcular somente as taxas; os totais desde o boot deixam de ser calculados (`023`).
- **FR-004**: O monitoramento da instância MUST NOT ler processos no computador nem medir o diretório da instância selecionada; isso fica restrito ao resumo da lista, com **Host monitoring** (`022` **Host disk used**, `024` consumo da instância selecionada).
- **FR-005**: O domínio MUST NOT calcular consumo agregado das instâncias, resumo de alocação nem classificação de precisão (`Exact`, `Partial`, `Estimated`); a leitura de processos MUST informar somente se a memória foi medida (`024`).
- **FR-006**: A interface MUST permanecer igual à da `029`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Nenhuma função, tipo, campo ou constante do monitoramento sem uso no código de produção (verificado com `deadcode` e revisão).
- **SC-002**: Testes de UI da `029` continuam passando sem mudança de comportamento visível.
- **SC-003**: `make verify` aprovado, com SonarQube `PASSED`.

## Out of Scope

- Código sem uso fora do monitoramento apontado pelo `deadcode` (`inventory.Check`, `Tracker.DiskOperation`, `Store.Presence`, `ForwardedPort.Loopback`, `DisplaySession.String` e auxiliares de teste em código de produção da UI).
