# Feature Specification: Instance Host Resource Consumption

**Feature Branch**: `024-instance-host-consumption`

**Created**: 2026-12-04

**Status**: Approved (2026-12-04)

**Supersession** *(não normativa; nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md))*: Parcialmente substituída por [026](../026-monitoring-cards/spec.md) (FR-004: **Host CPU** e **Host memory** da aba **Monitoring**), [027](../027-host-io-activity/spec.md) (FR-006: gráficos sob demanda do FR-013 desta spec; FR-010: aba **Monitoring**; FR-011: consumo agregado em **Resources**) e [030](../030-monitoring-cleanup/spec.md) (FR-004: consumo da instância selecionada; FR-005: consumo agregado e classificação de precisão). Arquivos como `internal/ui/chart_*.go` e `internal/inventory/monitoring_history.go` foram removidos nos commits `53a0097` (`027`) e `49a46e8` (`030`).

**Input**: Terceira e última fatia (de 3) da funcionalidade Resource Monitoring do Lima Desktop: atribuir a cada instância do Lima os recursos efetivamente consumidos no sistema operacional hospedeiro (CPU e memória do host pelos processos de virtualização e auxiliares associados de maneira confiável, sem heurísticas ambíguas por nome de processo), classificar explicitamente a precisão da medição (exata, parcial, estimada ou indisponível) com explicação das limitações conhecidas, exibir o consumo no host na aba **Monitoring** (com histórico e gráfico sob demanda ao clicar, mantendo a altura fixa da `019`), e exibir o consumo agregado efetivo das instâncias no diálogo **Resources** (identificado como parcial quando alguma instância em execução não possuir leitura completa).

## Clarifications

### Session 2026-12-04

- Q: Como associar os processos do host a uma instância específica sem recorrer a heurísticas ambíguas por nome de processo? → A: Exclusivamente através dos identificadores de processo oficiais gravados pelo Lima no diretório da própria instância (`ha.pid` para o `hostagent`, `<vmType>.pid` para o processo do hipervisor e `<driver>.drv.pid` quando aplicável, conforme documentado em *Internal data structure* do Lima) e da árvore de processos descendentes vinculada a esses PIDs pelo sistema operacional (incluindo processos auxiliares como `virtiofsd`, `swtpm` ou túneis iniciados pelo `hostagent`), com validação de titularidade, tipo de arquivo e início do processo para impedir reutilização de PID. Quando essa associação não puder ser estabelecida de forma confiável (ou o driver/SO não a suportar), a métrica MUST ser marcada como `Not available` (nunca inferida pelo nome do executável).
- Q: Como distinguir a referência de CPU do host atribuída a uma instância? → A: Exibindo simultaneamente a fração sobre a capacidade total do host (0%–100% do computador) e o equivalente em núcleos lógicos individuais (por exemplo, `18.5% of host (1.5 CPUs)`), deixando inequívoca a escala usada.
- Q: Como evitar dupla contagem de páginas compartilhadas na memória do host? → A: Priorizando métricas proporcionais de memória residente (*Proportional Set Size* — PSS, que divide páginas compartilhadas proporcionalmente entre os processos que as mapeiam). Quando o sistema operacional não permitir ler o PSS mas permitir ler RSS, a memória MUST ser identificada explicitamente como `Estimated` (estimada) com explicação da limitação; quando nenhum dado confiável estiver disponível, MUST exibir `Not available`.
- Q: Como o diálogo **Resources** deve agregar o consumo efetivo das instâncias sem contrariar o princípio da `022`/`023` de não disparar `limactl shell` para todas as VMs? → A: A leitura de consumo no host por instância consulta exclusivamente o sistema operacional hospedeiro (sem invocar `limactl shell` nas VMs), exigindo baixo custo e respeitando o interruptor **Host monitoring**: quando **Host monitoring** estiver habilitado, calcula também o consumo agregado das instâncias em execução para o diálogo **Resources** (marcando como `Partial` se alguma VM em execução não tiver atribuição completa); quando **Instance monitoring** estiver habilitado, mede o consumo no host da instância selecionada para a aba **Monitoring** e seu gráfico.

