# Feature Specification: Instance Console

**Feature Branch**: `008-instance-console`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: Acesso ao console serial da VM em janela separada (terminal externo), equivalente ao Shell, para manter acesso em caso de problemas de conectividade de rede ou SSH.

## Clarifications

### Session 2026-11-30

- Q: O console usa `--video` ou o socket serial `serial.sock`? → A: Usa o console serial
  (`serial.sock`) em terminal externo, equivalente ao **Shell**, para conectar a quente sem
  reiniciar a VM e manter acesso quando rede ou SSH falharem.
- Q: Conector embutido em Go ou dependência do `socat` no host? → A: Conector embutido no próprio
  binário `lima-desktop` (sem exigir `socat` instalado), mantendo o comando `socat` documentado
  pelo Lima disponível para copiar em **CLI**.
- Q: Incluir visualizador de `serial.log` com a VM desligada? → A: Não; foco apenas no console
  serial interativo nesta especificação.

## Background

A funcionalidade [007-instance-shell](../007-instance-shell/spec.md) abre `limactl shell` em um
terminal externo usando SSH. Quando a rede da VM, o daemon SSH ou o boot falham, o `shell` deixa
de conectar. O Lima não possui um subcomando `limactl console`, mas no driver QEMU expõe o socket
serial `serial.sock` no diretório da instância, documentado oficialmente em *Internals*, que
permite acessar o console da VM fora da rede e sem reiniciar a máquina.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Open Serial Console of a QEMU Instance (Priority: P1)

O usuário seleciona uma instância QEMU em execução (ou ainda iniciando, quando o console serial
já estiver disponível) e abre o console serial em um terminal externo, para diagnosticar ou
administrar a VM mesmo sem rede ou SSH.

**Why this priority**: É o objetivo central da funcionalidade — garantir acesso de emergência
independente de rede/SSH, no mesmo padrão de janela externa do **Shell**.

**Independent Test**: Selecionar uma VM QEMU de teste em execução, acionar **Console**, pressionar
Enter para ver o prompt serial da VM, desconectar com `Ctrl+]` e confirmar que a VM continua em
execução.

**Acceptance Scenarios**:

1. **Given** uma instância QEMU `Running` (ou com operação `Start` em andamento) cujo socket
   serial existe, ambiente pronto e nome válido, **When** o usuário aciona **Console**, **Then**
   abre um terminal externo conectado ao console serial da instância, informando a tecla para
   desconectar (`Ctrl+]`).
2. **Given** um console serial aberto, **When** o usuário pressiona `Ctrl+]` ou fecha a janela do
   terminal, **Then** encerra apenas a conexão do console; a VM continua em execução.
3. **Given** um console serial aberto, **When** o usuário fecha o Lima Desktop, **Then** o console
   continua utilizável no terminal externo.

---

### User Story 2 - Understand Availability and Use CLI Fallback (Priority: P2)

O usuário entende por que o console serial não está disponível para determinada instância e tem o
comando equivalente pronto para copiar em **CLI** quando aplicável.

**Why this priority**: O console serial depende do driver QEMU e do socket criado durante a
execução; explicar claramente os limites evita confusão e mantém autonomia via CLI.

**Independent Test**: Selecionar uma VM desligada (e uma com driver diferente de QEMU em testes),
conferir o motivo em **Instance information** e verificar o comando equivalente no diálogo **CLI**.

**Acceptance Scenarios**:

1. **Given** uma instância desligada, com driver diferente de QEMU, sem `serial.sock` disponível
   ou com operação incompatível em andamento, **When** o usuário a seleciona, **Then** **Console**
   fica desabilitado e **Instance information** explica o motivo.
2. **Given** uma instância elegível, **When** o aplicativo não consegue abrir um terminal externo,
   **Then** a falha aparece na **Activity** com orientação para copiar o comando em **CLI**.
3. **Given** uma instância QEMU com nome válido, **When** o usuário abre **CLI**, **Then** vê o
   comando equivalente documentado pelo Lima (`socat`) pronto para copiar, sem disparar conexão.

---

### Edge Cases

- **Mudança de estado antes de abrir**: se a instância parar ou o `serial.sock` deixar de existir
  entre a seleção e o clique em **Console**, a aplicação revalida antes de abrir o terminal e
  descarta a operação na **Activity** com o motivo.
- **VM em transição (`Start`, `Restart` ou `Stop` em andamento)**: durante boot, reinício ou
  desligamento (por exemplo, para ver o que trava o boot ou o shutdown), o **Console** fica
  disponível assim que/enquanto o `serial.sock` existir (diferente do **Shell**, que exige
  `Running` e nenhuma operação ativa). Operações como `Delete` e `Edit` continuam bloqueando o
  **Console**.
- **Conexão única do QEMU**: o socket serial do QEMU aceita apenas um cliente por vez; se o
  socket estiver ocupado ou a VM desligar durante o uso, o terminal mostra o motivo, restaura o
  estado do TTY e encerra sem travar o Lima Desktop.
