# Feature Specification: Resource Monitoring

**Feature Branch**: `022-resource-monitoring`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Supersession** *(não normativa; nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md))*: Parcialmente substituída por [026](../026-monitoring-cards/spec.md) (FR-004: campos da aba **Monitoring**), [027](../027-host-io-activity/spec.md) (FR-010: aba **Monitoring**; FR-011: resumo de instâncias em **Resources**), [029](../029-global-monitoring-toggle/spec.md) (FR-001: remove os controles rápidos do FR-014 desta spec, que a `026`, a `027` e a `028` mantiveram) e [030](../030-monitoring-cleanup/spec.md) (FR-002: load average, swap e kernel; FR-004: **Host disk used**). Arquivos do monitoramento como `internal/ui/chart_*.go` e `internal/inventory/monitoring_history.go` foram removidos nos commits `53a0097` (`027`) e `49a46e8` (`030`).

**Input**: Primeira fatia (de 3) da funcionalidade Resource Monitoring do Lima Desktop: visão textual do consumo de recursos do sistema operacional hospedeiro (Host) e consolidação dos recursos configurados nas instâncias em um diálogo modal acessível pela barra superior (**Resources**), visão textual do uso atual de recursos da instância Linux selecionada e do espaço efetivamente ocupado no disco do host na nova aba **Monitoring** do painel de detalhes, e seção **Monitoring** em **Settings** com habilitação independente para Host e Instâncias (ambos desabilitados por padrão), sincronizada com controles rápidos nas respectivas visões.

## Clarifications

### Session 2026-12-03

- Q: A funcionalidade completa de monitoramento entra em uma única especificação ou será fatiada? → A: Fatiada em 3 especificações incrementais (Princípio II), usando a numeração reservada pelo responsável:
  - **022 (`Resource Monitoring`)**: visão textual do host e consolidação de recursos configurados (diálogo **Resources** na barra superior), visão textual das métricas atuais do guest Linux selecionado e espaço em disco no host (aba **Monitoring** nos detalhes), controles e preferências em **Settings → Monitoring** e ciclo de vida completo de coleta.
  - **023 (futura — atividade, histórico e gráficos)**: taxas de leitura/escrita de disco (`KiB/s`, `MiB/s`), taxas de rede (`bps`, `kbps`, `Mbps`) e volumes acumulados (IEC bytes), histórico limitado em memória, abertura de gráficos temporais em diálogo separado ao clicar na métrica (incluindo detalhamento por vCPU) e configuração de intervalo de coleta e retenção em **Settings → Monitoring**.
  - **024 (futura — consumo de processos no host por instância)**: CPU e memória do host atribuíveis por instância (sem heurísticas ambíguas por nome) e consumo agregado efetivo das instâncias no diálogo **Resources**.
- Q: Como apresentar as métricas na aba **Monitoring** sem quebrar a altura fixa do painel de detalhes (`019`)? → A: Apenas informação textual compacta na aba **Monitoring**, preservando o encaixe em `800 × 600` e `1024 × 768`; a abertura de gráficos temporais em diálogo separado ao clicar em uma métrica entra na especificação `023`.
- Q: O monitoramento do guest deve coletar métricas de todas as VMs em execução ou apenas da instância selecionada? → A: Somente da instância atualmente selecionada, reduzindo o consumo de recursos da própria coleta.
- Q: Como devem funcionar os controles de habilitação? → A: Dois controles independentes — **Host monitoring** e **Instance monitoring** — ambos **desabilitados por padrão**, persistidos entre reinicializações na nova seção **Monitoring** de **Settings** e espelhados por controles rápidos no diálogo **Resources** (Host) e na aba **Monitoring** (Instância).
- Q: Qual o impacto sobre a [002-visual-identity](../002-visual-identity/spec.md) (FR-023)? → A: Esta especificação estende o FR-023 da `002` para incluir as preferências de habilitação de monitoramento além da escolha de tema, mantendo `002` inalterada como registro histórico.

## Background

O Lima Desktop já exibe os recursos **configurados** (*allocated*) de cada instância nos cartões superiores do painel de detalhes (`Allocated CPUs`, `Allocated memory`, `Allocated disk`, definidos em [001](../001-instance-manager/spec.md)) e os metadados estáticos da máquina nas abas **Overview**, **Storage** e **Network** ([019](../019-instance-tabs/spec.md), [018](../018-network-management/spec.md) e [025](../025-forwarded-ports/spec.md)).

Contudo, o usuário ainda não consegue ver, dentro da aplicação, quanto dos recursos do computador hospedeiro está em uso, quanto das capacidades configuradas está alocado nas instâncias ativas nem qual é o consumo real de CPU, memória e disco dentro de uma instância Linux em execução (ou o espaço real que ela ocupa no disco do computador).

Esta primeira entrega introduz o monitoramento local, somente leitura, sem agentes dentro das VMs e sem privilégios elevados, mantendo o monitoramento **desabilitado por padrão** para que não haja custo operacional quando o usuário não estiver acompanhando recursos.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Monitor the Selected Running Linux Instance (Priority: P1)

