# Feature Specification: Instance Rename

**Feature Branch**: `011-instance-rename`

**Created**: 2026-12-01

**Status**: Approved (2026-12-01)

**Input**: Implementar a renomeação de instâncias desligadas usando `limactl rename OLDINST NEWINST`.

## Clarifications

### Session 2026-12-01

- Q: Onde fica o ponto de entrada para renomear? → A: Campo **Name** no topo do diálogo **Edit
  instance** (Opção A). Quando apenas recursos ou compartilhamento mudam, a aplicação executa
  `limactl edit`; quando o nome muda (sozinho ou junto com recursos/compartilhamento), executa
  `limactl rename` em um único comando.
- Q: E se a instância estiver protegida contra exclusão? → A: O campo **Name** fica desabilitado no
  diálogo **Edit instance** com explicação para usar **Unprotect** antes (evitando perda silenciosa
  da proteção pelo Lima), mantendo livre a edição de CPUs, memória, disco e compartilhamento.

## Background

A aplicação já permite criar, editar recursos/compartilhamento, iniciar, desligar, reiniciar,
proteger e excluir instâncias, mas renomear uma instância desligada ainda exige usar
`limactl rename` no terminal. Testes diretos no Lima **2.0.0** e **2.3.0** mostraram que
`limactl rename -- OLDINST NEWINST` aceita apenas instâncias desligadas, exige um nome novo e
diferente do atual, e **remove silenciosamente o estado `Protected`** quando executado em uma
instância protegida.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Rename a Stopped Instance (Priority: P1)

O usuário renomeia uma instância desligada pela interface gráfica sem perder suas configurações,
acompanhando o resultado na área **Activity** e mantendo a seleção na instância sob o novo nome.

**Why this priority**: É o objetivo principal do comando `limactl rename`.

**Independent Test**: Selecionar uma instância desligada de teste, renomeá-la para um novo nome
válido e confirmar na lista, nos detalhes e via `limactl list` que apenas o novo nome existe com
as mesmas configurações.

**Acceptance Scenarios**:

1. **Given** uma instância desligada, sem operação em andamento e elegível para renomeação,
   **When** o usuário abre o ponto de entrada de renomeação, **Then** vê o nome atual, um campo
   para digitar o novo nome (validado em tempo real), o comando equivalente `limactl rename`
   pronto para copiar e o botão de confirmação desabilitado enquanto o nome for inválido ou igual
   ao atual.
2. **Given** um novo nome válido e não utilizado, **When** o usuário confirma, **Then** a operação
   `Rename` aparece na **Activity** como em andamento e, após confirmação por uma nova listagem do
   Lima (o nome antigo sumiu e o novo apareceu), termina como `Renamed` e a janela seleciona
   automaticamente a instância com o novo nome.
3. **Given** o diálogo aberto, **When** o usuário cancela ou pressiona `Esc`, **Then** nada é
   alterado.

---

### User Story 2 - Prevent Unsafe or Conflicting Renames (Priority: P2)

O usuário recebe explicação clara quando uma instância não pode ser renomeada (ligada, protegida,
ocupada) ou quando o novo nome é inválido ou já está em uso.

**Why this priority**: Evita perda silenciosa de proteção contra exclusão, conflito de nomes e
execuções inválidas no Lima.

**Independent Test**: Tentar renomear uma VM ligada, uma VM protegida e digitar um nome já
existente ou inválido, confirmando que nada é executado e o motivo é explicado.

**Acceptance Scenarios**:

1. **Given** uma instância ligada ou com operação em andamento, **When** o usuário a seleciona,
   **Then** a renomeação fica indisponível e **Instance information** explica o motivo.
2. **Given** uma instância protegida contra exclusão, **When** o usuário a seleciona, **Then** a
   renomeação fica indisponível com o motivo em **Instance information** (pois `limactl rename`
   remove silenciosamente a proteção no Lima 2.0.0 e 2.3.0), exigindo **Unprotect** antes.
3. **Given** um nome inválido, igual ao atual ou já usado por outra instância (ou por uma operação
   em andamento), **When** o usuário o digita, **Then** o motivo aparece abaixo do campo e a
   confirmação fica desabilitada.

---

### Edge Cases

- **Mudança de estado antes de executar**: se a instância for iniciada, protegida, removida ou o
  novo nome passar a existir entre abrir o diálogo e confirmar, a aplicação revalida em uma nova
  listagem do Lima e descarta a operação na **Activity** com o motivo, sem rodar `limactl rename`.
