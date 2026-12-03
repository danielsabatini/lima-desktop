# Feature Specification: Forwarded Ports

**Feature Branch**: `025-forwarded-ports`

**Created**: 2026-12-03

**Status**: Approved (2026-12-03)

**Input**: Exibir na aba **Network** do painel de detalhes as portas encaminhadas pelo Lima de cada
instância em execução (com protocolo, porta do convidado, endereço no computador e eventuais falhas),
a partir dos eventos `portForward` já emitidos por `limactl watch --json --history` (Lima 2.1.0 ou
posterior), mantendo a aplicação somente de leitura para encaminhamento de portas.

## Clarifications

### Session 2026-12-03

- Q: Onde as portas encaminhadas devem aparecer e qual o escopo desta entrega? → A: Somente exibição
  na aba **Network** do painel de detalhes da instância, acompanhando os eventos `portForward` do
  `limactl watch --json --history` que a aplicação já executa desde o Lima 2.1.0. Editar regras de
  `portForwards` no YAML e gerenciar `limactl tunnel` ficam fora desta especificação.
- Q: Qual numeração usar? → A: `025-forwarded-ports` (as numerações `022`, `023` e `024` estão
  reservadas pelo responsável).

## Background

Quando um serviço escuta dentro de uma máquina virtual do Lima (por exemplo, um servidor HTTP na
porta `8080`), o `hostagent` detecta a porta automaticamente e encaminha-a para `127.0.0.1:8080` no
computador, sem exigir configuração manual. Na validação da
[018-network-management](../018-network-management/validation.md), o responsável subiu um servidor
HTTP na `lab-1` e observou que a aba **Network** não informava quais portas estavam expostas no
computador nem em qual endereço (`127.0.0.1` vs `0.0.0.0`).

Verificações diretas no código-fonte do Lima **2.1.0**, **2.2.0** e **2.3.0** e na saída real de
`limactl watch --json --history` nas instâncias `lab-0` (Alpine), `lab-1` (Debian) e `lab-2` (Fedora)
mostraram os comportamentos que esta especificação trata:

- a partir do **Lima 2.1.0**, `limactl watch --json --history` emite o objeto `status.portForward`
  com os campos `type` (`forwarding`, `stopping`, `failed`, `not-forwarding`), `protocol` (`tcp`,
  `udp` ou `unix`), `guestAddr`, `hostAddr` e `error`;
- no **Lima 2.0.0**, `limactl watch` não existe (conforme [005](../005-long-operations/spec.md));
- eventos `not-forwarding` listam portas ignoradas pelas regras do Lima (como `:22`, DNS local `:53`
  e DHCP `:68`/`:546`) e não representam portas expostas nem falhas;
- o `hostagent` guarda o último `portForward` no estado em memória e pode reemitir o mesmo objeto
  quando outro campo muda (por exemplo, `requirementProgress` durante o boot);
- serviços que escutam simultaneamente em IPv4 e IPv6 (`0.0.0.0:5353` e `[::]:5353`) geram dois
  eventos `forwarding` distintos apontando para o mesmo `hostAddr` (`127.0.0.1:5353`);
- os campos `guestAddr`, `hostAddr` e `error` podem conter dados influenciados pelo convidado ou
  caminhos do sistema de arquivos (no caso de sockets Unix), exigindo sanitização e redação antes de
  chegar à interface.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See Forwarded Ports of a Running Instance (Priority: P1)

O usuário seleciona uma instância em execução, abre a aba **Network** e vê imediatamente quais portas
da VM estão encaminhadas para o computador, com protocolo, porta do convidado e endereço no host, sem
precisar consultar o terminal.

**Why this priority**: É o objetivo principal da funcionalidade: tornar visíveis os serviços expostos
pelo Lima no computador.

**Independent Test**: Subir um servidor HTTP na porta `8080` dentro de uma instância em execução,
selecioná-la no Lima Desktop, abrir a aba **Network** e confirmar que `tcp 8080 → 127.0.0.1:8080`
aparece automaticamente; encerrar o servidor e confirmar que a linha desaparece sem reiniciar a
aplicação.

**Acceptance Scenarios**:

1. **Given** Lima **2.1.0** ou posterior e uma instância `Running` com um serviço encaminhado (ex.:
   TCP `8080` em `127.0.0.1:8080`), **When** o usuário abre a aba **Network**, **Then** vê a seção
   **Forwarded ports** listando `tcp 8080 → 127.0.0.1:8080` (selecionável para cópia) e uma nota
   curta indicando que endereços `127.0.0.1` só são alcançáveis a partir deste computador.
2. **Given** a aba **Network** aberta em uma instância `Running`, **When** um serviço inicia ou para
   dentro do convidado, **Then** a lista de **Forwarded ports** atualiza automaticamente ao receber o
   evento `forwarding` ou `stopping`, sem precisar clicar em **Refresh**.
3. **Given** uma instância `Running` com duas origens encaminhadas para o mesmo endereço no host
   (por exemplo, `0.0.0.0:5353` e `[::]:5353` → `127.0.0.1:5353`), **When** o usuário consulta
   **Forwarded ports**, **Then** vê uma única linha `udp 5353 → 127.0.0.1:5353`, e a linha só some
   quando ambas as origens pararem (`stopping`).
4. **Given** uma instância `Running` sem nenhuma porta encaminhada (apenas portas ignoradas como
   `not-forwarding`), **When** o usuário abre a aba **Network**, **Then** **Forwarded ports** mostra
   `None`.
5. **Given** uma instância `Stopped` (ou em qualquer estado diferente de `Running`), **When** o usuário
   abre a aba **Network**, **Then** **Forwarded ports** mostra `Not running`.

---

### User Story 2 - See Forwarding Failures and LAN Exposure Warnings (Priority: P2)

Quando o Lima não consegue encaminhar uma porta (por exemplo, porta ocupada no computador) ou quando
uma regra configurada expõe uma porta para além de `localhost` (`0.0.0.0` ou `[::]`), o usuário vê o
aviso claramente na interface.

**Why this priority**: Ajuda a diagnosticar por que um serviço não responde no host e alerta sobre
exposição de rede no computador (segurança).

**Independent Test**: Simular um evento `portForward` com `type: "failed"` e um com `hostAddr:
"0.0.0.0:8080"`; confirmar que a falha aparece em **Forwarded ports** com o motivo sanitizado e que
uma porta exposta fora de loopback gera aviso em **Instance information**.

**Acceptance Scenarios**:

1. **Given** um evento `portForward` com `type: "failed"`, **When** o usuário consulta **Forwarded
   ports** da instância `Running`, **Then** a porta aparece sinalizada com `(failed: <motivo>)`
   (sanitizado e com caminhos pessoais redigidos); se um evento `forwarding` ou `stopping` posterior
   chegar para a mesma porta, a falha é substituída ou removida.
2. **Given** uma porta encaminhada com endereço no host fora de loopback (ex.: `0.0.0.0:8080` ou
   `[::]:8080`), **When** o usuário seleciona a instância, **Then** **Instance information** avisa
   que há portas encaminhadas acessíveis por outros computadores da rede local.

---

### User Story 3 - Clear Fallback on Lima 2.0.0 (Priority: P2)

Em ambientes com Lima **2.0.0** (anterior à introdução do `limactl watch`), o usuário entende por que
as portas não aparecem, sem confundi-las com "nenhuma porta encaminhada".

**Why this priority**: Preserva a distinção entre ausente e desconhecido/indisponível exigida pela
constituição (Princípio V).

**Independent Test**: Abrir a janela com ambiente Lima `v2.0.0`, selecionar uma instância `Running`,
abrir a aba **Network** e confirmar que **Forwarded ports** exibe `Shown from Lima 2.1.0`.

**Acceptance Scenarios**:

1. **Given** Lima anterior à **2.1.0** (ou versão desconhecida), **When** o usuário seleciona
   qualquer instância e abre a aba **Network**, **Then** **Forwarded ports** exibe `Shown from Lima
   2.1.0` (nunca `None`).

---

### Edge Cases

- **Evento `portForward` repetido pelo `hostagent`**: quando o mesmo `forwarding` chega novamente em
  outro evento de status (ex.: junto de `requirementProgress`), a lista permanece idempotente e sem
  duplicatas.
- **Eventos `portForward` durante o boot**: portas que abrem antes de `running: true` (como `5353`)
  são preservadas e aparecem assim que a instância fica `Running`.