## Background

Com as entregas [022-resource-monitoring](../022-resource-monitoring/spec.md) e [023-monitoring-activity-history](../023-monitoring-activity-history/spec.md) já integradas em `dev`, o Lima Desktop monitora os recursos do computador hospedeiro, os recursos configurados (*allocated*), o consumo interno do sistema operacional convidado Linux (CPU, por vCPU, memória, swap, disco raiz, I/O de disco e rede) e o espaço real ocupado no disco do host pelo diretório da instância, com histórico limitado em memória e gráficos sob demanda.

Entretanto, falta responder à pergunta operacional inversa: **quanto de CPU e memória do computador hospedeiro cada máquina virtual está consumindo neste momento?** Em virtualização local, o consumo real no host inclui não apenas a memória alocada ao guest, mas também a sobrecarga do hipervisor (QEMU), do `hostagent` e dos processos auxiliares (`virtiofsd`, `swtpm`), podendo ser menor (memória sob demanda / páginas compartilhadas) ou maior que o uso reportado dentro do guest.

Como `limactl list --json` não expõe os PIDs dos processos em execução nem o uso de CPU/memória dos processos do hipervisor, esta entrega completa a trilogia de monitoramento adicionando a atribuição estritamente confiável e somente leitura dos processos de cada instância no host, com transparência total sobre precisão (`Exact`, `Partial`, `Estimated` ou `Not available`) e preservação rigorosa dos contratos das entregas anteriores.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Selected Instance Host CPU and Memory Consumption (Priority: P1)

O usuário seleciona uma instância em execução na janela principal, abre a aba **Monitoring** (com **Instance monitoring** habilitado) e visualiza, em formato textual compacto, a CPU e a memória do computador hospedeiro consumidas pelos processos associados àquela instância, com classificação explícita de confiabilidade e distinção clara em relação ao uso reportado pelo guest e aos recursos alocados.

**Why this priority**: Permite identificar rapidamente quando uma VM está consumindo CPU ou memória no computador hospedeiro além ou aquém do que o guest aparenta (por exemplo, sobrecarga de emulação, I/O ou compartilhamento de arquivos com o host), funcionando inclusive em convidados não-Linux quando os processos do host forem identificáveis.

**Independent Test**: Com **Instance monitoring** habilitado em uma instância em execução com arquivos PID válidos, aguardar duas coletas e confirmar na aba **Monitoring** a exibição de **Host CPU** (`% of host` + equivalente em CPUs, indisponível na 1ª amostra), **Host memory** (em unidades IEC sem dupla contagem de páginas compartilhadas) e o indicador de precisão/limitação; em seguida, remover/invalidar os arquivos PID ou simular driver sem associação confiável e confirmar degradação para `Not available` com explicação clara (sem heurística por nome de processo).

**Acceptance Scenarios**:

1. **Given** **Instance monitoring** habilitado para uma instância selecionada em execução com associação confiável aos processos do host, **When** o usuário observa a aba **Monitoring** na 1ª amostra, **Then** **Host memory** aparece assim que medida (ou `Not available` se ilegível), enquanto **Host CPU** aparece como `Not available` até haver uma segunda amostra temporal válida (nunca `0%`).
2. **Given** duas ou mais amostras válidas coletadas para a instância selecionada, **When** o usuário observa a aba **Monitoring**, **Then** vê de forma textual e clara, sem duplicar recursos alocados nem métricas internas do guest:
   - **Host CPU**: percentual sobre a capacidade total do host junto ao equivalente em CPUs individuais (ex.: `12.5% of host · 1.0 CPUs`) e indicação de precisão;
   - **Host memory**: consumo de memória no host em unidades IEC (`B`–`TiB`), evitando dupla contagem de páginas compartilhadas entre os processos da instância, com indicação de precisão (`Exact`, `Partial` ou `Estimated`) quando aplicável;
   - **Host disk used**: espaço real em blocos ocupado no host (já entregue na `022`), mantido consistente.
