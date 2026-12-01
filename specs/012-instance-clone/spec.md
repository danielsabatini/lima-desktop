# Feature Specification: Instance Clone

**Feature Branch**: `012-instance-clone`

**Created**: 2026-12-01

**Status**: Approved (2026-12-01)

**Input**: Implementar a clonagem de instâncias desligadas usando `limactl clone OLDINST NEWINST`.

## Clarifications

### Session 2026-12-01

- Q: Além do nome, o diálogo permite alterar CPUs, memória, disco e compartilhamento da cópia? → A:
  Não. O diálogo pede só o nome da cópia; os recursos são ajustados depois com **Edit**.
- Q: Oferecer iniciar a cópia logo após clonar? → A: Sim, pela caixa opcional **Start after
  cloning**, desmarcada por padrão, como **Start after creating** na criação. A aplicação executa um
  `Start` separado depois do `Clone` confirmado, sem `--start`.
- Q: Permitir clonar uma instância protegida contra exclusão? → A: Sim, com aviso de que a cópia
  nasce desprotegida; a origem não é alterada.

## Background

A aplicação já permite criar, editar, renomear, iniciar, desligar, reiniciar, proteger e excluir
instâncias, mas duplicar uma instância existente (por exemplo, para testar uma mudança sem arriscar
a original) ainda exige usar `limactl clone` no terminal. Testes diretos e a leitura do código do
Lima **2.0.0** e **2.3.0** mostraram que `limactl clone`:

- recusa uma origem `Running` (`cannot clone a running instance`) e um destino que já existe;
- copia todo o diretório da instância, inclusive o disco inteiro e os snapshots guardados nele; a
  cópia é instantânea apenas em sistemas de arquivos com copy-on-write, e completa nos demais
  (como ext4);
- **não** copia a proteção contra exclusão (a cópia nasce desprotegida) nem, no 2.3.0, o estado do
  TPM;
- aceita na mesma chamada as alterações de `limactl edit` (CPUs, memória, disco, montagens) e
  `--start`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Clone a Stopped Instance (Priority: P1)

O usuário duplica uma instância desligada pela interface gráfica, escolhendo o nome da cópia,
acompanha o resultado na área **Activity** e encontra a cópia selecionada na lista, com as mesmas
configurações da original, que permanece intacta.

**Why this priority**: É o objetivo principal do comando `limactl clone`.

**Independent Test**: Selecionar uma instância desligada de teste, cloná-la com um nome novo válido e
confirmar na lista, nos detalhes e via `limactl list` que a original continua igual e a cópia existe
com os mesmos recursos e montagens.

**Acceptance Scenarios**:

1. **Given** uma instância desligada, sem operação em andamento, **When** o usuário abre o ponto de
   entrada de clonagem, **Then** vê o nome da origem, um campo para o nome da cópia (pré-preenchido
   com uma sugestão livre, validado em tempo real), a caixa **Start after cloning** desmarcada, o
   comando equivalente `limactl clone` pronto para copiar e a confirmação desabilitada enquanto o
   nome for inválido.
2. **Given** um nome válido e não utilizado, **When** o usuário confirma, **Then** a operação
   `Clone` aparece na **Activity** como em andamento (`Cloning…`) e, após uma nova listagem do Lima
   mostrar a origem inalterada e a cópia presente com os valores esperados, termina como `Cloned` e
   a janela seleciona a cópia.
3. **Given** o diálogo aberto, **When** o usuário cancela ou pressiona `Esc`, **Then** nada é
   alterado.

---

### User Story 2 - Prevent Unsafe or Conflicting Clones (Priority: P2)

O usuário recebe uma explicação clara quando uma instância não pode ser clonada (ligada, ocupada) ou
quando o nome da cópia é inválido ou já está em uso, e é informado sobre o que a cópia herda ou não.

**Why this priority**: Evita execuções inválidas no Lima, conflito de nomes e surpresas sobre
proteção, snapshots e espaço em disco.