- **Desligamento ou reinício da instância**: ao receber `exiting: true` ou observar a instância fora
  do estado `Running` na listagem, as portas daquela instância são descartadas; no próximo início, os
  novos eventos reconstroem o estado sem resquícios da sessão anterior.
- **Reconexão do `limactl watch` ou redescoberta do ambiente**: ao reiniciar o `watch` (ex.: após
  renomear/clonar uma instância ou mudar de ambiente), o estado das portas é limpo antes de ler o
  novo `--history`, evitando entradas obsoletas.
- **Dados maliciosos ou inválidos vindos do convidado**: eventos com protocolo desconhecido (fora de
  `tcp`, `udp`, `unix`), endereço vazio, escapes ANSI, caracteres de controle ou textos muito longos
  são descartados ou sanitizados antes de sair de `internal/lima`.
- **Sockets Unix encaminhados**: caminhos no host ou convidado que contenham a pasta pessoal são
  redigidos com `~` via `lima.Redactor` (ex.: `unix /run/docker.sock → ~/.lima/default/sock/docker.sock`).
- **Muitas portas encaminhadas**: a rolagem permanece interna à aba **Network**; a altura do quadro de
  abas não muda, e os botões **Shell**, **Console**, **Display** e **CLI** continuam visíveis em
  **800 × 600** e **1024 × 768**, nos temas claro e escuro.
- **Atualização ao vivo sem roubar foco nem apagar seleção**: quando um evento `portForward` atualiza
  a aba **Network** de uma instância que não é a selecionada, nada muda na tela; quando é a
  selecionada e o texto não mudou, `setText` mantém a seleção do usuário.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `internal/lima` MUST estender a decodificação de `limactl watch --json --history` para
  ler o campo `event.status.portForward` (`type`, `protocol`, `guestAddr`, `hostAddr`, `error`),
  aceitando somente tipos conhecidos (`forwarding`, `stopping`, `failed`, `not-forwarding`) e
  protocolos conhecidos (`tcp`, `udp`, `unix`). Campos de texto vindos do evento MUST ser sanitizados
  (sem caracteres de controle ou sequências ANSI, com limite de tamanho) e caminhos pessoais MUST ser
  redigidos com `lima.Redactor`.
- **FR-002**: A aplicação MUST NOT iniciar um segundo processo `limactl watch`, executar comandos
  adicionais no polling nem ler arquivos internos do Lima (`ha.stdout.log`) para obter as portas
  encaminhadas; MUST reutilizar exclusivamente o fluxo de eventos do `limactl watch` já gerenciado
  pela janela.
- **FR-003**: `internal/inventory` MUST manter um rastreador concorrente seguro (por instância) das
  portas encaminhadas e das falhas de encaminhamento derivadas dos eventos `lima.Event`:
  - `forwarding` registra/atualiza a entrada de forma idempotente pela chave `(protocol, guestAddr)` e
    remove eventual falha anterior da mesma chave;
  - `failed` registra a falha para `(protocol, guestAddr)`;
  - `stopping` remove a entrada ativa ou a falha para `(protocol, guestAddr)`;
  - `not-forwarding` é ignorado (nunca exibido);
  - `exiting: true` ou `Reset()` limpa as portas da instância (ou de todas, no `Reset`);
  - ao listar para exibição, entradas ativas com o mesmo `(protocol, guestPort, hostAddr)` (ex.:
    `0.0.0.0:5353` e `[::]:5353` → `127.0.0.1:5353`) MUST ser consolidadas sem duplicatas e ordenadas
    de forma determinística (`tcp`, `udp`, `unix`, depois por porta numérica / endereço).
- **FR-004**: A aba **Network** do painel de detalhes MUST exibir os campos em sequência da esquerda
  para a direita em grade de 3 colunas sem pular células, incluindo **Forwarded ports**:
  - com Lima anterior à **2.1.0** (ou versão desconhecida): `Shown from Lima 2.1.0`;
  - com Lima **2.1.0+** e instância diferente de `Running`: `Not running`;
  - com Lima **2.1.0+** e instância `Running` sem portas nem falhas registradas: `None`;
  - com Lima **2.1.0+** e instância `Running` com portas/falhas: lista compacta selecionável separada
    por `, ` no formato `<hostPort>:<guestPort>(<protocol>)` para loopback (ex.:
    `8080:8080(tcp), 9000:9000(tcp), 5353:5353(udp)`), incluindo o IP do host quando fora de loopback
    (ex.: `0.0.0.0:8080:8080(tcp)`) e o motivo nas falhas (`80:80(tcp, failed: <motivo>)`), sem nota
    extra de loopback.
