# Feature Specification: Instance List Usage Summary

**Feature Branch**: `028-instance-list-usage`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Input**: Mostrar na lista de instâncias, abaixo de cada VM, o uso de **CPU**, **Memory** e **Storage** com percentual e barra, como na imagem de referência, para identificar uma VM com problema sem abrir cada uma. Acima da lista, a contagem de instâncias em execução e paradas.

## Clarifications

### Session 2026-12-04

- Q: De onde vêm os valores? → A: Medidos pelo computador, sem SSH, para todas as VMs em execução (inclusive não-Linux): **CPU** = uso dos processos da VM no computador sobre as vCPUs configuradas; **Memory** = memória que a VM ocupa no computador sobre a memória configurada; **Storage** = espaço que a VM ocupa no disco do computador sobre o tamanho configurado do disco. Os valores podem diferir do que o sistema dentro da VM informa.
- Q: Qual monitoramento habilita o resumo? → A: **Host monitoring**, o mesmo checkbox de **Resources** e de **Settings → Monitoring**.
- Q: Mostrar a contagem acima da lista? → A: Sim: `<N> instances · <R> running · <S> stopped`, com `running` em verde.
- Q: Cores das barras? → A: Cor padrão abaixo de 80%, amarelo a partir de 80% e vermelho a partir de 90%.

## Background

A `024` atribui a cada VM em execução os processos que ela usa no computador (por arquivos PID validados do Lima, sem heurística por nome) e calcula CPU e memória no host; a `027` deixou de exibir esses valores. A `022` mede o espaço que o diretório de uma instância ocupa no disco. Juntos, esses dados permitem um resumo barato por VM, sem entrar em cada uma.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Spot a Busy Instance in the List (Priority: P1)

Com **Host monitoring** habilitado, o usuário olha a lista e vê, abaixo de cada VM em execução, **CPU**, **Memory** e **Storage** com percentual e barra; a barra fica amarela ou vermelha quando o uso é alto.

**Why this priority**: É o objetivo da entrega.

**Independent Test**: Habilitar **Host monitoring** com três VMs em execução e uma parada, aguardar duas coletas e conferir os percentuais, as cores a partir de 80% e 90% e `—` na VM parada.

**Acceptance Scenarios**:

1. **Given** **Host monitoring** habilitado e duas coletas, **When** o usuário olha uma VM em execução, **Then** vê `CPU <n>%`, `Memory <n>%` e `Storage <n>%`, cada um com barra.
2. **Given** um valor a partir de 80% ou de 90%, **When** a linha é exibida, **Then** a barra fica amarela ou vermelha.
3. **Given** uma VM parada, ou uma VM cujo uso não pôde ser medido, **When** a linha é exibida, **Then** os valores mostram `—` com barras vazias.
4. **Given** a primeira coleta, **When** a linha é exibida, **Then** **CPU** mostra `—` até a segunda coleta, nunca `0%`.
5. **Given** **Host monitoring** desabilitado, **When** o usuário olha a lista, **Then** as linhas ficam como hoje, sem o resumo.

---

### User Story 2 - See How Many Instances Are Running (Priority: P2)

Acima da lista, o usuário vê `<N> instances · <R> running · <S> stopped`.

**Why this priority**: Contexto rápido do inventário, independente do monitoramento.

**Independent Test**: Com quatro instâncias, três em execução, conferir `4 instances · 3 running · 1 stopped`; iniciar ou parar uma e conferir a atualização.

**Acceptance Scenarios**:

1. **Given** o inventário carregado, **When** o usuário olha a lista, **Then** vê a contagem, com `running` em verde.
2. **Given** uma instância muda de estado, **When** o inventário é atualizado, **Then** a contagem acompanha.

### Edge Cases

- Uso de CPU acima das vCPUs configuradas (sobrecarga do QEMU): o percentual é limitado a 100%.
- vCPUs, memória ou disco configurados desconhecidos: o valor correspondente mostra `—`.
- Medição parcial ou estimada da `024`: o percentual é exibido normalmente.
- Instância iniciando, parando ou com erro: `—` até haver medição válida.
- Lista com muitas instâncias: a coleta continua num único ciclo, sem SSH.
- Janela em `800 × 600` e `1024 × 768`, temas claro e escuro: linhas sem sobreposição e botões da linha preservados.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Com **Host monitoring** habilitado, a aplicação MUST manter, para cada instância em execução, o uso de CPU e memória no computador já calculado pela `024` e o espaço ocupado pelo diretório da instância no disco, a cada ciclo da coleta do host.
- **FR-002**: **CPU** MUST ser o equivalente em CPUs usado pela VM dividido pelas vCPUs configuradas, limitado a 100%.
- **FR-003**: **Memory** MUST ser a memória ocupada pela VM no computador dividida pela memória configurada, limitada a 100%.
- **FR-004**: **Storage** MUST ser o espaço ocupado pelo diretório da instância no disco dividido pelo tamanho configurado do disco, limitado a 100%.
- **FR-005**: Cada linha da lista MUST mostrar, abaixo dos dados atuais, **CPU**, **Memory** e **Storage** com percentual inteiro e barra, somente com **Host monitoring** habilitado.
- **FR-006**: Valores desconhecidos, VMs paradas e VMs sem medição MUST mostrar `—` com barra vazia.
- **FR-007**: As barras MUST usar a cor padrão abaixo de 80%, amarelo a partir de 80% e vermelho a partir de 90%.
- **FR-008**: Acima da lista, a aplicação MUST mostrar `<N> instances · <R> running · <S> stopped`, com `running` em verde, independentemente do monitoramento.
- **FR-009**: A coleta MUST NOT executar comandos nas VMs nem exigir privilégios elevados.

### Non-Functional Requirements

- **NFR-001 (Cost)**: Sem novo temporizador: tudo ocorre no ciclo da coleta do host.
- **NFR-002 (Testability)**: Cálculo dos percentuais e limites de cor testáveis sem Lima e sem Fyne.
- **NFR-003 (Portability)**: Onde a `024` não suporta a atribuição de processos, **CPU** e **Memory** mostram `—`.

### Key Entities

- **Instance usage**: percentuais de CPU, memória e armazenamento de uma instância, cada um conhecido ou não.
- **Instance counts**: total, em execução e paradas.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Com duas coletas, 100% das VMs em execução com medição mostram os três percentuais na lista.
- **SC-002**: 100% dos testes de limite de cor passam (79% padrão, 80% amarelo, 90% vermelho).
- **SC-003**: Nenhuma consulta às VMs é feita para o resumo.
- **SC-004**: `make verify` aprovado, com SonarQube `PASSED`, e lista sem sobreposição em `800 × 600` e `1024 × 768`, nos temas claro e escuro.

## Assumptions

- A atribuição de processos da `024` continua validada em Linux AMD64 com QEMU.
- O espaço ocupado conta o diretório da instância (disco raiz), sem discos adicionais, como na `022`.

## Out of Scope

- Métricas de dentro das VMs na lista.
- Ordenação ou filtro da lista por uso.
- Histórico ou gráficos.
