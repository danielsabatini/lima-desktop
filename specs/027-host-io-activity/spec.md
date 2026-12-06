# Feature Specification: Host I/O Activity and Simple Monitoring Screens

**Feature Branch**: `027-host-io-activity`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Input**: Completar o cartão **Host overview** do diálogo **Resources** ([026-monitoring-cards](../026-monitoring-cards/spec.md)) com as taxas de leitura e escrita de disco e de recepção e transmissão de rede do computador hospedeiro, na mesma grade 2×2 já usada pela instância, e simplificar o monitoramento conforme a ideia inicial do responsável: um ícone abre uma tela com o cartão exatamente como nas imagens de referência (host em **Resources**; instância por um ícone na barra de ações, no lugar da aba **Monitoring**), sem gráficos, apenas com as barras de uso e o checkbox de habilitar.

## Clarifications

### Session 2026-12-04

- Q: Em quais sistemas a coleta deve funcionar nesta entrega? → A: Somente Linux, como a coleta atual do host da `022`. Em macOS e Windows a grade de I/O do host continua oculta.
- Q: Quais discos entram em **Disk read** e **Disk write**? → A: Todos os discos físicos inteiros do computador, sem partições e sem dispositivos virtuais ou empilhados, pela mesma regra do convidado da `023`.
- Q: Quais interfaces entram em **Network RX** e **Network TX**? → A: Somente interfaces físicas. Loopback, bridges, interfaces das VMs (`tap`, `vnet`), interfaces de containers (`veth`, `docker`, `podman`) e túneis/VPN (`tun`, `wg`) ficam de fora, porque seu tráfego já passa pela interface física.
- Q: Os títulos devem abrir gráficos de histórico? → A: Não. Nenhum gráfico: os cartões seguem exatamente as imagens, com títulos simples e apenas a barra de uso abaixo de CPU, Memory e Storage. Os gráficos sob demanda da `023` e da `024` e o campo **History retention** de **Settings → Monitoring** são removidos da interface.
- Q: Como chegar ao monitoramento da instância? → A: Por um ícone de monitoramento na barra de ações da instância, que abre uma nova tela com o cartão da imagem; a aba **Monitoring** é removida. A única diferença em relação às imagens é o checkbox de habilitar no topo de cada tela.
- Q: O cartão **Instances summary** continua em **Resources**? → A: Não. **Resources** mostra apenas o cartão **Host overview**, exatamente como a imagem.
- Q: A entrega fica toda na `027`? → A: Sim: I/O do host, remoção dos gráficos, tela da instância e simplificação de **Resources**.
- Q: Qual unidade usar para a rede? → A: `bps`–`Gbps` (SI), igual à rede da instância; disco em `B/s`–`GiB/s` (IEC).

## Background

A `022` coleta do computador CPU, memória e o armazenamento do Lima; a `023` coleta, dentro do convidado Linux, as taxas de disco e de rede, com regras contra contagem dupla. A `026` deixou a grade 2×2 de I/O oculta no cartão **Host overview** porque o computador não tinha essa coleta. Sem ela, o usuário não consegue comparar a atividade das VMs com a atividade total do computador.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Host Disk and Network Rates (Priority: P1)

Com **Host monitoring** habilitado em Linux, o usuário abre **Resources** e vê, no cartão **Host overview**, a grade **Disk read**, **Disk write**, **Network RX** e **Network TX** com as taxas atuais do computador.

**Why this priority**: É o objetivo da entrega e completa o cartão do host.

**Independent Test**: Habilitar **Host monitoring**, aguardar duas coletas, gerar leitura/escrita em disco e tráfego de rede e confirmar as quatro taxas; confirmar `Not available` na primeira coleta.

**Acceptance Scenarios**:

1. **Given** a primeira coleta, **When** o usuário observa o cartão, **Then** as quatro taxas mostram `Not available`, nunca `0`.
2. **Given** duas ou mais coletas, **When** o usuário observa o cartão, **Then** vê disco em `B/s`–`GiB/s` e rede em `bps`–`Gbps`, atualizados a cada coleta.
3. **Given** um disco com partições, discos virtuais (`loop`, `zram`) ou empilhados (`dm`, `md`), **When** a taxa é calculada, **Then** cada byte é contado uma única vez, pelo disco físico.
4. **Given** bridges, interfaces de VMs, containers ou VPN ativas, **When** a taxa de rede é calculada, **Then** somente interfaces físicas entram na soma.
5. **Given** macOS ou Windows, **When** o usuário abre **Resources**, **Then** a grade de I/O do host não aparece.