3. **Given** uma instância em execução cujo driver (ex.: driver externo desconhecido) ou ambiente não permite associar com segurança os processos da instância no host, ou cuja associação encontra apenas parte dos processos ou apenas leitura estimada de memória, **When** o usuário consulta a aba **Monitoring**, **Then** a aplicação classifica a métrica como `Partial`, `Estimated` ou `Not available`, informa as limitações conhecidas de forma clara e nunca apresenta uma estimativa parcial ou indisponível como medição exata.
4. **Given** uma instância `Running` com sistema operacional convidado não-Linux (como Windows ou FreeBSD) cujos processos no host podem ser associados de forma confiável, **When** o usuário abre a aba **Monitoring** com **Instance monitoring** habilitado, **Then** o consumo no host (**Host CPU**, **Host memory** e **Host disk used**) continua sendo exibido normalmente, enquanto as métricas internas do guest permanecem sinalizadas como `Linux guests only`.
5. **Given** uma instância `Stopped` (ou `Broken` sem processos ativos), **When** o usuário observa a aba **Monitoring**, **Then** **Host CPU** e **Host memory** indicam `Not running` / `Not available` (nunca exibindo a última amostra como consumo atual).

---

### User Story 2 - View Aggregated Instance Consumption in Host Resources Overview (Priority: P2)

O usuário abre o diálogo **Resources** pela barra superior com **Host monitoring** habilitado e visualiza, na seção consolidada das instâncias, não apenas os recursos configurados (*allocated*), mas também o consumo agregado efetivo de CPU e memória no host atribuível às instâncias em execução, com sinalização explícita de parcialidade caso alguma instância em execução não possua medição completa.

**Why this priority**: Permite comparar em uma única visão quanto do computador hospedeiro está sendo efetivamente consumido pelo conjunto de VMs ativas frente ao total alocado (*overcommit*) e ao consumo total do host.

**Independent Test**: Com **Host monitoring** habilitado e múltiplas instâncias em execução (testando também um cenário onde uma das instâncias tem associação indisponível ou parcial), abrir o diálogo **Resources** e confirmar a exibição do consumo agregado efetivo separado dos recursos configurados, a atualização periódica junto com o host e a marcação explícita `Partial` quando alguma instância em execução não tiver medição completa.

**Acceptance Scenarios**:

1. **Given** **Host monitoring** habilitado e uma ou mais instâncias em execução com atribuição confiável no host, **When** o usuário abre o diálogo **Resources**, **Then** vê na seção consolidada, claramente separado de **Allocated vCPUs (running)** e **Allocated memory (running)**, o consumo agregado efetivo das instâncias em execução (**Instances host CPU** com `% of host` + equivalente em CPUs e **Instances host memory** em unidades IEC).
2. **Given** duas instâncias em execução onde uma possui medição confiável e a outra não possui associação confiável de processos (ou possui leitura parcial/estimada), **When** o usuário consulta **Resources**, **Then** o agregado de consumo das instâncias identifica explicitamente o valor como `Partial` (ou `Estimated`) com explicação da limitação, nunca somando zeros fictícios como medição completa.
3. **Given** nenhuma instância em execução (`0 running`), **When** o usuário consulta **Resources**, **Then** o consumo agregado das instâncias não inventa consumo inexistente (exibindo `None running` / `0 B` apenas quando confirmado que zero instâncias estão em execução), e quando **Host monitoring** está desabilitado ou o inventário do Lima está indisponível, exibe estado desabilitado ou `Not available` sem coleta periódica ativa.

---

### User Story 3 - Inspect Instance Host Consumption History Charts (Priority: P3)

