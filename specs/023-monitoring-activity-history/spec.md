# Feature Specification: Monitoring Activity, History Charts and Collection Settings

**Feature Branch**: `023-monitoring-activity-history`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Supersession** *(não normativa; nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md))*: Parcialmente substituída por [026](../026-monitoring-cards/spec.md) (FR-004: **Network total** e demais campos removidos da aba **Monitoring**), [027](../027-host-io-activity/spec.md) (FR-006: gráficos sob demanda do FR-011 e do FR-012 e edição da retenção do FR-013 e do FR-014 desta spec; FR-010: aba **Monitoring**) e [030](../030-monitoring-cleanup/spec.md) (FR-001: histórico do FR-007 ao FR-015; FR-002: CPU por vCPU; FR-003: totais de rede). Arquivos como `internal/ui/chart_*.go` e `internal/inventory/monitoring_history.go` foram removidos nos commits `53a0097` (`027`) e `49a46e8` (`030`).

**Input**: Segunda fatia (de 3) da funcionalidade Resource Monitoring do Lima Desktop: adicionar taxas de atividade de armazenamento (leitura/escrita em IEC bytes/s) e de rede (RX/TX em bits/s e volumes acumulados em IEC bytes) na aba **Monitoring**, manter histórico temporal limitado em memória (sem persistência), abrir gráficos temporais em diálogo separado ao clicar (ou acionar por teclado) nas métricas da VM (incluindo detalhamento por vCPU) e do Host, e expandir **Settings → Monitoring** com configuração persistida de intervalo de coleta e janela de retenção do histórico.

## Clarifications

### Session 2026-12-03

- Q: Como devem ser apresentados os gráficos temporais sem comprometer a altura fixa da aba **Monitoring** (`019`, `022`)? → A: A aba **Monitoring** e o diálogo **Resources** mantêm apresentação textual limpa; clicar (ou acionar por teclado) sobre uma métrica suportada abre um diálogo modal separado exibindo o gráfico temporal daquela métrica (e, para CPU da VM, o detalhamento por vCPU).
- Q: Quais unidades devem ser usadas para taxas de disco e de rede? → A: Armazenamento (leitura/escrita) utiliza unidades IEC de bytes por segundo (`B/s`, `KiB/s`, `MiB/s`, `GiB/s`); rede (RX/TX) utiliza unidades decimais de bits por segundo (`bps`, `kbps`, `Mbps`, `Gbps`), enquanto volumes acumulados de rede utilizam unidades IEC de bytes (`B`, `KiB`, `MiB`, `GiB`, `TiB`).
- Q: Quais valores padrão e limites seguros devem reger intervalo de coleta e janela de retenção? → A: Padrões de **5 segundos** para o intervalo de coleta (faixa permitida de **2 s a 60 s**) e **15 minutos** para a janela de retenção (faixa permitida de **5 min a 60 min**), com teto máximo de amostras em memória para impedir crescimento ilimitado mesmo na combinação de menor intervalo e maior retenção.
- Q: O que continua fora desta entrega? → A: Atribuição de CPU e memória do host por processos da instância e consumo agregado efetivo das instâncias permanecem reservados para a especificação `024`.

## Background

A entrega [022-resource-monitoring](../022-resource-monitoring/spec.md) introduziu o monitoramento local somente leitura e desabilitado por padrão, exibindo o retrato atual do host no diálogo **Resources**, as métricas atuais do convidado Linux selecionado (CPU %, load average, memória, swap, disco raiz, kernel, uptime e espaço real no host) na aba **Monitoring**, e os dois interruptores independentes em **Settings → Monitoring** com intervalo fixo de 5 segundos.

Com a fundação já integrada em `dev`, esta segunda entrega complementa o monitoramento operacional em três frentes sem introduzir agentes nas VMs, privilégios elevados nem bancos de dados:
1. visibilidade de atividade de I/O de armazenamento e de tráfego de rede dentro do convidado Linux selecionado;
2. histórico recente em memória com gráficos temporais sob demanda ao clicar nas métricas (preservando o encaixe limpo da aba **Monitoring** e do diálogo **Resources**);
3. configurabilidade segura do intervalo de coleta e da janela de retenção em **Settings → Monitoring**.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Guest Storage and Network Activity Rates (Priority: P1)