- **Segurança do caminho do socket**: o caminho do socket MUST estar dentro do diretório da
  instância informado pelo Lima e ser um socket Unix válido, sem seguir symlinks para fora.
- **Login por senha no convidado**: por padrão o Lima desabilita senha de login (usa chave SSH);
  o console mostra a saída do boot e o prompt `login:`, exigindo senha previamente configurada na
  VM ou modo de recuperação para autenticar.
- **Redação e privacidade**: a entrada e a saída do console serial MUST NOT ser registradas em
  logs do aplicativo; caminhos pessoais em mensagens de erro MUST ser redigidos.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST oferecer a ação **Console** na barra inferior do quadro de
  detalhes (abaixo de **Directory**) junto a **Shell** e **CLI**, com largura igual e rótulos
  visíveis, enquanto a barra superior de ações usa somente ícones com **Edit** entre
  **Protect/Unprotect** e **Delete**, cabendo nas duas dimensões de janela (800 × 600 e
  1024 × 768).
- **FR-002**: **Console** MUST ficar disponível somente quando o ambiente estiver pronto, o nome
  da instância for válido, a versão do Lima for compatível, o driver for `qemu`, não houver
  operação ativa incompatível (permitindo `Start`, `Restart` ou `Stop` em andamento), o estado for
  `Running` (ou `Start`/`Restart`/`Stop` em andamento) e o socket `serial.sock` existir no
  diretório da instância; caso contrário, o motivo MUST aparecer em **Instance information**.
- **FR-003**: Antes de abrir o terminal externo, a aplicação MUST revalidar a instância em uma
  nova listagem do Lima e confirmar a validade e presença do `serial.sock` no diretório da
  instância.
- **FR-004**: Ao acionar **Console**, a aplicação MUST abrir um terminal externo conectado ao
  `serial.sock` da instância em modo interativo (sem exigir `socat` instalado no host),
  informando a tecla para desconectar (`Ctrl+]`) e restaurando o terminal ao sair.
- **FR-005**: Abrir, desconectar ou fechar o console MUST NOT iniciar, reiniciar ou desligar a
  VM. Fechar o Lima Desktop MUST NOT encerrar o console aberto no terminal externo.
- **FR-006**: A **Activity** MUST acompanhar apenas a solicitação de abertura do console
  (registrando lançamento local, descarte ou falha), sem aguardar o encerramento da sessão e sem
  apresentar o lançamento como confirmação de login na VM.
- **FR-007**: Em caso de falha ao abrir o terminal externo, a **Activity** MUST informar o motivo
  e orientar a copiar o comando em **CLI**.
- **FR-008**: O diálogo **CLI commands for \<name\>** MUST incluir o comando equivalente do
  console serial (`socat`) para instâncias QEMU com diretório e nome válidos, pronto para copiar
  sem executá-lo.
- **FR-009**: A execução MUST usar argumentos separados sem shell do host, validar o socket
  dentro do diretório da instância sem seguir symlinks para fora e MUST NOT registrar entrada ou
  saída da sessão em logs.

### Key Entities *(include if feature involves data)*

- **Console Request**: identifica a instância alvo e o diretório verificado onde reside
  `serial.sock`.
- **Operation**: o pedido de abertura do console é registrado na **Activity** com a ação
  `Console`, encerrando assim que o lançador do terminal é iniciado (ou falhar/for descartado).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Com Lima 2.0.0 e 2.3.0 em uma VM QEMU de teste, o console serial recebe saída real
  da VM, aceita entrada interativa, desconecta com `Ctrl+]` restaurando o terminal e mantém a VM
  em execução.
- **SC-002**: Em 100% dos casos com VM desligada, driver não QEMU, socket ausente/inseguro ou
  estado alterado antes da abertura, nenhum terminal é aberto e o motivo é explicado.
- **SC-003**: Fechar o Lima Desktop mantém a sessão do console serial funcional no terminal
  externo até o usuário desconectar ou fechar o terminal.
- **SC-004**: Nas duas dimensões de janela suportadas (800 × 600 e 1024 × 768), **Console** fica
  visível e acessível sem sobreposição, e 100% dos testes das funcionalidades anteriores continuam
  aprovados.

## Assumptions

- O uso de `serial.sock` (arquivo interno documentado em *Lima Internals*) será justificado
  explicitamente em `research.md` e `plan.md` conforme o Princípio IV da constituição, pois o
  Lima não possui comando `limactl console`.
- A primeira entrega foca no console serial interativo (`serial.sock`) em Linux AMD64 com QEMU;
  visualização de `serial.log` com a VM desligada e suporte a outros hosts/drivers ficam fora
  desta especificação.
- O conector serial roda embutido no próprio binário `lima-desktop` (sem exigir `socat` no host
  e sem novas dependências externas fora do `go.mod` atual), mantendo `socat` apenas como comando
  equivalente copiável em **CLI**.