- **Proteção contra exclusão no Lima**: comprovado no Lima 2.0.0 e 2.3.0 que `limactl rename`
  zera `protected` para `false`; bloquear renomeação enquanto `Protected == true` impede perda
  silenciosa de proteção.
- **Enter no campo do nome**: não confirma a renomeação acidentalmente (mesmo padrão de **Edit**
  e **Delete**); `Esc` cancela.
- **Preservação de configurações**: chamar `limactl rename -- <old> <new>` sem flags de edição
  preserva CPUs, memória, disco e montagens existentes.
- **Não iniciar automaticamente**: a aplicação MUST NOT enviar `--start` ao renomear.
- **Falha do `limactl rename`**: termina como erro na **Activity** com causa redigida, ação
  sugerida e acesso ao diagnóstico.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST oferecer o campo **Name** editável no topo do diálogo **Edit
  instance**, pré-preenchido com o nome atual da instância.
- **FR-002**: Alterar o nome MUST exigir ambiente pronto, nome atual válido, versão do Lima
  compatível, instância `Stopped`, nenhuma operação ativa na instância nem no nome de destino e
  instância não protegida. Quando a instância estiver protegida, o diálogo **Edit instance** MUST
  manter o campo **Name** desabilitado com explicação para usar **Unprotect** primeiro, permitindo
  continuar editando recursos e compartilhamento normalmente.
- **FR-003**: Quando o campo **Name** diferir do nome atual, o novo nome MUST satisfazer
  `lima.ValidateName` e MUST NOT coincidir com nenhuma instância existente nem com uma operação
  ativa para esse nome; caso contrário, o motivo MUST aparecer abaixo do campo e **Save** MUST
  ficar desabilitado.
- **FR-004**: O diálogo MUST mostrar em tempo real o comando equivalente (`limactl edit …` quando o
  nome não mudar, ou `limactl rename [<flags>…] <old> <new>` quando o nome mudar, sozinho ou
  combinado com alterações de recursos/compartilhamento), pronto para copiar, habilitando **Save**
  somente quando tudo for válido e houver ao menos uma alteração.
- **FR-005**: Antes de executar uma renomeação, a aplicação MUST revalidar em uma nova listagem do
  Lima que a instância de origem continua elegível e desprotegida, que eventuais alterações de
  disco/montagens continuam válidas e que o nome de destino não existe.
- **FR-006**: A execução com mudança de nome MUST usar argumentos separados sem shell
  (`rename`, flags alteradas se houver, `--`, `<old>`, `<new>`), sem `--start`, e MUST ser
  acompanhada na **Activity** como ação `Rename` (`Renaming…` / `Renamed`), confirmada por nova
  listagem mostrando ausência de `<old>` e presença de `<new>` com os valores editados esperados.
- **FR-007**: Após confirmação de sucesso de `Rename`, a janela MUST selecionar automaticamente a
  instância renomeada (`<new>`) se `<old>` estava selecionada, e limpar estado transitório
  associado ao nome antigo.
- **FR-008**: Comportamentos anteriores e redação de caminhos pessoais em comandos, diagnósticos
  e logs MUST ser preservados.

### Key Entities *(include if feature involves data)*

- **Edit Request (extended with `NewName`)**: identifica a instância alvo (`Name`), o novo nome
  opcional (`NewName`) e apenas os campos de recursos/compartilhamento alterados.
- **Operation**: ação `ActionRename` (`"Rename"`) quando `NewName != ""`, ou `ActionEdit` quando
  apenas recursos/compartilhamento mudam.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% das renomeações testadas no Lima **2.0.0** e **2.3.0**, `<old>` deixa de
  existir, `<new>` aparece na listagem com os mesmos recursos e montagens e é confirmado pelo
  rastreador.
- **SC-002**: Em 100% dos casos com VM ligada, protegida, nome inválido, igual ou duplicado, ou
  conflito surgido antes da execução, nenhum `limactl rename` é executado e o motivo é explicado.
- **SC-003**: O diálogo e controles cabem em **800 × 600** e **1024 × 768** nos temas claro e
  escuro, e 100% dos quality gates (`make verify`) continuam aprovados.

## Assumptions

- Renomear não altera recursos nem montagens (a menos que integrado ao diálogo **Edit**, se o
  responsável escolher a opção A na clarificação de FR-001).
- Opções avançadas de `limactl rename` (como `--video`, `--network`, `--set`, `--start`) ficam
  fora desta especificação.