O usuário acompanha, diretamente na aba **Monitoring** da instância Linux selecionada em execução, as taxas atuais de leitura e escrita de armazenamento e as taxas de recebimento (RX) e transmissão (TX) de rede junto aos volumes acumulados transferidos, distinguindo claramente amostras iniciais indisponíveis de atividade igual a zero.

**Why this priority**: Permite identificar rapidamente se uma máquina virtual está limitada por I/O de disco ou saturando tráfego de rede, fechando a visão textual operacional das quatro dimensões clássicas (CPU, memória, disco e rede).

**Independent Test**: Com monitoramento de instâncias habilitado em uma instância Linux em execução selecionada, gerar leitura/escrita em disco e tráfego de rede na VM; confirmar que na 1ª amostra as taxas aparecem como `Not available` (enquanto volumes acumulados de rede com referência temporal aparecem assim que disponíveis) e que a partir da 2ª amostra as taxas de disco aparecem em `B/s`–`GiB/s` (sem duplicar disco e partição) e as taxas de rede em `bps`–`Gbps` (excluindo loopback e interfaces de container/bridge).

**Acceptance Scenarios**:

1. **Given** o monitoramento de instâncias habilitado em uma instância Linux `Running` selecionada na 1ª amostra após início ou seleção, **When** o usuário observa a aba **Monitoring**, **Then** as taxas de leitura/escrita de armazenamento e as taxas RX/TX de rede aparecem como `Not available` (nunca `0 B/s` ou `0 bps`), enquanto os volumes acumulados de rede aparecem assim que obtidos com indicação clara de que se referem ao acumulado desde a inicialização da interface/instância.
2. **Given** duas ou mais amostras válidas coletadas na instância Linux selecionada, **When** o usuário observa a aba **Monitoring**, **Then** vê:
   - **Storage I/O**: taxa de leitura e taxa de escrita em unidades IEC de bytes por segundo (`B/s`, `KiB/s`, `MiB/s`, `GiB/s`), contabilizando dispositivos de bloco sem duplicar operações entre dispositivos e suas partições;
   - **Network I/O**: taxa de recebimento (RX) e taxa de transmissão (TX) em unidades decimais de bits por segundo (`bps`, `kbps`, `Mbps`, `Gbps`) e volumes acumulados de RX e TX em unidades IEC de bytes (`B`, `KiB`, `MiB`, `GiB`, `TiB`), excluindo loopback e evitando dupla contagem de interfaces virtuais/bridges/containers.
3. **Given** uma instância Linux em execução onde uma interface de rede elegível é adicionada ou removida entre coletas, ou um contador acumulado de disco/rede é reiniciado, **When** a coleta seguinte é processada, **Then** a aplicação não exibe taxas negativas nem picos espúrios decorrentes da mudança de conjunto de interfaces ou reinício de contadores, apresentando a taxa afetada como `Not available` e recalculando a partir da nova referência no ciclo seguinte.
4. **Given** uma instância `Stopped` ou convidado não-Linux, **When** o usuário abre a aba **Monitoring**, **Then** as métricas de atividade de armazenamento e rede não disparam coleta no guest e respeitam os mesmos estados claros definidos na `022`.

---

### User Story 2 - Inspect Metrics History Charts on Demand (Priority: P2)

O usuário clica (ou aciona por teclado) sobre qualquer métrica suportada na aba **Monitoring** da VM (CPU, Memória, Armazenamento ou Rede) ou no diálogo **Resources** do Host (Host CPU ou Host memory) e visualiza em um diálogo modal dedicado o gráfico temporal recente daquela métrica, com timestamps reais, lacunas explícitas para períodos sem coleta e, no caso de CPU da VM, a utilização individual por vCPU.

**Why this priority**: Mantém o painel principal e o diálogo do host limpos e compactos em `800 × 600` e `1024 × 768`, entregando análise de tendência temporal sob demanda exatamente onde o usuário precisa investigar um pico ou oscilação.