O usuário seleciona uma máquina virtual Linux em execução, abre a aba **Monitoring** no painel de detalhes, habilita o monitoramento de instâncias (caso ainda esteja desabilitado) e acompanha em formato textual o uso atual de CPU, memória, swap, disco raiz, informações complementares do sistema convidado e espaço efetivamente ocupado pela instância no disco do computador, distinguindo esses valores dos recursos configurados nos cartões superiores.

**Why this priority**: Permite identificar rapidamente gargalos de CPU, memória ou espaço em disco dentro da VM em uso, que é a necessidade operacional imediata ao administrar instâncias locais.

**Independent Test**: Com uma instância Linux em execução selecionada, abrir a aba **Monitoring**, verificar o estado inicial desabilitado, ativar o monitoramento pelo controle rápido da aba, aguardar duas coletas consecutivas e conferir CPU % (normalizada entre 0% e 100%), load average (1/5/15 min), memória usada/disponível/total/%, swap, disco raiz usado/disponível/total/%, kernel, uptime, espaço ocupado no host e horário da última atualização; em seguida selecionar uma instância desligada e uma não-Linux e confirmar os respectivos estados.

**Acceptance Scenarios**:

1. **Given** a aplicação recém-aberta com configuração padrão (monitoramento de instâncias desabilitado) e uma instância Linux `Running` selecionada, **When** o usuário abre a aba **Monitoring**, **Then** vê claramente que o monitoramento de instâncias está desabilitado, sem nenhuma coleta periódica ativa, com um controle rápido para habilitá-lo.
2. **Given** a aba **Monitoring** aberta em uma instância Linux `Running`, **When** o usuário habilita o monitoramento de instâncias, **Then** a coleta inicia imediatamente sem bloquear a interface; na primeira amostra, métricas instantâneas (memória, swap, disco raiz, load average, kernel, uptime e espaço no host) são exibidas assim que disponíveis, enquanto o percentual de CPU aparece como `Not available` até haver uma segunda amostra válida para o cálculo temporal.
3. **Given** o monitoramento de instâncias habilitado e duas ou mais amostras coletadas com sucesso na instância Linux selecionada, **When** o usuário observa a aba **Monitoring**, **Then** vê de forma textual e clara:
   - utilização total de CPU do guest normalizada entre 0% e 100% e quantidade de vCPUs reconhecidas pelo guest, claramente separadas do load average (1, 5 e 15 minutos);
   - memória total reconhecida pelo guest (distinta de `Allocated memory`), memória utilizada (descontando caches recuperáveis), memória disponível, percentual de utilização e swap (utilizado e total, ou indicação de ausência de swap);
   - armazenamento do sistema de arquivos raiz (utilizado, disponível, total e percentual), sem contabilizar sistemas de arquivos temporários, virtuais ou compartilhados com o host;
   - espaço efetivamente ocupado pela instância no disco do host (blocos reais alocados no diretório da instância, claramente identificado como diferente de `Allocated disk` e excluindo discos adicionais);
   - versão do kernel, tempo de atividade (`uptime`) e horário da última coleta bem-sucedida.
4. **Given** o monitoramento de instâncias habilitado e a aba **Monitoring** selecionada, **When** o usuário seleciona outra instância na lista, **Then** a aba **Monitoring** permanece selecionada, a coleta anterior é descartada sem sobrescrever a nova instância e o monitoramento passa a acompanhar exclusivamente a nova instância selecionada.
5. **Given** uma instância em estado diferente de `Running` (como `Stopped`) ou com sistema convidado diferente de Linux (como Windows ou FreeBSD), **When** o usuário observa a aba **Monitoring**, **Then** nenhuma coleta interna do guest é executada, a instância desligada nunca é iniciada automaticamente e a interface exibe explicitamente o motivo (`Not running` ou limitação a convidados Linux), mantendo o espaço ocupado no host quando disponível.

---

### User Story 2 - View Host Resources and Consolidated Allocation Overview (Priority: P2)

O usuário aciona o novo ícone **Resources** na barra superior (ao lado de **Disks** e **Networks**) e visualiza, em um diálogo modal dedicado, os recursos disponíveis e utilizados pelo computador hospedeiro junto com um resumo consolidado das instâncias e dos recursos configurados nas VMs em execução.

**Why this priority**: Permite avaliar se o computador hospedeiro tem folga de CPU, memória e disco antes de iniciar ou redimensionar instâncias, funcionando independentemente de haver alguma VM em execução.

**Independent Test**: Com nenhuma instância em execução (e depois com uma ou mais instâncias ligadas, inclusive com soma de vCPUs ou memória superior à do host), abrir **Resources** pela barra superior, confirmar o estado inicial desabilitado do monitoramento do host, habilitá-lo pelo controle rápido do diálogo e conferir CPUs lógicas, CPU %, memória (usada/disponível/total/%), espaço do sistema de arquivos onde ficam as instâncias do Lima, contagem de instâncias e soma de recursos configurados comparada à capacidade do host; confirmar também a legenda do ícone no diálogo **Help**.

**Acceptance Scenarios**:

1. **Given** a janela principal aberta, **When** o usuário observa a barra superior, **Then** vê o botão somente ícone **Resources** no grupo central ao lado de **Disks** e **Networks** (`[Disks] [Networks] [Resources] | [Refresh] [Settings] [Help]`), acessível mesmo quando nenhuma instância está em execução.
2. **Given** o botão **Resources** acionado, **When** o diálogo modal abre com o monitoramento do host desabilitado (padrão), **Then** o resumo consolidado das instâncias (total, em execução, desligadas e soma de vCPUs/memória configuradas nas instâncias em execução, quando o inventário do Lima estiver disponível) é exibido, enquanto as métricas periódicas do host aparecem como desabilitadas com um controle rápido para habilitá-las.
3. **Given** o monitoramento do host habilitado no diálogo **Resources**, **When** as amostras são coletadas, **Then** o diálogo exibe separadamente das métricas das instâncias: quantidade de CPUs lógicas, percentual total de CPU (indisponível na 1ª amostra), memória total, utilizada (descontando caches recuperáveis), disponível e percentual, capacidade/utilização/disponibilidade do sistema de arquivos que armazena as instâncias do Lima e horário da última coleta bem-sucedida.
4. **Given** instâncias em execução cuja soma de vCPUs ou memória configuradas excede a capacidade física do host, **When** o usuário consulta a visão consolidada em **Resources**, **Then** os totais são claramente rotulados como recursos configurados (*allocated*) em comparação com a capacidade do host, sem apresentá-los como consumo efetivo nem como erro.
5. **Given** o diálogo **Resources** aberto, **When** o usuário pressiona `Esc` ou aciona **Close**, **Then** o diálogo fecha e o foco retorna ao botão **Resources**; ao abrir o diálogo **Help**, o novo ícone **Resources** aparece documentado na legenda da barra superior.

---

### User Story 3 - Configure Monitoring Preferences and Guarantee Clean Lifecycle (Priority: P3)

O usuário gerencia de forma centralizada a habilitação do monitoramento do host e das instâncias na seção **Monitoring** do diálogo **Settings**, mantém suas escolhas preservadas entre reinicializações da aplicação e conta com acompanhamento automático do ciclo de vida das instâncias e encerramento limpo ao fechar o Lima Desktop.

**Why this priority**: Centraliza a governança do recurso junto às demais configurações da aplicação, garante persistência das preferências do usuário e assegura que o monitoramento acompanhe mudanças de estado sem vazamento de recursos nem interferência nas VMs.

**Independent Test**: Abrir **Settings**, confirmar que **Troubleshoot** continua selecionado por padrão e navegar até **Monitoring**; alternar os dois controles, confirmar sincronização imediata com a aba **Monitoring** e o diálogo **Resources**, fechar e reabrir a aplicação para confirmar persistência; durante monitoramento ativo, desligar, reiniciar e excluir a instância selecionada e encerrar a aplicação verificando que nenhuma coleta permanece ativa e que as VMs em execução continuam rodando normalmente.

**Acceptance Scenarios**:

1. **Given** a janela principal aberta, **When** o usuário abre **Settings**, **Then** a seção **Troubleshoot** continua selecionada inicialmente (preservando o comportamento da `016`) e a lista de seções inclui a nova seção **Monitoring**.
2. **Given** a seção **Monitoring** aberta em **Settings**, **When** o usuário visualiza os controles, **Then** encontra dois interruptores independentes — **Host monitoring** e **Instance monitoring** — refletindo o estado atual; alterar qualquer um deles aplica-se imediatamente, sincroniza-se com o controle rápido da visão correspondente e permanece salvo após reiniciar a aplicação.
3. **Given** monitoramento de host ou de instâncias desabilitado, **When** o usuário observa a aplicação ao longo do tempo, **Then** nenhuma coleta periódica correspondente permanece em execução.
4. **Given** uma instância Linux selecionada com monitoramento habilitado, **When** a instância é iniciada, desligada, reiniciada ou excluída (pela aplicação ou pela CLI do Lima), **Then**:
   - ao iniciar, a coleta começa automaticamente assim que a instância estiver em execução e acessível;
   - ao desligar, a coleta do guest é interrompida imediatamente e a última amostra deixa de ser exibida como utilização atual;
   - ao reiniciar, as referências de contadores acumulados são descartadas para evitar percentuais inválidos;
   - ao excluir, a coleta é encerrada e todos os dados em memória da instância removida são liberados.
5. **Given** coletas em andamento ao encerrar o Lima Desktop, **When** o usuário fecha a aplicação, **Then** todas as atividades periódicas de monitoramento são canceladas e encerradas corretamente, nenhum processo próprio de monitoramento permanece ativo e todas as máquinas virtuais em execução continuam funcionando normalmente.

---

### Edge Cases