O usuário clica (ou aciona por teclado) sobre **Host CPU ↗** ou **Host memory ↗** na aba **Monitoring** da instância selecionada e visualiza o gráfico temporal recente do consumo daquela instância no host, respeitando a janela de retenção configurável, lacunas reais sem interpolação e retenção consultável após desligar a instância.

**Why this priority**: Completa a experiência unificada de histórico sob demanda introduzida na `023`, permitindo correlacionar picos internos do guest com picos de consumo real no computador hospedeiro.

**Independent Test**: Com **Instance monitoring** habilitado e duas ou mais amostras coletadas, clicar e acionar via teclado **Host CPU ↗** e **Host memory ↗** na aba **Monitoring**, confirmar atualização ao vivo do gráfico temporal, exibição de lacunas reais em caso de falha/indisponibilidade temporária, aviso de precisão quando parcial/estimado, retenção após desligamento da instância, limpeza em exclusão e fechamento por `Esc`/`Close` com retorno de foco e encaixe em `800 × 600` e `1024 × 768`.

**Acceptance Scenarios**:

1. **Given** amostras válidas de consumo no host coletadas para a instância selecionada, **When** o usuário aciona **Host CPU ↗** ou **Host memory ↗** na aba **Monitoring**, **Then** abre o diálogo modal de gráfico exibindo a série temporal correspondente com timestamps reais, unidades apropriadas (`% of host` para CPU e unidades IEC de memória para memória no host), atualização ao vivo, resumo (`Current`, `Min`, `Max`) e indicação quando a série inclui medições parciais ou estimadas.
2. **Given** um período sem medição confiável ou após desligar a instância antes do vencimento da janela de retenção, **When** o usuário abre o gráfico de consumo no host, **Then** lacunas são preservadas sem interpolação e o histórico recente pós-desligamento permanece consultável identificado como anterior ao desligamento, sendo descartado se a instância for excluída ou a janela encerrada.
3. **Given** a janela em **800 × 600** ou **1024 × 768** nos temas claro e escuro, **When** o usuário navega pela aba **Monitoring**, pelo diálogo **Resources** e pelos gráficos de consumo no host, **Then** a altura fixa do quadro de abas (`019` FR-008) é preservada e todos os controles e textos cabem sem cortes ou perda de foco.

---

### Edge Cases