**Independent Test**: Habilitar o monitoramento do host e de uma instância Linux em execução, aguardar vários ciclos de coleta, acionar cada métrica clicável na aba **Monitoring** (CPU, Memória, Armazenamento, Rede) e no diálogo **Resources** (Host CPU, Host memory); confirmar abertura do diálogo de gráfico com atualização ao vivo, legenda/unidades corretas, detalhamento por vCPU no gráfico de CPU da VM, representação de lacuna sem interpolação após uma falha transitória, fechamento por `Esc`/`Close` com retorno de foco e encaixe em `800 × 600` e `1024 × 768` nos temas claro e escuro.

**Acceptance Scenarios**:

1. **Given** o monitoramento habilitado e amostras coletadas para a instância Linux selecionada, **When** o usuário observa a aba **Monitoring**, **Then** identifica visualmente (sem depender apenas de cor) e alcança por teclado que **Guest CPU**, **Guest memory**, **Storage I/O** e **Network I/O** podem ser acionados para abrir seu gráfico histórico.
2. **Given** o usuário aciona **Guest CPU** na aba **Monitoring**, **When** o diálogo de gráfico abre, **Then** exibe o gráfico temporal de utilização total de CPU (0%–100%) na janela recente com timestamps reais, os valores atual/mínimo/máximo visíveis na janela e o detalhamento de utilização atual por vCPU (quando disponível), atualizando ao vivo a cada nova coleta enquanto permanecer aberto.
3. **Given** o usuário aciona **Guest memory**, **Storage I/O** ou **Network I/O** na aba **Monitoring** (ou **Host CPU** / **Host memory** no diálogo **Resources**), **When** o diálogo de gráfico abre, **Then** exibe as séries temporais correspondentes com unidades corretas (`%` para CPU/memória, IEC bytes/s para leitura e escrita de armazenamento com distinção clara entre as duas séries, bits/s para RX e TX de rede com distinção clara entre as duas séries).
4. **Given** um período sem amostras válidas dentro da janela de retenção (por exemplo, falha transitória de coleta, suspensão do host ou desabilitação temporária), **When** o usuário visualiza o gráfico, **Then** o intervalo sem dados é representado como lacuna real na curva, sem interpolar valores inexistentes como se fossem medições reais.
5. **Given** uma instância que possuía histórico coletado na sessão e foi desligada, **When** o usuário abre a aba **Monitoring** ou o gráfico antes de o histórico expirar, **Then** a utilização atual continua marcada como `Not running` (nunca exibindo a última amostra como uso atual), enquanto o histórico recente remanescente permanece consultável e explicitamente identificado como histórico anterior ao desligamento até expirar; ao excluir a instância ou reiniciar a aplicação, o histórico deixa de existir.
6. **Given** um diálogo de gráfico aberto, **When** o usuário pressiona `Esc` ou aciona **Close**, **Then** o diálogo fecha e o foco retorna ao controle que o abriu.

---

### User Story 3 - Configure Collection Interval and History Retention (Priority: P3)

O usuário ajusta, na seção **Monitoring** do diálogo **Settings**, o intervalo de coleta e a janela de retenção do histórico dentro de limites seguros, com aplicação imediata durante o monitoramento ativo e preservação das escolhas entre reinicializações da aplicação.

**Why this priority**: Permite equilibrar granularidade de diagnóstico e custo de coleta conforme a quantidade de recursos do computador, impedindo configurações inválidas ou crescimento ilimitado de memória.

**Independent Test**: Abrir **Settings → Monitoring**, conferir os padrões (`5 s` e `15 min`), tentar inserir valores fora dos limites ou inválidos verificando recusa inline sem aplicar, alterar para valores válidos (ex.: `2 s` e `5 min`) durante monitoramento ativo confirmando aplicação imediata do ritmo de coleta e descarte de amostras mais antigas que `5 min`, e reiniciar a aplicação verificando persistência das preferências.

**Acceptance Scenarios**:

1. **Given** a aplicação aberta com configuração padrão, **When** o usuário acessa **Settings → Monitoring**, **Then** além dos interruptores **Host monitoring** e **Instance monitoring** (da `022`), visualiza os campos **Collection interval** (padrão `5` segundos, faixa `2`–`60` s) e **History retention** (padrão `15` minutos, faixa `5`–`60` min) com indicação clara dos limites permitidos.
2. **Given** o usuário informa um valor não numérico, vazio ou fora dos limites permitidos em **Collection interval** ou **History retention**, **When** tenta aplicar a alteração, **Then** a aplicação recusa o valor inválido com explicação clara, preserva a configuração válida anterior e nunca permite crescimento ilimitado de memória nem intervalos excessivamente curtos.
3. **Given** o monitoramento ativo com amostras acumuladas nos últimos 12 minutos, **When** o usuário altera **Collection interval** ou reduz **History retention** para `5` minutos, **Then** o novo intervalo passa a valer imediatamente nos ciclos seguintes sem gerar coletores duplicados, e amostras fora da nova janela de retenção são descartadas automaticamente.
4. **Given** valores válidos salvos pelo usuário em **Settings → Monitoring**, **When** a aplicação é fechada e reaberta, **Then** o intervalo de coleta e a janela de retenção são preservados; caso as preferências armazenadas estejam corrompidas ou fora dos limites válidos, a aplicação reverte com segurança para os padrões (`5 s` e `15 min`).

---

### Edge Cases

- **Primeira amostra de taxas (Storage I/O, Network I/O e por vCPU)**: apresentadas como `Not available` até existir baseline válida na segunda coleta consecutiva; nunca apresentadas como `0 B/s`, `0 bps` ou `0%`.
- **Contagem duplicada de armazenamento**: dispositivos de bloco com múltiplas partições (ex.: disco inteiro e partições montadas) ou mapeamentos virtuais não duplicam taxas de leitura e escrita.
- **Contagem duplicada e filtros de rede**: loopback (`lo`) é sempre excluído; interfaces virtuais de containers ou bridges internas (como `docker*`, `veth*`, `br-*`, `cni*`, `virbr*`, `podman*`, `flannel*`, `cali*`, `kube*`) são excluídas da agregação documentada para evitar duplicação de tráfego com as interfaces reais da VM.
- **Adição ou remoção de interface de rede durante o monitoramento**: quando o conjunto de interfaces agregadas muda entre duas amostras consecutivas (ou uma interface individual desaparece/reinicia), a taxa agregada trata a transição de forma segura sem gerar valores negativos ou picos irreais.
- **Reinício de contador acumulado, reboot da VM, regressão de relógio ou suspensão/retorno do host**: a amostra temporal inconsistente é descartada como `Not available` (gerando lacuna no histórico em vez de pico falso) e estabelece nova baseline para o ciclo seguinte.
- **Métrica específica ausente no convidado**: por exemplo, se o guest não expuser estatísticas de disco ou de rede ou de uso por vCPU, apenas a métrica afetada fica `Not available`, mantendo todas as demais métricas e históricos operando normalmente.
- **Menos de 2 pontos válidos no histórico ao abrir um gráfico**: o diálogo de gráfico exibe o estado atual e informa claramente que ainda está acumulando amostras suficientes para traçar a série temporal, atualizando automaticamente assim que novas amostras chegarem.
- **Períodos sem coleta no gráfico (falha transitória, pausa ou suspensão)**: o gráfico interrompe a linha na lacuna temporal e retoma somente nos timestamps reais das medições válidas, sem interpolar o intervalo ausente.
- **Histórico atinge o limite de retenção ou teto de amostras**: amostras que excedem a janela configurada ou o teto máximo por série são descartadas automaticamente em ordem cronológica (FIFO), mantendo uso de memória estritamente limitado.
- **Instância desligada com histórico recente existente**: o histórico acumulado na sessão permanece visível no gráfico até expirar pela janela de retenção, claramente sinalizado como histórico anterior ao desligamento, enquanto os valores atuais permanecem como `Not running`.
- **Instância excluída durante visualização de gráfico**: o diálogo de gráfico aberto para aquela instância informa a remoção ou fecha com segurança, e todo o histórico associado à instância excluída é liberado da memória.
- **Reinicialização da aplicação**: o histórico inicia vazio (sem persistência entre execuções), enquanto as configurações de intervalo e retenção permanecem preservadas.
- **Alteração do intervalo de coleta durante uma coleta em andamento**: a coleta em curso não duplica nem sobrepõe; o novo intervalo aplica-se de forma limpa sem deixar coletores antigos ativos.
- **Abertura de gráfico a partir do diálogo **Resources** (diálogo sobre diálogo) ou da aba **Monitoring****: apenas um diálogo de gráfico por vez, navegável por teclado, com `Esc` e **Close** fechando apenas o diálogo de gráfico e devolvendo o foco ao controle de origem sem travar a interface.
- **Janela mínima (`800 × 600`) e padrão (`1024 × 768`)**: a aba **Monitoring** atualizada (mantendo a altura fixa da `019`), o diálogo **Resources**, o diálogo de gráfico e a seção **Monitoring** em **Settings** cabem sem cortar controles nos temas claro e escuro.

