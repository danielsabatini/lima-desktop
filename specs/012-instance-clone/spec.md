# Feature Specification: Instance Clone

**Feature Branch**: `012-instance-clone`

**Created**: 2026-12-01

**Status**: Approved (2026-12-01), incluindo a revisão **Reset guest identity**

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

### Session 2026-12-01 (Revision: Guest Identity)

- Q: A cópia pode nascer com identidade própria, evitando conflitos entre as instâncias? → A: Sim,
  como revisão desta spec, por uma caixa no diálogo **Clone instance**, desmarcada por padrão.
- Q: Redefinir também as chaves de host SSH, apagando o `ssh.known_hosts` que a cópia herda no Lima
  2.3.0, ou somente o `machine-id`? → A: Redefinição completa (opção A): `machine-id` e chaves de
  host SSH, removendo o `ssh.known_hosts` **somente da cópia**.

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

### User Story 4 - Give the Copy Its Own Identity (Priority: P2)

O usuário marca **Reset guest identity on first start** para que a cópia de um convidado Linux
receba um novo identificador de máquina e novas chaves de host SSH, sem se confundir com a origem em
redes, logs e inventários.

**Why this priority**: Evita conflitos entre a origem e a cópia, que de outro modo compartilham
identificador de máquina, chaves de host SSH e identificadores de rede derivados.

**Independent Test**: Clonar uma instância Linux de teste com a caixa marcada, iniciar a cópia duas
vezes e comparar com a origem o `machine-id` e as chaves de host: diferentes da origem e iguais
entre os dois inícios da cópia (no Lima 2.0.0 as chaves já mudam a cada início).

**Acceptance Scenarios**:

1. **Given** uma origem Linux, **When** o diálogo é aberto, **Then** a caixa **Reset guest identity
   on first start** aparece desmarcada, com a explicação do que é redefinido e do que continua
   copiado.
2. **Given** a caixa marcada, **When** a clonagem é confirmada e a cópia é iniciada, **Then** a cópia
   tem identificador de máquina e chaves de host próprios, o Lima a acessa normalmente e a origem não
   é alterada.
3. **Given** uma cópia já redefinida, **When** ela é reiniciada, **Then** a identidade não é
   redefinida outra vez.
4. **Given** uma cópia redefinida usada como origem de outra clonagem, **When** a nova cópia é
   iniciada, **Then** ela só é redefinida se a caixa foi marcada nessa nova clonagem, e uma única
   vez.
5. **Given** uma origem que não é Linux, **When** o diálogo é aberto, **Then** a caixa fica
   desabilitada com o motivo.
6. **Given** a caixa desmarcada, **When** a clonagem é confirmada, **Then** o comportamento é o de
   uma cópia fiel, como antes.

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
- **Redefinição incompleta**: se o Lima clonar a cópia mas a chave fixada herdada não puder ser
  removida, a operação termina como erro, com a causa redigida e a sugestão de excluir a cópia.
- **Aplicação fechada durante a cópia**: o `limactl` termina a cópia, mas a chave fixada herdada pode
  permanecer; o primeiro início falha com `host key mismatch`, e a mensagem do Lima orienta remover o
  arquivo.
- **Efeito no primeiro início**: a redefinição acontece quando a cópia é iniciada, por qualquer meio;
  a aplicação confirma a clonagem, não o resultado dentro do convidado. Identificadores derivados que
  o convidado lê muito cedo (como o DUID de DHCPv6 no Debian) podem mudar somente no segundo início.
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
  `<cópia>`), MUST NOT enviar `--start` nem flags de edição além da prevista em FR-014, e MUST ser acompanhada na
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

- **FR-013**: O diálogo MUST oferecer a caixa **Reset guest identity on first start**, desmarcada
  por padrão, habilitada somente para convidados Linux, com explicação de que identificador de
  máquina e chaves de host SSH são redefinidos e de que usuários, arquivos e credenciais continuam
  copiados.
- **FR-014**: Quando marcada, a clonagem MUST acrescentar à cópia, pelo próprio comando de clonagem
  do Lima, um script de boot que redefine o identificador de máquina e as chaves de host SSH antes de
  o convidado aceitar conexões, uma única vez por clonagem, inclusive em cópias de cópias.
- **FR-015**: Quando marcada, após a clonagem a aplicação MUST remover somente o arquivo da chave de
  host fixada (`ssh.known_hosts`) da cópia, se existir, e MUST NOT alterar nenhum arquivo da origem
  nem outro arquivo da cópia.
- **FR-016**: O comando equivalente MUST representar tudo o que a aplicação faz, inclusive a remoção
  do arquivo da chave fixada.
- **FR-017**: Nada MUST ser instalado no computador, e a aplicação MUST NOT executar comandos dentro
  do convidado para a redefinição.

### Key Entities *(include if feature involves data)*

- **Clone Request**: nome da origem, nome da cópia, a escolha de redefinir a identidade e a de
  iniciar a cópia depois.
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

- **SC-005**: Em 100% das clonagens com redefinição testadas em Debian, Alpine e Fedora no Lima
  **2.3.0** (e Debian no **2.0.0**), a cópia inicia, tem identificador de máquina e chaves de host
  diferentes dos da origem, e a origem permanece inalterada.

  > Nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md): o Alpine não tem
  > `machine-id`, e nele só as chaves de host foram comparadas; a cópia de cópia só foi validada no
  > Debian 13 (2.3.0). O critério permanece como registrado; o limite está em
  > [validation.md](validation.md), Success Criteria.

## Assumptions

- A clonagem é feita somente com a origem `Stopped`, como exige o Lima.
- A cópia herda os recursos e montagens da origem; alterá-los fica para o diálogo **Edit**.
- Sem a redefinição, identificadores internos do convidado são copiados como estão; o Lima gera
  nome de host e endereço de rede próprios para a cópia.
- A redefinição não equivale a um `sysprep` completo: certificados e credenciais de aplicações,
  histórico e dados continuam copiados.
- Convidados Windows e FreeBSD não têm redefinição nesta etapa.
- Opções avançadas de `limactl clone` (`--video`, `--network`, `--set`, `--vm-type`, `--rosetta`,
  `--block-device`, …) ficam fora desta especificação.
- Instâncias `vz` (macOS) não são validadas nesta etapa; o suporte validado continua sendo Linux
  AMD64 com QEMU.