- **Arquivos PID ausentes, corrompidos, apontando para symlinks ou com titularidade divergente**: symlinks são recusados, arquivos pertencentes a outro usuário ou com PID inválido/negativo são rejeitados, e a aplicação nunca atribui processos por nome do executável; o consumo da instância passa para `Not available` com explicação.
- **Arquivo PID de boot anterior ou PID reutilizado pelo sistema operacional**: quando o arquivo de sessão de boot do Lima (`boot-session.tmp`) indicar outro boot do computador, ou quando um processo encontrado não corresponder à árvore de processos/titularidade esperada do usuário atual, o PID obsoleto é ignorado com segurança (`Not available`).
- **Processos auxiliares filhos (ex.: `virtiofsd`, `swtpm`, `ssh`) e subárvore de processos**: todos os processos descendentes confiavelmente vinculados à árvore da instância são contabilizados sem dupla contagem de páginas compartilhadas; se algum processo da árvore sair ou não puder ser lido por permissão, o resultado é marcado como `Partial` em vez de exato ou zero falso.
- **Métrica de memória sem PSS disponível (apenas RSS)**: quando o sistema operacional ou um processo da árvore não disponibilizar leitura proporcional (PSS) mas expuser RSS, o valor é classificado explicitamente como `Estimated` com aviso da limitação (risco de contagem compartilhada).
- **Primeira amostra de CPU no host para uma instância (ou reinício da instância / troca de PID)**: apresentada como `Not available` até duas amostras válidas do mesmo processo/árvore permitirem calcular o delta temporal; se o PID principal mudar (ex.: após restart), a baseline anterior é descartada imediatamente para evitar percentuais inválidos.
- **Desaparecimento de um processo auxiliar durante a coleta**: não provoca falha fatal nem taxas negativas; a amostra de CPU trata a mudança do conjunto de PIDs de forma segura (descartando a variação de CPU daquele ciclo como `Not available` e reestabelecendo a baseline) enquanto mantém a leitura de memória atual válida como `Partial`/`Exact`.
- **Convidado não-Linux (Windows, FreeBSD) em execução**: métricas internas do guest permanecem indisponíveis (`Linux guests only`), mas o consumo no host da instância (**Host CPU**, **Host memory** e **Host disk used**) é coletado e exibido normalmente quando houver suporte do driver/SO.
- **Driver ou sistema operacional sem suporte de atribuição de processos (ex.: macOS/Windows antes de validação específica ou driver externo sem contrato de PID)**: a ausência de suporte para consumo no host por instância degrada graciosamente para `Not available` sem impedir a exibição de todas as demais métricas do host e do guest.
- **Instância iniciando (`Starting`)**: enquanto os processos estão subindo e o estado ainda é transitório, não inventa consumo completo nem falha definitiva, aguardando estabilização ou exibindo estado inicial apropriado.
- **Instância desligada, reiniciada ou excluída durante uma coleta no host**: amostras obsoletas são descartadas por token de geração; ao desligar, o uso atual deixa de ser exibido e o histórico recente pode permanecer consultável até expirar; ao excluir, o histórico é imediatamente liberado.
- **Agregação no diálogo **Resources** com mistura de instâncias (ex.: uma QEMU Linux confiável + uma com driver sem suporte)**: soma apenas as medições confiáveis disponíveis e marca explicitamente o agregado como `Partial` (ou `Not available` se nenhuma instância em execução tiver medição válida).
- **Salto temporal / suspensão do host / regressão de relógio**: a variação temporal de CPU no host para a instância e para o agregado é descartada como `Not available` (registrando lacuna no histórico) e reinicia a baseline.
- **Janela em `800 × 600` e `1024 × 768` claro/escuro**: todos os novos campos na aba **Monitoring**, seção consolidada em **Resources** e diálogos de gráfico cabem sem cortar controles nem alterar a altura fixa do quadro de abas.

## Requirements *(mandatory)*

### Functional Requirements

#### Reliable Process Attribution and Accuracy Classification

- **FR-001**: A aplicação MUST identificar os processos no sistema operacional hospedeiro associados a uma instância em execução exclusivamente por vínculos determinísticos e verificáveis (arquivos PID documentados no diretório da instância — como `ha.pid`, `<vmType>.pid` e `<driver>.drv.pid` — validados contra symlinks, titularidade do usuário corrente e boot atual quando disponível, juntamente com seus processos descendentes vinculados na árvore de processos do sistema operacional). A aplicação MUST NOT atribuir processos ou recursos a uma instância com base exclusivamente em nomes de processos ou outras heurísticas ambíguas.
- **FR-002**: O uso dos arquivos PID internos do diretório da instância do Lima (que não constam na saída de `limactl list --json`) MUST permanecer isolado em ponto único, somente leitura, validado por segurança (sem seguir symlinks, validando caminho absoluto e pertencimento ao usuário corrente) e formalmente justificado sob o Princípio IV da constituição no `research.md` da funcionalidade.
- **FR-003**: Toda medição de consumo de recursos do host atribuída a uma instância (ou agregada entre instâncias) MUST carregar uma classificação explícita de confiabilidade (**Measurement Accuracy**):
  - `Exact`: todos os processos esperados da instância foram associados e lidos com método sem dupla contagem (ex.: PSS para memória);
  - `Partial`: apenas parte dos processos esperados da instância pôde ser lida, ou no agregado apenas parte das instâncias em execução possui medição válida;
  - `Estimated`: a medição utilizou fallback que pode incluir páginas compartilhadas (ex.: RSS na ausência de PSS) ou estimativa documentada;
  - `Unavailable`: não há associação confiável ou suporte no driver/SO atual (`Not available`).