## Requirements *(mandatory)*

### Functional Requirements

#### Guest Storage and Network Activity Metrics

- **FR-001**: Para a instância Linux selecionada em execução com **Instance monitoring** habilitado, a aplicação MUST coletar e exibir na aba **Monitoring** as taxas de leitura e escrita de armazenamento do guest em unidades IEC de bytes por segundo (`B/s`, `KiB/s`, `MiB/s`, `GiB/s`), calculadas a partir da variação de contadores acumulados entre amostras consecutivas. A primeira amostra temporal MUST ser exibida como `Not available`.
- **FR-002**: A agregação de atividade de armazenamento MUST evitar contabilização duplicada entre dispositivos de bloco e suas partições (considerando apenas dispositivos inteiros e ignorando partições derivadas e dispositivos virtuais sem I/O real como `loop` ou `ram`).
- **FR-003**: Para a instância Linux selecionada em execução com **Instance monitoring** habilitado, a aplicação MUST coletar e exibir na aba **Monitoring** a atividade de rede do guest contendo:
  - taxa de recebimento (RX) e taxa de transmissão (TX) em unidades decimais de bits por segundo (`bps`, `kbps`, `Mbps`, `Gbps`), com primeira amostra temporal exibida como `Not available`;
  - volume acumulado de dados recebidos e transmitidos em unidades IEC de bytes (`B`, `KiB`, `MiB`, `GiB`, `TiB`), acompanhado de indicação clara de sua referência temporal (acumulado desde a inicialização da interface/instância).
- **FR-004**: A agregação de atividade de rede MUST excluir interfaces de loopback (`lo`) e MUST definir e documentar explicitamente as regras de seleção de interfaces para evitar contabilização duplicada entre interfaces virtuais, bridges e interfaces de containers. A adição, remoção ou reinício de uma interface entre amostras MUST ser tratada sem gerar taxas negativas ou picos irreais.
- **FR-005**: Para a instância Linux selecionada em execução, a aplicação MUST coletar também o percentual individual de utilização por vCPU (normalizado entre 0% e 100% por vCPU) quando disponibilizado pelo convidado, mantendo a primeira amostra temporal como `Not available`.
- **FR-006**: A coleta das novas métricas do guest (disco, rede e por vCPU) MUST continuar ocorrendo de forma somente leitura, sem agentes adicionais, sem privilégios administrativos elevados e minimizando a quantidade de operações por ciclo (reaproveitando o ciclo único de leitura do guest da `022`), com tolerância a coleta parcial e validação/sanitização de toda entrada vinda do convidado.

#### Bounded In-Memory History

- **FR-007**: A aplicação MUST manter em memória, durante a sessão atual, o histórico recente das seguintes métricas coletadas enquanto o respectivo monitoramento estiver habilitado:
  - **Host**: utilização percentual de CPU e utilização percentual de memória;
  - **Instância selecionada**: utilização percentual de CPU, utilização percentual de memória, taxa de leitura de armazenamento, taxa de escrita de armazenamento, taxa de recebimento de rede (RX) e taxa de transmissão de rede (TX).
