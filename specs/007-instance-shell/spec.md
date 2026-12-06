# Feature Specification: Instance Shell

**Feature Branch**: `007-instance-shell`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: Próximo comando básico do Lima Desktop: abrir uma sessão interativa com `limactl shell`.

## Clarifications

- A primeira versão usa um terminal externo. O responsável aprovou **Shell** ao lado de **Edit**
  e **CLI**, com abertura direta em outra janela.

## User Scenarios & Testing

### User Story 1 - Open an Instance Shell (Priority: P1)

O usuário seleciona uma instância em execução e abre uma sessão interativa no sistema convidado,
sem precisar digitar o nome da instância ou montar um comando.

**Why this priority**: Dá acesso direto ao convidado pelo fluxo normal de gerenciamento.

**Independent Test**: Selecionar uma VM de teste em execução, acionar **Shell**, executar
`uname -s`, pressionar `Ctrl+C` durante um comando e sair com `exit`.

**Acceptance Scenarios**:

1. **Given** uma instância `Running`, sem operação em andamento e com o ambiente pronto,
   **When** o usuário aciona **Shell**, **Then** abre uma sessão interativa da instância
   selecionada em um terminal externo.
2. **Given** uma sessão aberta, **When** o usuário sai com `exit` ou fecha o terminal,
   **Then** encerra apenas a sessão; a VM continua em execução.
3. **Given** uma sessão aberta, **When** o usuário fecha o Lima Desktop, **Then** a sessão
   continua utilizável no terminal.

### User Story 2 - Understand Why a Shell Is Unavailable (Priority: P2)

O usuário consegue distinguir quando precisa iniciar a VM, aguardar outra operação ou abrir
o comando por conta própria.

**Why this priority**: Evita iniciar VMs por engano e mantém um caminho para usar a CLI.

**Independent Test**: Selecionar uma VM desligada, verificar o motivo em **Instance information**,
iniciá-la por **Start** e conferir o comando em **CLI**.

**Acceptance Scenarios**:

1. **Given** uma VM desligada ou ocupada, **When** o usuário a seleciona, **Then** **Shell** fica
   indisponível e **Instance information** explica o motivo.
2. **Given** uma VM elegível, **When** o aplicativo não consegue abrir um terminal,
   **Then** a falha aparece na **Activity**, com orientação para copiar o comando em **CLI**.
3. **Given** uma instância com nome válido, **When** o usuário abre **CLI**, **Then** pode copiar
   o comando equivalente sem disparar uma sessão.

### Edge Cases

- Se a instância parar depois da seleção, o aplicativo verifica o estado antes de abrir o terminal.
  Se parar depois da verificação, a conexão pode falhar, mas nenhuma tentativa inicia a VM.
- Se o terminal abrir e a conexão ao convidado falhar, o terminal apresenta o erro do Lima.
- Mais de uma sessão pode ser aberta deliberadamente. Uma sessão aberta não bloqueia as ações de
  ciclo de vida; se a VM parar, a conexão pode cair.

## Requirements

### Functional Requirements

- **FR-001**: A aplicação MUST oferecer a ação **Shell** para a instância selecionada.
- **FR-002**: A ação MUST exigir ambiente pronto, nome válido, versão compatível, estado `Running`
  e nenhuma operação ativa na instância. A disponibilidade MUST ser verificada novamente antes de
  abrir o terminal. **Instance information** MUST explicar bloqueios ligados à instância.
- **FR-003**: A ação MUST abrir `limactl shell` para a instância selecionada em um terminal
  externo, com entrada interativa, suporte a interrupção e saída da sessão.
- **FR-004**: Abrir ou fechar uma sessão MUST NOT iniciar, reiniciar ou desligar a VM. Fechar o
  Lima Desktop MUST NOT encerrar a sessão.
- **FR-005**: A aplicação MUST oferecer o comando equivalente em **CLI**, sem executá-lo quando
  o usuário apenas o copia.
- **FR-006**: Se não puder abrir o terminal, a aplicação MUST informar o motivo na **Activity**,
  indicando o caminho pelo botão **CLI**. A abertura do terminal MUST NOT ser apresentada como
  confirmação de uma conexão ao convidado.
- **FR-007**: A aplicação MUST NOT encaminhar o ambiente do host ao convidado por opção do
  comando, aceitar comandos arbitrários pela interface ou registrar a entrada e saída da sessão.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Com Lima 2.0.0 e 2.3.0, uma sessão aberta em uma VM de teste permite executar um
  comando, interromper outro com `Ctrl+C` e sair com `exit`.
- **SC-002**: Em todos os testes com VM desligada, operação ativa ou estado alterado antes da
  abertura, nenhuma sessão ou inicialização é disparada pela aplicação.
- **SC-003**: Nas duas dimensões de janela suportadas, o usuário consegue localizar **Shell** e
  recuperar o comando em **CLI** sem digitar o nome da instância.

## Assumptions

- Usar um terminal externo para esta entrega, com Linux AMD64 como
  plataforma de referência; a integração com terminais em outros hosts fica para validação própria.
- **Shell** acessa uma VM em execução. O acesso ao console da VM segue na spec 008.
- Terminal embutido, execução em lote e seleção de usuário, diretório ou interpretador ficam
  fora desta proposta.