- **FR-004**: Quando a classificação for `Partial`, `Estimated` ou `Unavailable`, a interface MUST identificar explicitamente essa condição junto à métrica e disponibilizar explicação das limitações conhecidas, evitando apresentar valores incompletos ou indisponíveis como medições exatas ou iguais a zero.
- **FR-005**: A ausência de suporte para consumo no host por instância (ou para uma métrica específica de host por instância) MUST NOT impedir a coleta nem a exibição das métricas do host, das métricas do guest ou das demais métricas disponíveis.

#### Instance Host Consumption Metrics (CPU & Memory)

- **FR-006**: Para a instância selecionada (quando **Instance monitoring** estiver habilitado e a instância estiver em execução), a aplicação MUST coletar periodicamente no intervalo configurado e exibir na aba **Monitoring**:
  - **Host CPU**: utilização de CPU no host atribuível à instância, apresentando claramente tanto o percentual sobre a capacidade total do host (0%–100%) quanto a utilização equivalente em CPUs lógicas individuais (ex.: `12.5% of host · 1.0 CPUs`). A primeira amostra temporal (e amostras após mudança do conjunto de PIDs, reinício de instância ou salto temporal inválido) MUST ser exibida como `Not available`;
  - **Host memory**: consumo de memória no host atribuível aos processos da instância em unidades IEC (`B`, `KiB`, `MiB`, `GiB`, `TiB`), contabilizando páginas compartilhadas entre processos sem duplicação indevida quando suportado pelo sistema operacional (PSS) ou indicando explicitamente `Estimated` quando apenas fallback (RSS) estiver disponível.
- **FR-007**: A coleta de consumo no host da instância selecionada MUST ocorrer também para convidados em execução não-Linux (Windows, FreeBSD ou SO desconhecido) sempre que o driver e o sistema operacional hospedeiro suportarem a associação confiável de processos, sem tentar coletar métricas internas do guest.
- **FR-008**: Quando a instância estiver desligada (`Stopped`, `Broken` ou outro estado sem processos ativos), a coleta de consumo no host para essa instância MUST cessar imediatamente e a interface MUST NOT apresentar a última amostra como utilização atual.

#### Consolidated Host Overview Integration

- **FR-009**: Quando **Host monitoring** estiver habilitado e o inventário do Lima estiver disponível, o diálogo **Resources** MUST coletar e exibir na seção **Instances summary**, de forma claramente separada dos totais configurados (**Allocated vCPUs (running)** e **Allocated memory (running)**), o consumo agregado efetivo das instâncias em execução no host:
  - **Instances host CPU**: soma do consumo de CPU no host das instâncias em execução (`% of host` + equivalente em CPUs);
  - **Instances host memory**: soma do consumo de memória no host das instâncias em execução (em unidades IEC, evitando dupla contagem entre instâncias).
- **FR-010**: Na visão agregada de **Resources**:
  - quando houver instâncias em execução e todas possuírem medição `Exact`, o agregado é apresentado como medição completa;
  - quando ao menos uma instância em execução possuir medição `Partial`, `Estimated` ou `Unavailable`, o agregado MUST ser identificado explicitamente como `Partial` (ou `Estimated`), somando apenas os valores confiáveis disponíveis ou exibindo `Not available` caso nenhuma instância em execução tenha medição válida;
  - quando houver `0` instâncias em execução confirmadas, exibe estado correspondente sem inventar consumo inexistente.
- **FR-011**: A coleta do consumo agregado das instâncias no diálogo **Resources** MUST utilizar exclusivamente observações locais do sistema operacional hospedeiro (sem invocar comandos dentro das VMs via `limactl shell`), preservando baixo consumo proporcional de recursos e cancelamento imediato quando **Host monitoring** for desabilitado ou a janela encerrada.