- **FR-008**: O histórico em memória MUST:
  - respeitar a janela temporal de retenção configurada, descartando automaticamente amostras que excedam a janela;
  - impor um limite superior rígido de amostras por série (consumo de memória limitado);
  - preservar os timestamps reais de cada amostra;
  - registrar explicitamente intervalos sem amostra válida (falha, ausência de métrica, pausa, suspensão ou reset de contador) como lacunas, MUST NOT interpolar valores inexistentes como medições reais;
  - MUST NOT persistir amostras entre reinicializações da aplicação nem introduzir banco de dados ou serviço externo.
- **FR-009**: Quando uma instância monitorada for desligada, a coleta do guest MUST ser interrompida e a utilização atual MUST indicar `Not running`, mas o histórico já coletado na sessão MAY permanecer consultável até expirar pela janela de retenção, claramente identificado como histórico anterior ao desligamento. Quando uma instância for excluída, todo o histórico associado MUST ser descartado e liberado da memória.

#### On-Demand History Charts (Click-to-Chart UX)

- **FR-010**: A aba **Monitoring** MUST manter sua apresentação textual compacta e a altura fixa do quadro de abas definida em [019](../019-instance-tabs/spec.md) (FR-008) e [022](../022-resource-monitoring/spec.md) (FR-004). Os campos **Guest CPU**, **Guest memory**, **Storage I/O** e **Network I/O** na aba **Monitoring**, bem como **Host CPU** e **Host memory** no diálogo **Resources**, MUST ser acionáveis por clique e por teclado (com indicação visual clara que não dependa somente de cor) para abrir um diálogo modal de gráfico temporal da respectiva métrica.
- **FR-011**: O diálogo modal de gráfico temporal MUST apresentar:
  - título claro identificando o alvo (Host ou nome da instância) e a métrica;
  - gráfico temporal respeitando os temas claro e escuro, com eixos/escala legíveis, timestamps reais, unidades apropriadas (`%`, IEC bytes/s ou bits/s) e lacunas explícitas sem interpolação para períodos sem dados;
  - em gráficos com duas séries (**Storage I/O**: Read vs. Write; **Network I/O**: RX vs. TX), distinção clara por legenda e apresentação visual que não dependa exclusivamente de cor;
  - resumo textual da janela exibida (valor atual ou aviso de histórico encerrado, mínimo, máximo e duração da janela de retenção);
  - no gráfico de **Guest CPU**, a exibição adicional do percentual atual por vCPU quando disponível (ou `Not available` quando indisponível ou na 1ª amostra);
  - atualização ao vivo enquanto o diálogo permanecer aberto;
  - fechamento por `Esc` e por **Close**, devolvendo o foco ao controle que abriu o gráfico.
- **FR-012**: Quando o histórico de uma métrica ainda não possuir pontos suficientes para traçar a curva (por exemplo, monitoramento recém-habilitado ou desabilitado), o diálogo de gráfico MUST explicar claramente o motivo sem exibir linha zerada falsa.

#### Collection Interval and Retention Configuration

- **FR-013**: A seção **Monitoring** do diálogo **Settings** MUST ser estendida (mantendo **Troubleshoot** no índice 0 e os dois interruptores independentes de `022`) para permitir configurar:
  - **Collection interval**: valor inteiro em segundos, padrão **5 s**, mínimo **2 s**, máximo **60 s**;
  - **History retention**: valor inteiro em minutos, padrão **15 min**, mínimo **5 min**, máximo **60 min**.