- **Estado inicial padrão (primeira execução ou preferências limpas)**: tanto **Host monitoring** quanto **Instance monitoring** iniciam desabilitados; nenhuma coleta periódica roda até ação explícita do usuário.
- **Preferências armazenadas inválidas ou corrompidas**: valores desconhecidos são ignorados e revertidos de forma segura para o padrão (desabilitado), sem impedir a abertura da aplicação.
- **Nenhuma instância existente ou nenhuma selecionada**: o painel de detalhes mantém o estado vazio sem abas, enquanto o botão **Resources** na barra superior continua acessível e exibe os dados do host (quando habilitado) e contagem zerada de instâncias.
- **Ambiente Lima indisponível (tela de setup ou erro de listagem)**: o diálogo **Resources** continua acessível para métricas do host (se habilitado), identificando a seção de instâncias como indisponível (`Not available`), nunca como zero instâncias; o espaço do sistema de arquivos do `LIMA_HOME` usa o caminho resolvido ou exibe `Not available` quando inacessível.
- **Instância em inicialização (`Starting`) ou ainda inacessível**: a aba **Monitoring** exibe estado claro de inicialização/aguardando acessibilidade, sem erro definitivo, e inicia a coleta automaticamente assim que a instância responder.
- **Instância em execução que não responde à coleta**: uma falha pontual ou timeout exibe estado de falha acionável (ou marca valores anteriores recentes como desatualizados, distinguindo-os claramente de valores atuais) e tenta recuperar automaticamente nos ciclos seguintes sem travar a interface.
- **Falhas consecutivas de coleta**: a aplicação permanece responsiva, não acumula requisições pendentes e informa de maneira clara o motivo da falha sem mascará-la como valores iguais a zero.
- **Coleta que demora mais que o intervalo de 5 segundos ou excede o timeout**: a coleta em curso é limitada por timeout e o próximo ciclo nunca inicia sobreposto ao anterior nem acumula filas de execução.
- **Coleta que retorna informações parciais**: cada métrica é validada individualmente; as métricas válidas são exibidas normalmente e as ausentes ou ilegíveis aparecem como `Not available`, sem descartar o conjunto inteiro.
- **Troca rápida de instância selecionada durante uma coleta em andamento**: resultados provenientes da instância anterior são descartados e nunca exibidos na instância atualmente selecionada.
- **Instância desligada, reiniciada ou excluída durante uma coleta em andamento**: a coleta em curso é cancelada ou seu resultado obsoleto é descartado, sem exibir erro falso após o encerramento esperado da instância.
- **Instância criada externamente pela CLI do Lima**: assim que aparece na listagem e é selecionada, participa normalmente do monitoramento sem reiniciar a aplicação.
- **Convidado não-Linux (Windows, FreeBSD ou SO desconhecido)**: a aba **Monitoring** informa claramente que métricas internas do convidado estão disponíveis apenas para instâncias Linux, nunca executa coleta Linux contra o guest e exibe o espaço ocupado no host quando disponível.
- **Primeira amostra de CPU (host ou guest)**: exibida como `Not available` (ou indicação de coleta inicial) até que duas amostras válidas permitam calcular a variação temporal; nunca exibida como `0%`.
- **Reinício de contadores acumulados, alteração do relógio do sistema ou suspensão/retorno do host**: quando o intervalo temporal ou a variação dos contadores for inconsistente (negativa, nula ou após suspensão), a amostra de taxa/percentual temporal é descartada como `Not available` e usada como nova referência para o ciclo seguinte.
- **Memória reconhecida pelo guest diferente da memória configurada no Lima**: exibida fielmente com o valor reportado pelo guest, mantendo `Allocated memory` intacto no cartão superior para comparação.
- **Convidado sem swap configurado**: exibe explicitamente ausência de swap (ex.: `None` ou `0 B` somente quando confirmado que swap total é efetivamente zero no guest, distinto de `Not available` quando a leitura falhou).
- **Armazenamento com provisionamento thin/sparse e sistemas de arquivos compartilhados/virtuais**: o uso do disco raiz no guest desconsidera montagens temporárias, virtuais e pastas compartilhadas do host; o espaço ocupado no host contabiliza blocos efetivamente alocados no sistema de arquivos (não o tamanho lógico/aparente) e informa claramente que discos adicionais não entram nesse total.
- **Dados maliciosos ou malformados retornados pelo convidado**: textos como versão do kernel são tratados como entrada não confiável, sanitizados (sem caracteres de controle/ANSI e com limite de tamanho) e redigidos quando contiverem caminhos sensíveis.
- **Usuário desabilita o monitoramento ou fecha a aplicação durante uma coleta**: a operação de coleta em andamento é cancelada e qualquer resposta tardia é ignorada.
- **Abertura repetida do diálogo **Resources****: acionar o botão com o diálogo já aberto não abre uma segunda cópia.
- **Janela mínima (`800 × 600`) e padrão (`1024 × 768`)**: a barra superior com **Disks**, **Networks** e **Resources**, o diálogo **Resources**, a seção **Monitoring** em **Settings** e o painel de detalhes com 4 abas (**Overview**, **Storage**, **Network**, **Monitoring**) cabem sem cortar controles nos temas claro e escuro.

## Requirements *(mandatory)*

### Functional Requirements

#### Entry Points, Navigation and Layout