#### History, Click-to-Chart and UI Consistency

- **FR-012**: A aplicação MUST registrar em memória (respeitando a janela de retenção configurável, o teto máximo `MaxHistoryPoints` e lacunas reais sem interpolação da `023`) o histórico recente de:
  - **Host CPU** atribuível à instância selecionada (`% of host`);
  - **Host memory** atribuível à instância selecionada (bytes).
- **FR-013**: Os campos **Host CPU** e **Host memory** na aba **Monitoring** MUST ser acionáveis por clique e por teclado (`metricTrigger` com indicador `↗`) para abrir o diálogo modal de gráfico temporal da respectiva métrica, exibindo timestamps reais, unidades adequadas (`% of host` ou IEC bytes), resumo (`Current`, `Min`, `Max`), aviso quando houver medições `Partial`/`Estimated`, aviso quando mostrando histórico retido após desligamento e retorno de foco ao fechar por `Esc`/`Close`.
- **FR-014**: A aba **Monitoring** MUST manter sua apresentação textual compacta e a altura fixa do quadro de abas definida em [019](../019-instance-tabs/spec.md) (FR-008), e todas as telas afetadas (aba **Monitoring**, diálogo **Resources** e gráficos de consumo no host) MUST utilizar textos em inglês e caber em **800 × 600** e **1024 × 768**, nos temas claro e escuro, sem cortar controles nem quebrar a navegação por teclado.

### Non-Functional Requirements

- **NFR-001 (Security & Least Privilege)**: A leitura de arquivos PID e estatísticas de processos no host MUST executar exclusivamente com os privilégios do usuário corrente, sem exigir root, sem seguir symlinks e verificando titularidade/permissões antes de atribuir qualquer PID.
- **NFR-002 (Overhead & Non-Invasiveness)**: A leitura periódica de processos no host MUST evitar varreduras custosas desnecessárias (limitando o escopo aos processos do usuário/árvore da instância e utilizando diretamente interfaces do kernel sem lançar subprocessos como `ps`/`top`), preservando responsividade da interface gráfica.
- **NFR-003 (Fault Isolation & Clean Shutdown)**: Falhas ao inspecionar um processo ou uma instância MUST NOT afetar as demais instâncias, o monitoramento do host nem o ciclo de vida das VMs; todas as coletas encerram deterministicamente ao desabilitar ou fechar a janela.
- **NFR-004 (Cross-Platform & Driver Compatibility)**: Linux AMD64 com driver QEMU é a plataforma inicial validada; particularidades de leitura de processos e arquivos PID por driver (`qemu`, `vz`, drivers externos) e por sistema operacional MUST ficar isoladas na camada de plataforma/driver com fallbacks explícitos (`Unavailable`) para macOS, Windows e drivers ainda não implementados (Princípio VII).
- **NFR-005 (Testability)**: A lógica de validação de árvore de processos, cálculo de CPU % do host / equivalente em CPUs, soma de memória sem dupla contagem, classificação de precisão (`Exact`, `Partial`, `Estimated`, `Unavailable`) e agregação entre instâncias MUST ser determinística e testável sem depender de VMs em execução nem da interface gráfica.

### Key Entities *(include if feature involves data)*