**Independent Test**: Tentar clonar uma VM ligada, digitar um nome já existente ou inválido e
confirmar que nada é executado e o motivo é explicado; clonar uma VM protegida e confirmar o aviso
de que a cópia nasce desprotegida.

**Acceptance Scenarios**:

1. **Given** uma instância que não está `Stopped` ou tem operação em andamento, **When** o usuário a
   seleciona, **Then** a clonagem fica indisponível e **Instance information** explica o motivo.
2. **Given** um nome inválido, igual ao da origem ou já usado por outra instância (ou por uma
   operação em andamento), **When** o usuário o digita, **Then** o motivo aparece abaixo do campo e
   a confirmação fica desabilitada.
3. **Given** uma origem protegida contra exclusão, **When** o usuário abre o diálogo, **Then** a
   clonagem continua disponível, a origem não é alterada e o diálogo destaca que a cópia nasce
   desprotegida.
4. **Given** qualquer origem, **When** o diálogo é aberto, **Then** ele informa que a cópia leva o
   disco inteiro, inclusive os snapshots, e que não herda a proteção contra exclusão.

---

### User Story 3 - Start the Copy After Cloning (Priority: P3)

O usuário marca **Start after cloning** para que a cópia seja iniciada assim que a clonagem for
confirmada, sem precisar selecioná-la e clicar **Start**.

**Why this priority**: Conveniência; o fluxo principal funciona sem ela.

**Independent Test**: Clonar uma instância de teste com a caixa marcada e confirmar na **Activity**
`Clone` → `Cloned` seguido de `Start` → `Started` para a cópia, com a origem ainda desligada.

**Acceptance Scenarios**:

1. **Given** a caixa **Start after cloning** marcada, **When** a clonagem é confirmada, **Then** a
   aplicação inicia uma operação `Start` separada para a cópia, acompanhada na **Activity**.
2. **Given** a clonagem falhou ou não foi confirmada, **When** a caixa estava marcada, **Then**
   nenhum `Start` é executado.
3. **Given** a caixa desmarcada, **When** a clonagem é confirmada, **Then** a cópia permanece
   desligada.

---

### Edge Cases

- **Mudança de estado antes de executar**: se a origem for iniciada, removida ou o nome da cópia
  passar a existir entre abrir o diálogo e confirmar, a aplicação revalida em uma nova listagem do
  Lima e descarta a operação na **Activity** com o motivo, sem rodar `limactl clone`.
- **Espaço em disco**: quando o espaço livre informado para o diretório de dados do Lima for menor
  que o espaço ocupado pelo disco da origem, o diálogo avisa (sem bloquear, como na criação), pois a
  cópia pode falhar no meio.
- **Duração**: copiar o disco inteiro pode levar de segundos a minutos; a **Activity** mostra a
  operação em andamento com o tempo decorrido e o aviso de demora usual das operações longas.
- **Falha no meio da cópia**: termina como erro na **Activity** com causa redigida, ação sugerida e
  acesso ao diagnóstico; se o Lima deixar uma cópia incompleta listada, ela aparece na lista para o
  usuário excluir.
- **Enter no campo do nome**: não confirma a clonagem acidentalmente (mesmo padrão de **Edit** e
  **Delete**); `Esc` cancela.
- **Origem intacta**: a aplicação MUST NOT enviar flags que alterem a origem; a confirmação verifica
  que a origem continua listada com os mesmos valores.
- **Nome longo demais para os sockets**: se o Lima recusar o nome por exceder o limite de caminho, o
  erro redigido do Lima aparece na **Activity**.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST oferecer uma ação **Clone** para a instância selecionada, disponível
  somente com ambiente pronto, nome da origem válido, instância `Stopped` e nenhuma operação ativa
  na origem; caso contrário, a ação fica desabilitada e **Instance information** explica o motivo.
- **FR-002**: O diálogo **Clone instance** MUST mostrar o nome da origem e um campo **Name** para a
  cópia, pré-preenchido com uma sugestão livre (`<origem>-copy`, `<origem>-copy-2`, …), cujo valor
  MUST satisfazer as mesmas regras de nome da criação e MUST NOT coincidir com nenhuma instância
  existente nem com uma operação ativa; caso contrário, o motivo MUST aparecer abaixo do campo e a
  confirmação MUST ficar desabilitada.