- **FR-001**: A barra superior MUST incluir o botão somente ícone **Resources** no grupo central de recursos, ao lado de **Disks** e **Networks** (`[Disks] [Networks] [Resources] | [Refresh] [Settings] [Help]`), com ícone original ou fornecido pelo toolkit gráfico já adotado (sem reproduzir material de terceiros). O botão MUST permanecer disponível independentemente de haver instâncias em execução ou do estado de prontidão do Lima (inclusive na tela de setup) e MUST ser documentado na legenda da barra superior no diálogo **Help**.
- **FR-002**: Acionar **Resources** MUST abrir o diálogo modal **Resources** sobre a janela principal, no mesmo padrão dos demais diálogos da aplicação, com botão **Close**, fechamento por `Esc` devolvendo o foco ao botão **Resources**, navegação por teclado e prevenção de múltiplas cópias abertas simultaneamente.
- **FR-003**: O quadro de abas do painel de detalhes da instância MUST incluir a quarta aba **Monitoring**, ao lado de **Overview**, **Storage** e **Network**, mantendo a navegação por teclado, identificação visual independente apenas de cor, seleção inicial em **Overview** ao abrir a aplicação e preservação da aba selecionada ao trocar de instância durante a sessão.
- **FR-004**: A aba **Monitoring** MUST apresentar informações em formato puramente textual e compacto, mantendo a altura fixa do quadro de abas definida em [019](../019-instance-tabs/spec.md) (FR-008) e reutilizando os cartões de recursos alocados (`Allocated CPUs`, `Allocated memory`, `Allocated disk`) e os campos da aba `Overview` (`Guest OS`, `Architecture`, `Virtualization driver`) sem duplicá-los. A estrutura textual dos campos MUST permitir evoluir na especificação `023` para abertura de gráficos sob demanda sem redesenho estrutural do painel.
- **FR-005**: Todos os textos visíveis na interface gráfica (títulos de diálogo, aba, rótulos de métricas, estados e mensagens de indisponibilidade/falha) MUST utilizar inglês, mantendo consistência com o restante do Lima Desktop.

#### Host Resource Monitoring and Consolidated Overview

- **FR-006**: Quando **Host monitoring** estiver habilitado, a aplicação MUST coletar periodicamente as métricas do sistema operacional hospedeiro e o diálogo **Resources** MUST exibi-las em seção separada das métricas de instâncias:
  - quantidade de CPUs lógicas do host;
  - percentual total de utilização de CPU do host (normalizado entre 0% e 100%, apresentado como `Not available` na primeira amostra até existir variação temporal válida);
  - memória do host: total, utilizada (calculada de modo a considerar a memória efetivamente disponível para novas alocações, sem tratar caches recuperáveis como memória indisponível), disponível e percentual de utilização;
  - armazenamento do sistema de arquivos onde residem as instâncias do Lima (`LIMA_HOME`): capacidade total, utilizada, disponível e percentual de utilização;
  - horário da última coleta bem-sucedida do host.
- **FR-007**: O diálogo **Resources** MUST exibir uma visão consolidada das instâncias observadas contendo: quantidade total de instâncias, em execução e desligadas, soma de vCPUs configuradas nas instâncias em execução e soma de memória configurada nas instâncias em execução comparadas à capacidade física de CPU e memória do host. A interface MUST identificar explicitamente esses totais como recursos configurados (*allocated*), permitindo que excedam a capacidade física do host sem apresentá-los como consumo efetivo. Quando o inventário de instâncias não estiver disponível ou algum valor de recurso configurado não for reportado pelo Lima, o agregado afetado MUST indicar indisponibilidade ou parcialidade, nunca assumindo zero.

#### Selected Instance Guest Monitoring and Host Storage Footprint

- **FR-008**: Quando **Instance monitoring** estiver habilitado, a aplicação MUST coletar métricas internas do guest **somente para a instância atualmente selecionada**, e somente quando essa instância estiver em estado `Running` e possuir sistema operacional convidado Linux (`OS == Linux`). A coleta MUST NOT iniciar uma instância desligada nem executar coleta Linux contra convidados não-Linux (Windows, FreeBSD ou desconhecido).
- **FR-009**: Para a instância Linux selecionada em execução, a aba **Monitoring** MUST exibir as seguintes métricas do guest, diferenciando claramente métricas instantâneas, contadores/taxas temporais e capacidades configuradas:
  - **Guest CPU**: percentual total de utilização de CPU normalizado entre 0% e 100% sobre a capacidade total da VM (primeira amostra exibida como `Not available`), quantidade de vCPUs reconhecidas pelo guest e load average de 1, 5 e 15 minutos quando disponível, distinguindo claramente percentual de CPU de load average;
  - **Guest Memory**: memória total reconhecida pelo guest (distinta de `Allocated memory`), memória utilizada (considerando a memória efetivamente disponível para novas alocações, evitando interpretar caches recuperáveis como memória indisponível), memória disponível, percentual de utilização, capacidade total de swap e swap utilizado;
  - **Guest Root Storage**: capacidade total, capacidade utilizada, capacidade disponível e percentual de utilização do sistema de arquivos raiz da máquina virtual, excluindo sistemas de arquivos temporários, virtuais ou compartilhados com o host;
  - **Guest System Information (complementar)**: versão do kernel, tempo de atividade (`uptime`) e horário da última coleta bem-sucedida.