- **FR-014**: A aplicação MUST validar **Collection interval** e **History retention** antes de aplicar ou salvar, impedindo valores vazios, não numéricos ou fora das faixas permitidas, exibindo explicação clara do erro e mantendo a configuração válida anterior ativa.
- **FR-015**: Alterações válidas em **Collection interval** e **History retention** MUST ser aplicadas imediatamente durante o monitoramento ativo (reconfigurando o ritmo de coleta sem criar coletores duplicados e descartando imediatamente amostras que ultrapassem a nova retenção) e MUST ser persistidas entre reinicializações da aplicação. Na leitura das preferências armazenadas, valores inválidos ou fora das faixas permitidas MUST reverter com segurança para os padrões (`5 s` e `15 min`). Este requisito estende o `FR-013` da [022](../022-resource-monitoring/spec.md) e o `FR-023` da [002](../002-visual-identity/spec.md).
- **FR-016**: Todos os textos visíveis na interface gráfica MUST permanecer em inglês, e todas as telas afetadas (aba **Monitoring** com I/O de disco e rede, diálogo **Resources**, diálogo modal de gráfico e **Settings → Monitoring**) MUST caber em **800 × 600** e **1024 × 768**, nos temas claro e escuro, sem cortar controles nem quebrar a acessibilidade por teclado.

### Non-Functional Requirements

- **NFR-001 (Security)**: A coleta ampliada (disco, rede e por vCPU) MUST preservar execução sem root, sem interpolação shell de nomes de instâncias, com limite rígido de saída e sanitização/validação de todos os contadores e nomes de interfaces vindos do convidado.
- **NFR-002 (Bounded Memory)**: O histórico em memória MUST possuir teto máximo determinístico de amostras por série (por exemplo, limitado pelo máximo de retenção dividido pelo menor intervalo ou teto fixo documentado na pesquisa), impedindo crescimento ilimitado de memória mesmo em sessões de longa duração.
- **NFR-003 (UI Responsiveness & Drawing Cost)**: A renderização e atualização ao vivo dos gráficos temporais MUST executar sem bloquear a interface gráfica nem provocar consumo excessivo de CPU quando nenhum gráfico estiver aberto (nenhum gráfico é redesenhado em segundo plano quando fechado).
- **NFR-004 (No Unjustified Dependencies)**: A renderização de gráficos e o buffer circular de histórico MUST priorizar os recursos já disponíveis no projeto e na biblioteca padrão do Go; qualquer dependência externa eventual exigirá justificativa formal conforme Princípios I e II.
- **NFR-005 (Cross-Platform & Guest Compatibility)**: Compatibilidade arquitetural preservada para Linux, macOS e Windows (Linux AMD64 como plataforma validada) e compatibilidade das métricas de disco, rede e por vCPU entre distribuições Linux comuns (Ubuntu, Debian, Fedora, Alpine), degradando individualmente para `Not available` quando uma fonte não estiver disponível.
- **NFR-006 (Testability)**: Toda a lógica de filtragem de dispositivos de bloco e interfaces de rede, cálculo de taxas, detecção de reset/lacunas, buffer circular de histórico com retenção configurável e validação de configuração MUST ser pura, determinística e testável sem instalação real do Lima nem interface gráfica.

### Key Entities *(include if feature involves data)*