---

### User Story 2 - Simple Cards Without Charts (Priority: P1)

O usuário lê os cartões da aba **Monitoring** e de **Resources** exatamente como nas imagens de referência: títulos simples, valores e barras de uso, sem títulos clicáveis nem gráficos.

**Why this priority**: Pedido explícito do responsável para simplificar a interface.

**Independent Test**: Abrir a aba **Monitoring** e **Resources** com monitoramento habilitado e confirmar que nenhum título exibe `›` nem abre gráfico, e que **Settings → Monitoring** mostra apenas **Collection interval**.

**Acceptance Scenarios**:

1. **Given** os cartões de monitoramento, **When** o usuário clica em qualquer título, **Then** nada é aberto.
2. **Given** **Resources**, **When** o usuário abre a tela, **Then** vê somente o checkbox e o cartão **Host overview**, sem **Instances summary** e sem estado de coleta no cabeçalho.
3. **Given** **Settings → Monitoring**, **When** o usuário abre a seção, **Then** vê os dois interruptores e **Collection interval**, sem **History retention**.

---

### User Story 3 - Open the Instance Monitoring Screen from an Icon (Priority: P1)

O usuário seleciona uma instância, clica no ícone de monitoramento da barra de ações e vê a tela **Instance monitoring** com o checkbox **Enable instance monitoring** e o cartão da instância: ícone, nome, `<sistema> · <driver> · <N> vCPUs`, estado (`Running`, `Stopped`…), barras de **CPU**, **Memory** e **Storage**, grade **Disk read**, **Disk write**, **Network RX** e **Network TX** e **Uptime**.

**Why this priority**: É a ideia inicial do responsável e substitui a aba **Monitoring**, cuja altura fixa impedia ver o cartão inteiro.

**Independent Test**: Selecionar uma instância Linux em execução, clicar no ícone, habilitar o monitoramento, aguardar duas coletas e conferir o cartão; repetir com instância parada e não-Linux; confirmar que os detalhes mostram só **Overview**, **Storage** e **Network**.

**Acceptance Scenarios**:

1. **Given** uma instância selecionada, **When** o usuário clica no ícone de monitoramento, **Then** abre **Instance monitoring** com o cartão da instância; `Esc` ou **Close** fecham e devolvem o foco ao ícone.
2. **Given** a tela aberta e o monitoramento habilitado, **When** chegam novas coletas, **Then** os valores e o estado da instância são atualizados.
3. **Given** uma instância parada ou não-Linux, **When** a tela é aberta, **Then** o cabeçalho mostra o estado e a nota explica por que não há métricas do convidado, sem consultar a VM.
4. **Given** os detalhes da instância, **When** o usuário olha as abas, **Then** vê **Overview**, **Storage** e **Network**, sem **Monitoring**.

### Edge Cases