- **FR-010**: Para a instância selecionada (quando o diretório da instância existir no host e **Instance monitoring** estiver habilitado), a aba **Monitoring** MUST exibir o espaço efetivamente ocupado no sistema de arquivos do host pelos arquivos do diretório da instância, baseado no espaço real alocado em disco (evitando superestimativa em arquivos *thin-provisioned*/*sparse*), distinguindo-o explicitamente da capacidade virtual configurada (`Allocated disk`) e do uso interno do sistema de arquivos raiz do guest, e deixando claro que discos adicionais gerenciados separadamente não entram nesse valor.
- **FR-011**: O Lima MUST permanecer como a única fonte de verdade para os recursos configurados e para o estado das instâncias; a coleta de monitoramento MUST ser estritamente de leitura, sem instalação de agentes ou serviços dentro da máquina virtual, sem privilégios administrativos adicionais e sem modificação de configurações do Lima ou da instância.

#### Configuration, Controls and Persistence

- **FR-012**: O diálogo **Settings** ([016](../016-settings-window/spec.md)) MUST incluir a nova seção **Monitoring** na lista de seções, preservando **Troubleshoot** como a primeira seção selecionada ao abrir **Settings**. Este requisito substitui o FR-003 e o FR-009 da [016-settings-window](../016-settings-window/spec.md), mantendo `016` inalterada como registro histórico (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).
- **FR-013**: A seção **Monitoring** em **Settings** MUST oferecer dois controles independentes:
  - **Host monitoring** (desabilitado por padrão);
  - **Instance monitoring** (desabilitado por padrão).
  As escolhas MUST ser aplicadas imediatamente e persistidas entre reinicializações da aplicação, com validação de entrada na leitura das preferências (valores desconhecidos caem no padrão desabilitado). Este requisito estende o `FR-023` da [002-visual-identity](../002-visual-identity/spec.md).
- **FR-014**: O diálogo **Resources** MUST incluir um controle rápido para habilitar ou desabilitar **Host monitoring**, e a aba **Monitoring** MUST incluir um controle rápido para habilitar ou desabilitar **Instance monitoring**. Os controles rápidos MUST refletir e atualizar exatamente as mesmas preferências exibidas em **Settings → Monitoring**, de modo imediato e sincronizado.
- **FR-015**: Quando **Host monitoring** estiver desabilitado, nenhuma coleta periódica de métricas do host MUST permanecer ativa. Quando **Instance monitoring** estiver desabilitado, nenhuma coleta periódica de métricas de instâncias MUST permanecer ativa.

#### Periodic Collection, States, Units and Lifecycle

- **FR-016**: Quando habilitada, a coleta periódica MUST operar em intervalo inicial fixo de 5 segundos (a configuração de intervalo e retenção pertence à especificação `023`), sem bloquear a interface gráfica, com limite explícito de tempo (timeout) por coleta, impedindo coletas simultâneas conflitantes para o mesmo alvo, evitando o acúmulo de solicitações pendentes quando uma coleta exceder o intervalo, isolando falhas entre host e instância e recuperando-se automaticamente após falhas transitórias.
- **FR-017**: A aplicação MUST descartar resultados de coletas obsoletas (originados de uma instância selecionada anteriormente, de um estado anterior da instância ou recebidos após o monitoramento ser desabilitado), de modo que dados antigos nunca substituam o estado atual nem apareçam na instância errada.
- **FR-018**: A aplicação MUST acompanhar automaticamente o ciclo de vida das instâncias e da própria aplicação:
  - ao iniciar a instância selecionada, começar a coleta do guest assim que estiver em execução e acessível;
  - ao desligar a instância selecionada, interromper imediatamente a coleta do guest e não exibir a última amostra como utilização atual;
  - ao reiniciar a instância selecionada (ou diante de reinício de contadores, regressão de relógio ou retorno de suspensão), descartar a referência temporal anterior e recalcular a utilização a partir de uma nova baseline válida;
  - ao excluir a instância selecionada, encerrar a coleta e liberar os dados em memória associados;
  - ao encerrar o Lima Desktop, cancelar e finalizar todas as atividades de monitoramento sem deixar processos próprios ativos e sem interromper máquinas virtuais em execução.
- **FR-019**: A interface MUST distinguir visualmente e textualmente os seguintes estados, sem nunca representar informação indisponível como valor igual a zero:
  - métricas atuais;
  - métricas desatualizadas (quando uma coleta subsequente falha após uma coleta anterior bem-sucedida, informando o horário da última atualização e o problema);
  - métricas indisponíveis (`Not available`, com explicação quando aplicável);
  - monitoramento desabilitado;
  - instância desligada (`Not running`);
  - instância iniciando / aguardando acessibilidade;
  - convidado não-Linux (métricas internas do guest indisponíveis);
  - coleta inicial em andamento;
  - falha de coleta (com mensagem estruturada e acionável).
- **FR-020**: Todas as capacidades e volumes de memória e armazenamento MUST ser apresentados de forma consistente em unidades IEC (`B`, `KiB`, `MiB`, `GiB`, `TiB`), alinhados ao padrão vigente do Lima Desktop.
- **FR-021**: Todos os dados retornados pelo sistema operacional convidado MUST ser tratados como entrada não confiável, validados quanto a formato e faixa válida, sanitizados contra caracteres de controle e sequências de escape e redigidos antes de chegar à interface ou aos logs.
- **FR-022**: A barra superior atualizada, o diálogo **Resources**, o diálogo **Settings** com a seção **Monitoring** e o painel de detalhes com 4 abas MUST caber em **800 × 600** e **1024 × 768**, nos temas claro e escuro, sem cortar controles nem quebrar a acessibilidade por teclado.

### Non-Functional Requirements

- **NFR-001 (Security)**: A coleta de monitoramento MUST executar com os privilégios do usuário corrente, sem exigir root, sem interpolação shell de nomes de instâncias ou entradas externas e sem expor dados sensíveis em logs ou mensagens de erro.
- **NFR-002 (UI Responsiveness)**: Nenhuma operação de coleta de host ou de guest MUST bloquear a interação da interface gráfica (troca de seleção, navegação entre abas, abertura/fechamento de diálogos ou encerramento da janela).
- **NFR-003 (Proportional Resource Overhead)**: A coleta periódica MUST manter consumo de CPU e memória proporcional à finalidade (coletando apenas do host quando habilitado e apenas da instância selecionada quando habilitado, minimizando a quantidade de operações por ciclo). Metas quantitativas de overhead por ciclo serão validadas empiricamente na etapa de planejamento e pesquisa (`research.md`).
- **NFR-004 (Bounded Memory)**: O estado de monitoramento em memória MUST permanecer estritamente limitado à amostra atual e à referência anterior necessária para cálculo temporal (sem acumular histórico ilimitado nesta fatia).
- **NFR-005 (Fault Isolation & Recovery)**: Falhas na coleta de uma instância MUST NOT afetar o monitoramento do host nem a administração normal das instâncias; falhas transitórias MUST se recuperar automaticamente nos ciclos seguintes.
- **NFR-006 (Clean Shutdown)**: O encerramento do Lima Desktop MUST finalizar todas as tarefas de coleta em andamento de forma determinística, sem deixar processos órfãos nem interromper máquinas virtuais.
- **NFR-007 (Guest & Driver Compatibility)**: A coleta de métricas do guest MUST funcionar de forma consistente entre distribuições Linux comuns suportadas pelo Lima (como Ubuntu, Debian, Alpine e Fedora) e respeitar as capacidades do driver de virtualização e da versão instalada do Lima (2.0.0 até 2.3.0), degradando graciosamente para `Not available` quando uma métrica específica não estiver presente.
- **NFR-008 (Cross-Platform Architecture)**: Linux AMD64 é a plataforma inicial de referência validada; a arquitetura MUST preservar a compatibilidade com macOS e Windows, isolando particularidades de sistema operacional e permitindo compilação/verificação multiplataforma sem impedir execução futura nessas plataformas (Princípio VII).
- **NFR-009 (Testability)**: Toda a lógica de cálculo de métricas, normalização, validação, detecção de reinício de contadores, transições de estado e regras de disponibilidade MUST ser determinística e testável sem depender de uma instalação real do Lima nem da interface gráfica.

### Key Entities *(include if feature involves data)*

- **Host**: representa o computador hospedeiro onde o Lima Desktop executa; fornece capacidade física de CPU, memória e sistema de arquivos das instâncias, independente da existência de VMs ativas.
- **Instance**: máquina virtual gerenciada pelo Lima (entidade existente), identificada pelo nome, com estado de ciclo de vida, sistema operacional convidado, diretório local e **Allocated Resources** (reutilizados da `001`/`019`).
- **Host Metrics**: retrato mais recente dos recursos do hospedeiro — CPUs lógicas, utilização percentual de CPU (quando há baseline), memória (total, utilizada, disponível, percentual), armazenamento do sistema de arquivos do `LIMA_HOME` (total, utilizado, disponível, percentual) e horário da última coleta bem-sucedida.
- **Consolidated Allocation Summary**: agregação somente leitura derivada do inventário observado do Lima e da capacidade do **Host** — total de instâncias, contagem de instâncias em execução e desligadas, soma de vCPUs configuradas nas instâncias em execução, soma de memória configurada nas instâncias em execução e indicador de completude/parcialidade.
- **Guest Metrics**: retrato mais recente dos recursos internos da instância Linux selecionada — CPU (percentual normalizado, vCPUs reconhecidas, load average 1/5/15 min), memória (total reconhecida, utilizada, disponível, percentual), swap (total, utilizado, ausência confirmada vs. indisponível), sistema de arquivos raiz (total, utilizado, disponível, percentual), versão do kernel, tempo de atividade (`uptime`) e horário da última coleta bem-sucedida.
- **Instance Host Storage Footprint**: espaço real em blocos ocupado no sistema de arquivos do host pelo diretório da instância selecionada, distinto da capacidade virtual configurada e de discos adicionais.
- **Metric Availability**: classificação explícita de cada métrica individual entre disponível, indisponível (`Not available`, com motivo quando relevante) ou aguardando amostra inicial (para métricas temporais), impedindo que ausências sejam confundidas com zero.
- **Collection Status**: estado operacional da coleta para um alvo (host ou instância selecionada) — desabilitado, inativo (instância desligada ou não-Linux), aguardando acessibilidade, coletando inicialmente, atualizado, desatualizado (com último horário válido e erro recente) ou falha de coleta.
- **Monitoring Configuration**: preferências persistidas do usuário contendo dois sinalizadores independentes (`HostMonitoringEnabled` e `InstanceMonitoringEnabled`), ambos falsos por padrão, refletidos igualmente em **Settings → Monitoring** e nos controles rápidos das visões.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Na primeira abertura (ou com preferências padrão), 100% dos monitoramentos iniciam desabilitados e **zero** coletas periódicas de host ou de instâncias são executadas até que o usuário habilite explicitamente a opção desejada.
- **SC-002**: Com o monitoramento de instâncias habilitado em uma instância Linux em execução, 100% dos valores exibidos (CPU %, load average, memória, swap, disco raiz, kernel, uptime e espaço ocupado no host) correspondem às informações reportadas pelos respectivos sistemas operacionais (dentro da variação natural entre instantes de amostragem) e permanecem claramente distinguidos dos recursos configurados nos cartões superiores.
- **SC-003**: Em 100% dos cenários de primeira amostra temporal, métrica ausente, falha de leitura, instância desligada ou convidado não-Linux, nenhuma métrica indisponível é exibida como `0` ou `0%`, sendo apresentada com o estado adequado (`Not available`, `Not running` ou explicação clara).
- **SC-004**: Em 100% das verificações com múltiplas instâncias em execução, apenas a instância atualmente selecionada tem métricas do guest coletadas; ao trocar de instância, desligar ou excluir a instância selecionada, nenhuma amostra obsoleta substitui o estado da nova seleção nem permanece exibida como uso atual.
- **SC-005**: O diálogo **Resources** exibe métricas do host (quando habilitado) e o resumo consolidado mesmo com 0 instâncias em execução, e representa corretamente cenários de *overcommit* (soma de recursos configurados acima da capacidade física do host) sem apresentá-los como consumo efetivo.
- **SC-006**: Alternar **Host monitoring** ou **Instance monitoring** em **Settings → Monitoring** ou nos controles rápidos sincroniza imediatamente as visões, interrompe imediatamente coletas quando desabilitado e preserva o estado em 100% das reinicializações da aplicação.
- **SC-007**: Ao reiniciar a instância selecionada ou simular regressão de relógio / reinício de contadores, 100% dos percentuais de CPU inválidos são descartados e recalculados corretamente a partir da nova referência temporal.
- **SC-008**: A interface permanece responsiva durante todas as coletas (inclusive sob timeouts ou falhas consecutivas), e ao encerrar o Lima Desktop 100% das tarefas de monitoramento terminam sem deixar processos próprios ativos e sem interromper nenhuma máquina virtual em execução.
- **SC-009**: A barra superior, o diálogo **Resources**, o diálogo **Settings** (com **Troubleshoot** ainda acessível em 1 clique e **Monitoring** como segunda seção) e o painel de detalhes com 4 abas cabem em **800 × 600** e **1024 × 768**, nos temas claro e escuro, com navegação completa por teclado e retorno de foco ao fechar diálogos.
- **SC-010**: Nenhuma modificação é realizada nas máquinas virtuais ou na configuração do Lima pelo monitoramento, nenhum agente adicional ou privilégio administrativo elevado é exigido, e 100% dos quality gates do projeto (`make verify`) permanecem aprovados com cobertura mínima de 80% no código novo.

## Out of Scope

As seguintes capacidades estão explicitamente fora desta especificação (parte delas reservada para as especificações `023` e `024`):

- Taxas de leitura e escrita de disco (I/O) e taxas/volumes de rede (RX/TX) — reservado para a especificação `023`.
- Histórico temporal em memória, gráficos sob demanda ao clicar em métricas e detalhamento de CPU por vCPU — reservado para a especificação `023`.
- Configuração de intervalo de coleta e janela de retenção de histórico — reservado para a especificação `023`.
- Atribuição de CPU e memória do host por processos de cada instância e consumo agregado efetivo das instâncias — reservado para a especificação `024`.
- Instalação de agentes de monitoramento dentro das máquinas virtuais.
- Prometheus, OpenTelemetry Collector, Grafana, bancos de dados de séries temporais, persistência de métricas entre reinicializações ou exportação para plataformas externas.
- Alertas e notificações baseados em thresholds, recomendações automatizadas de dimensionamento ou autoscaling.
- Monitoramento remoto ou distribuído, monitoramento individual de containers, processos internos do guest ou aplicações.
- Monitoramento de GPUs, temperatura ou sensores físicos de hardware.
- Monitoramento detalhado de discos adicionais ou de interfaces de rede individuais.
- Gerenciamento de processos do host ou acesso não justificado a APIs internas sem contrato público do Lima.

## Assumptions

- O Lima **2.0.0** ou mais recente (validado até **2.3.0**) está instalado e acessível para recursos dependentes de instâncias; métricas do host operam independentemente de haver instâncias ligadas.
- A plataforma inicial validada é **Linux AMD64** com QEMU; a arquitetura preserva compatibilidade para **macOS** e **Windows** (Princípio VII), onde métricas de host não implementadas ainda degradam graciosamente para `Not available`.
- Convidados suportados para métricas internas são sistemas operacionais **Linux**; convidados Windows e FreeBSD são reconhecidos e tratados com mensagem clara de indisponibilidade das métricas do guest.
- O intervalo de coleta nesta primeira entrega é fixo em **5 segundos**; a configurabilidade de intervalo e janela de retenção será introduzida junto com o histórico na especificação `023`.
- A contagem de recursos do host na visão consolidada considera apenas instâncias no estado `Running` para os totais de vCPUs e memória configuradas em uso potencial; instâncias desligadas entram apenas na contagem de instâncias.
- Os cartões superiores de recursos alocados (`001`) e a aba `Overview` (`019`) permanecem inalterados; quando o monitoramento está disponível, a distinção entre valores configurados (*allocated*) e valores efetivamente utilizados (*in use*) permanece explícita em toda a interface.
- A documentação do produto (`README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/022-resource-monitoring.md`) será atualizada junto com a implementação.