- **FR-003**: O diálogo MUST mostrar em tempo real o comando equivalente `limactl clone …` pronto
  para copiar, com caminhos pessoais redigidos.
- **FR-004**: O diálogo MUST informar que a cópia leva o disco inteiro, inclusive os snapshots, e
  nasce desprotegida, e MUST avisar quando o espaço livre for menor que o espaço ocupado pelo disco
  da origem.
- **FR-005**: Antes de executar, a aplicação MUST revalidar em uma nova listagem do Lima que a origem
  continua elegível e que o nome da cópia não existe.
- **FR-006**: A execução MUST usar argumentos separados sem shell (`clone`, `--`, `<origem>`,
  `<cópia>`), MUST NOT enviar `--start` nem flags de edição, e MUST ser acompanhada na
  **Activity** como ação `Clone` (`Cloning…` / `Cloned`), confirmada por nova listagem mostrando a origem e a cópia
  com os valores esperados.
- **FR-007**: Após a confirmação, a janela MUST selecionar a cópia quando a origem estava
  selecionada ou nada estava (se o usuário selecionou outra instância durante a cópia, a seleção é
  mantida); o histórico da origem permanece inalterado.
- **FR-012**: Quando `limactl clone` falhar e a nova listagem mostrar uma cópia incompleta, o
  resultado MUST sugerir excluí-la antes de tentar de novo.
- **FR-010**: O diálogo MUST oferecer a caixa **Start after cloning**, desmarcada por padrão. Quando
  marcada, a aplicação MUST iniciar uma operação `Start` separada para a cópia somente depois de o
  `Clone` ser confirmado com sucesso.
- **FR-011**: Origens protegidas contra exclusão MUST poder ser clonadas sem alteração da origem.
- **FR-008**: A clonagem MUST NOT gerar uma operação externa falsa para o nome da cópia (o
  acompanhamento de eventos do Lima deve continuar coerente depois da clonagem).
- **FR-009**: Comportamentos anteriores e a redação de caminhos pessoais em comandos, diagnósticos e
  logs MUST ser preservados, e o log MUST registrar o nome da origem e da cópia.

### Key Entities *(include if feature involves data)*

- **Clone Request**: nome da origem, nome da cópia e a escolha de iniciar a cópia depois.
- **Operation**: ação `Clone`, com `InstanceName` = origem e `TargetName` = cópia, reservando o nome
  da cópia enquanto estiver ativa.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% das clonagens testadas no Lima **2.0.0** e **2.3.0**, a origem continua
  listada com os mesmos valores e a cópia aparece com os valores esperados, confirmada pelo
  rastreador.
- **SC-002**: Em 100% dos casos com origem ligada ou ocupada, nome inválido, igual ou duplicado, ou
  conflito surgido antes da execução, nenhum `limactl clone` é executado e o motivo é explicado.
- **SC-003**: O usuário duplica uma instância desligada em até 3 interações (abrir, revisar o nome,
  confirmar).
- **SC-004**: O diálogo e os controles cabem em **800 × 600** e **1024 × 768** nos temas claro e
  escuro, e 100% dos quality gates (`make verify`) continuam aprovados.

## Assumptions

- A clonagem é feita somente com a origem `Stopped`, como exige o Lima.
- A cópia herda os recursos e montagens da origem; alterá-los fica para o diálogo **Edit**.
- Identificadores internos do convidado (por exemplo, `machine-id` do systemd) são copiados como
  estão; a aplicação não os altera, e o Lima gera nome de host e configuração de rede próprios para
  a cópia.
- Opções avançadas de `limactl clone` (`--video`, `--network`, `--set`, `--vm-type`, `--rosetta`,
  `--block-device`, …) ficam fora desta especificação.
- Instâncias `vz` (macOS) não são validadas nesta etapa; o suporte validado continua sendo Linux
  AMD64 com QEMU.