- **Storage Activity Sample**: contadores acumulados e taxas calculadas de leitura e escrita de armazenamento do guest (em bytes/s), agregando dispositivos de bloco elegíveis sem duplicar partições.
- **Network Activity Sample**: contadores acumulados (em bytes, com referência temporal desde a inicialização da interface/VM) e taxas calculadas de RX e TX do guest (em bits/s), agregando interfaces elegíveis sem loopback nem interfaces virtuais/containers duplicadas.
- **Per-VCPU Utilization**: coleção ordenada de percentuais individuais normalizados `[0, 100]` por vCPU reconhecida pelo guest, cada um com disponibilidade própria.
- **Metric Sample**: ponto temporal imutável composto por timestamp real e valor(es) numérico(s) com indicação explícita de validade ou lacuna (`gap`).
- **Metric History**: série temporal limitada em memória (por alvo e por métrica), ordenada cronologicamente, com janela de retenção configurável, teto máximo de capacidade, descarte automático FIFO e suporte a consulta de mínimo, máximo e segmentos contínuos separados por lacunas.
- **Chart View Request**: seleção feita pelo usuário em um campo acionável da aba **Monitoring** ou do diálogo **Resources**, identificando o alvo (Host ou instância) e a métrica a ser exibida no diálogo modal de gráfico.
- **Monitoring Configuration (extended)**: extensão das preferências da `022` adicionando `CollectionIntervalSeconds` (padrão `5`, faixa `2`–`60`) e `HistoryRetentionMinutes` (padrão `15`, faixa `5`–`60`), validados na edição e na leitura.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes de contrato e cálculo de disco e rede, partições de disco e interfaces de loopback/bridge/container são excluídas sem dupla contagem, a 1ª amostra de taxas aparece como `Not available` (nunca zero) e as unidades exibem IEC bytes/s para disco, bits/s para taxas de rede e IEC bytes com referência temporal para volumes acumulados de rede.
- **SC-002**: Em 100% dos cenários de adição/remoção de interface de rede, reinício de contadores, reboot de VM, regressão de relógio ou suspensão do host, zero taxas negativas ou picos espúrios são exibidos ou gravados no histórico.
- **SC-003**: Em 100% das verificações do histórico em memória, o número de amostras por série nunca excede o limite correspondente à janela de retenção e ao teto máximo definido, timestamps reais são preservados, lacunas sem dados não são interpoladas e todo histórico de uma instância excluída é liberado imediatamente.
- **SC-004**: O usuário abre qualquer gráfico temporal da VM (CPU com detalhamento por vCPU, Memória, Armazenamento, Rede) ou do Host (CPU, Memória) com um único clique ou acionamento por teclado, recebe atualizações ao vivo enquanto o diálogo está aberto e retorna o foco ao controle de origem em 100% dos fechamentos por `Esc` ou **Close**.
- **SC-005**: Alterar **Collection interval** (`2`–`60 s`) ou **History retention** (`5`–`60 min`) em **Settings → Monitoring** recusa 100% das entradas inválidas, aplica valores válidos imediatamente sem duplicar coletores, apara amostras expiradas e preserva as escolhas em 100% das reinicializações da aplicação.
- **SC-006**: A aba **Monitoring** mantém a altura fixa do quadro de abas da `019` e todas as telas (aba **Monitoring**, diálogo **Resources**, diálogo de gráfico e **Settings → Monitoring**) cabem em **800 × 600** e **1024 × 768**, nos temas claro e escuro, sem cortar controles.
- **SC-007**: Nenhum banco de dados, serviço externo, agente no guest ou privilégio elevado é introduzido, e 100% dos quality gates (`make verify`, incluindo cobertura mínima de 80% no código novo e SonarQube `PASSED`) permanecem aprovados.

## Out of Scope

- Atribuição de CPU e memória do host por processos de cada instância e consumo agregado efetivo das instâncias no diálogo **Resources** — reservado para a especificação `024`.
- Persistência do histórico de métricas em disco ou entre reinicializações da aplicação.
- Exportação de métricas (CSV, JSON, Prometheus, OpenTelemetry, Grafana) ou bancos de dados de séries temporais.
- Monitoramento individual por disco adicional ou por interface de rede separada.
- Alertas baseados em thresholds, notificações automáticas, autoscaling ou recomendações de dimensionamento.
- Monitoramento individual de containers, processos internos do guest, aplicações, GPUs ou sensores físicos.

## Assumptions

- Esta funcionalidade constrói diretamente sobre a `022-resource-monitoring` já integrada em `dev` (reutilizando `MonitorState`, o ciclo único de leitura do guest, a aba **Monitoring**, o diálogo **Resources** e a seção **Monitoring** em **Settings**).
- A plataforma validada continua sendo **Linux AMD64** com Lima **2.0.0** a **2.3.0**, preservando compatibilidade arquitetural para **macOS** e **Windows** (Princípio VII).
- Os volumes acumulados de rede reportados pelo kernel Linux refletem os bytes acumulados desde a inicialização da interface ou da máquina virtual (até eventual reinício do guest ou da interface).
- O histórico em memória da instância selecionada acumula amostras enquanto aquela instância estiver selecionada com monitoramento habilitado; trocar de instância mantém a coleta focada na nova seleção, respeitando o princípio da `022` de não consultar VMs não selecionadas em segundo plano.
- A documentação do produto (`README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/023-monitoring-activity-history.md`) será atualizada junto com a implementação.