- Interface ou disco adicionado ou removido entre coletas: entra no cálculo só a partir da segunda coleta em que aparece; o que sumiu não gera taxa negativa.
- Contador reiniciado ou menor que o anterior (estouro, troca de dispositivo, suspensão): a amostra vira lacuna, nunca taxa negativa ou gigantesca.
- Relógio voltando ou intervalo zero entre coletas: lacuna.
- `/proc/diskstats` ou `/proc/net/dev` ilegíveis: `Not available`, sem afetar CPU, memória e armazenamento.
- Monitoramento do host desabilitado e reabilitado: a próxima coleta não calcula taxa a partir da amostra antiga.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Com **Host monitoring** habilitado em Linux, a aplicação MUST coletar, a cada ciclo da coleta do host, os contadores de bytes lidos e escritos dos discos e os de bytes recebidos e transmitidos das interfaces de rede.
- **FR-002**: A soma de disco MUST considerar somente discos físicos inteiros, excluindo partições, dispositivos virtuais (`loop`, `ram`, `zram`, `sr`, `fd`, `nbd`) e empilhados (`dm`, `md`).
- **FR-003**: A soma de rede MUST considerar somente interfaces físicas, excluindo loopback, bridges, interfaces de VMs, de containers e túneis/VPN.
- **FR-004**: As taxas MUST ser calculadas pela diferença entre duas coletas consecutivas válidas dividida pelo tempo decorrido, e MUST virar lacuna quando houver reinício de contador, relógio regressivo ou intervalo não positivo.
- **FR-005**: O cartão **Host overview** MUST mostrar a grade 2×2 **Disk read**, **Disk write**, **Network RX** e **Network TX** quando a coleta de I/O for suportada, e MUST ocultá-la quando não for.
- **FR-006**: Os cartões de monitoramento (aba **Monitoring** e **Resources**) MUST NOT ter títulos clicáveis nem gráficos; **Settings → Monitoring** MUST NOT exibir **History retention**. Este requisito substitui os requisitos de gráficos sob demanda da `023` (FR-011, FR-012) e da `024` (FR-013) e a edição da retenção da `023` (FR-013, FR-014).
- **FR-007**: Unidades: disco em `B/s`–`GiB/s` (IEC) e rede em `bps`–`Gbps` (SI), iguais às da instância.
- **FR-008**: Com **Host monitoring** desabilitado, a aplicação MUST NOT ler os contadores de I/O do host.
- **FR-009**: A barra de ações da instância MUST ter um ícone de monitoramento, sempre disponível, que abre a tela modal **Instance monitoring** da instância selecionada com o checkbox **Enable instance monitoring** e o cartão da User Story 3.
- **FR-010**: Os detalhes da instância MUST NOT ter a aba **Monitoring**. Este requisito substitui a aba definida pela `022` e mantida pela `023`, `024` e `026`.
- **FR-011**: **Resources** MUST mostrar somente o checkbox **Enable host monitoring** e o cartão **Host overview**, sem **Instances summary** e sem estado da coleta no cabeçalho. Este requisito substitui o resumo de instâncias da `022` e o consumo agregado da `024` na interface.
- **FR-012**: Falhas de coleta MUST continuar visíveis como nota no cartão (host e instância).

### Non-Functional Requirements

- **NFR-001 (Security)**: Leitura somente de arquivos do kernel, sem privilégios elevados, sem executar comandos externos e sem novas dependências.
- **NFR-002 (Cost)**: A coleta de I/O MUST fazer parte do mesmo ciclo da coleta do host, sem novo temporizador.
- **NFR-003 (Testability)**: Filtragem de discos e interfaces e cálculo de taxas MUST ser testáveis sem Lima e sem Fyne, a partir de conteúdos fixos.
- **NFR-004 (Portability)**: O código MUST compilar em macOS e Windows, com a coleta marcada como não suportada.

### Key Entities

- **Host I/O counters**: bytes lidos e escritos somados dos discos físicos e bytes recebidos e transmitidos somados das interfaces físicas, com indicação de suporte e de validade.
- **Host I/O rates**: taxas de leitura, escrita, recepção e transmissão, cada uma conhecida ou não.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes com conteúdos fixos, partições, dispositivos virtuais/empilhados e interfaces não físicas são excluídos.
- **SC-002**: Em 100% dos cenários de reinício de contador, relógio regressivo, disco ou interface adicionados ou removidos, nenhuma taxa negativa é exibida.
- **SC-003**: Com duas coletas, as quatro taxas aparecem no cartão do host, e nenhum cartão abre gráfico.
- **SC-005**: O ícone de monitoramento abre a tela da instância em um clique, e os detalhes têm três abas.
- **SC-004**: `make verify` aprovado, com SonarQube `PASSED`, e telas sem sobreposição em `800 × 600` e `1024 × 768`, nos temas claro e escuro.

## Assumptions

- O ambiente validado continua Linux AMD64; o kernel expõe `/proc/diskstats`, `/proc/net/dev` e `/sys`.
- O intervalo de coleta é o de **Settings → Monitoring** (`023`).

## Out of Scope

- Coleta de I/O do host em macOS e Windows.
- Taxas por disco ou por interface; a entrega mostra somente os totais.
- Resumo de uso por instância na lista de VMs.
- Limpeza do domínio e da coleta que deixaram de ser exibidos: histórico em memória e retenção (`023`), consumo no host por instância e agregado (`024`). Continuam calculados sem exibição até uma entrega dedicada.