- **FR-005**: Quando uma instância `Running` possuir ao menos uma porta encaminhada cujo endereço no
  host esteja fora de loopback (ex.: `0.0.0.0` ou `[::]`), **Instance information** (`Good to know`)
  MUST exibir um aviso indicando quais portas estão acessíveis a partir de outros computadores da rede
  local.
- **FR-006**: Eventos `portForward` recebidos do `limactl watch` MUST atualizar a aba **Network** (e
  **Instance information**, quando aplicável) automaticamente na goroutine da interface (`fyne.Do`)
  para a instância selecionada, sem depender de clique do usuário nem do próximo ciclo do polling.
- **FR-007**: A aba **Network** com **Forwarded ports** MUST manter a altura fixa do quadro de abas
  (rolando internamente quando houver muitas portas) e caber em **800 × 600** e **1024 × 768**, nos
  temas claro e escuro, sem quebrar os testes de encaixe existentes.
- **FR-008**: A decodificação de `portForward` MUST possuir testes de contrato baseados em saídas
  reais anonimizadas do Lima **2.3.0** (incluindo eventos duplicados, IPv4+IPv6, `not-forwarding`,
  `stopping`, `failed` e tentativa de escape ANSI) e manter compatibilidade verificada com o Lima
  **2.0.0**.

### Key Entities *(include if feature involves data)*

- **PortForwardEvent** (`internal/lima`): evento `status.portForward` decodificado de `limactl watch
  --json`, contendo `Type` (`forwarding`, `stopping`, `failed`, `not-forwarding`), `Protocol` (`tcp`,
  `udp`, `unix`), `GuestAddr`, `HostAddr` e `Error` (sanitizados e redigidos).
- **ForwardedPort** (`internal/inventory`): porta ou socket encaminhado (ou com falha) consolidado
  para exibição em uma instância, contendo `Protocol`, `GuestPort` (ou caminho de socket), `HostAddr`,
  `Failed` e `Error`.
- **PortForwards** (`internal/inventory`): estado concorrente em memória por instância alimentado por
  `Apply(lima.Event)`, com `List(instance)` e `Reset()`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes unitários e de UI, iniciar (`forwarding`), encerrar (`stopping`) e
  falhar (`failed`) encaminhamentos refletem na aba **Network** sem duplicatas (inclusive para pares
  `0.0.0.0` + `[::]` e reemissões do `hostagent`), e `not-forwarding` nunca aparece.
- **SC-002**: Em 100% dos testes de segurança, protocolos desconhecidos são descartados, caracteres de
  controle/ANSI são removidos e caminhos pessoais em sockets ou mensagens de erro são redigidos como
  `~`.
- **SC-003**: Com Lima `2.0.0`, 100% das instâncias exibem `Shown from Lima 2.1.0` em **Forwarded
  ports** (nunca `None`).
- **SC-004**: A aba **Network** com 0, 1 ou 30 portas encaminhadas mantém a altura fixa do quadro e
  cabe em **800 × 600** e **1024 × 768** nos temas claro e escuro.
- **SC-005**: 100% dos quality gates (`make verify`) permanecem aprovados, com cobertura mínima de 80%
  no código novo.

## Assumptions

- Esta especificação é estritamente de exibição; criar, editar ou remover regras de `portForwards` no
  YAML da instância e gerenciar `limactl tunnel` ficam fora de escopo.
- Portas abertas e fechadas rapidamente pelo convidado (como consultas UDP efêmeras) aparecem e
  desaparecem seguindo exatamente o que o Lima reporta, sem filtragem heurística por porta.
- O título da aba **Network (N)** continua contando apenas as interfaces de rede da instância (conforme
  `018`), não a quantidade de portas encaminhadas.
- Os textos da interface continuam em inglês; a documentação e os artefatos do Spec Kit seguem o
  Princípio IX (títulos e identificadores em inglês, conteúdo em português do Brasil).
- A documentação do produto (`README.md`, `CHANGELOG.md`, `docs/architecture.md` e
  `docs/learning/025-forwarded-ports.md`) será atualizada junto com a implementação.