- **Measurement Accuracy**: classificação explícita da confiabilidade de uma medição ou agregado — `Exact`, `Partial`, `Estimated` ou `Unavailable`, acompanhada opcionalmente de motivo/limitação legível.
- **Instance Process Set**: conjunto validado de PIDs no host atribuídos com segurança a uma instância (processo principal do `hostagent`, processo do hipervisor e descendentes verificados), com identidade de início do processo para detectar reinício ou reutilização de PID.
- **Instance Host Consumption**: consumo atual no computador hospedeiro atribuível a uma instância — `CPUPercentOfHost`, `EquivalentCPUs`, `MemoryBytes`, `Accuracy` e `LimitationNote` — distinguindo capacidade total do host de núcleos individuais e evitando dupla contagem de páginas compartilhadas.
- **Aggregated Instance Consumption**: soma consolidada em `AllocationSummary` (ou estrutura complementar em `Resources`) do consumo efetivo no host de todas as instâncias em execução, com `Accuracy` (`Exact`, `Partial`, `Estimated`, `Unavailable`) e contagem de instâncias medidas vs. em execução.
- **Chart Metric (extended)**: adição de `ChartInstanceHostCPU` (`% of host`) e `ChartInstanceHostMemory` (bytes IEC) às séries temporais suportadas por `HistoryStore` e pelo diálogo modal de gráfico.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes unitários e de contrato, processos são atribuídos apenas por arquivos PID validados no diretório da instância e árvore verificada pelo SO; arquivos ausentes, inválidos, symlinks ou de titularidade alheia degradam para `Not available`, e zero processos são atribuídos por heurística de nome.
- **SC-002**: Em instâncias Linux e não-Linux em execução no ambiente validado (Linux AMD64 + QEMU), **Host CPU** exibe simultaneamente `% of host` e equivalente em CPUs (com 1ª amostra `Not available`, nunca `0%`), e **Host memory** utiliza contabilização sem dupla contagem de páginas compartilhadas (PSS, ou `Estimated` quando apenas RSS estiver disponível).
- **SC-003**: No diálogo **Resources**, 100% das comparações entre recursos configurados (*allocated*) e consumo agregado efetivo das instâncias permanecem claramente distinguidas, e cenários onde ao menos uma instância em execução tem medição incompleta ou indisponível marcam explicitamente o agregado como `Partial`.
- **SC-004**: Clicar ou acionar por teclado **Host CPU ↗** ou **Host memory ↗** na aba **Monitoring** abre o gráfico temporal correspondente com atualização ao vivo, lacunas sem interpolação, histórico consultável após desligar a instância até expirar e retorno de foco ao fechar por `Esc`/`Close` em 100% dos casos.
- **SC-005**: A aba **Monitoring** preserva a altura fixa do quadro de abas da `019`, e todas as telas afetadas cabem em **800 × 600** e **1024 × 768** nos temas claro e escuro sem cortes nem falhas de acessibilidade.
- **SC-006**: Nenhum privilégio elevado, agente nas VMs ou modificação nas instâncias é exigido, e 100% dos quality gates (`make verify`, incluindo cobertura >= 80% no código novo, `-race`, integração no Lima `2.0.0` e `2.3.0`, `govulncheck` e SonarQube `PASSED`) são aprovados.

## Out of Scope

- Gerenciamento ou encerramento de processos do computador hospedeiro a partir do Lima Desktop.
- Atribuição heurística de processos pelo nome do executável, linha de comando sem vínculo com PIDs do Lima ou variáveis de ambiente arbitrárias.
- Monitoramento individual por processo dentro da lista da instância (apenas o consumo agregado da instância no host e sua classificação de precisão).
- Exportação de métricas, alertas/thresholds, persistência em disco entre reinicializações, GPUs ou sensores físicos.

## Assumptions

- Esta funcionalidade constrói diretamente sobre a `022-resource-monitoring` e a `023-monitoring-activity-history` já integradas em `dev`.
- A plataforma inicial validada é **Linux AMD64** com driver **QEMU** e Lima **2.0.0** a **2.3.0**; o comportamento em **macOS** (`vz`/`qemu`) e **Windows** (`wsl2`/`qemu`) mantém compatibilidade de compilação e degrada graciosamente para `Not available` até especificação própria de plataforma (Princípio VII).
- Em sistemas Linux modernos (kernel >= 4.14), `/proc/<pid>/smaps_rollup` fornece `Pss` para processos pertencentes ao usuário corrente sem exigir privilégios de `root`.
- A documentação do produto (`README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/024-instance-host-consumption.md`) será atualizada junto com a implementação.
