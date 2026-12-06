# Feature Specification: Instance Graphical Display

**Feature Branch**: `015-instance-display`

**Created**: 2026-12-01

**Status**: Approved (2026-12-01), validated

**Input**: Permitir usar a interface gráfica de uma instância pelo VNC do Lima, ligando a tela no
diálogo **Edit** e abrindo-a por um botão **Display**, como **Shell** e **Console**.

## Clarifications

### Session 2026-12-01

- Q: Qual forma de exibição usar? → A: VNC do Lima (`video.display: vnc`). A janela do QEMU nasce com
  a VM, não pode ser reaberta e fechá-la encerra a VM; o SPICE (`spice-app`) não é um valor
  documentado do Lima e abre o visualizador sozinho a cada início.
- Q: O botão pode ficar habilitado somente quando tudo o que é necessário estiver pronto? → A: Sim. O
  botão exige a instância ligada, o VNC configurado e ativo e o visualizador instalado; a falta do
  driver de vídeo no convidado gera um aviso, sem bloquear.

## Background

Testes de 2026-12-01 na instância `debian-13-gui` (Debian 13 com KDE Plasma, Lima 2.3.0) mostraram:

- o padrão do Lima é `video.display: none`: a VM roda sem nenhuma tela;
- com `video.display: vnc`, o Lima abre um servidor VNC somente em `127.0.0.1`, com senha nova a cada
  início, e grava `vncdisplay` e `vncpassword` no diretório da instância; ao parar, remove os dois;
- a imagem *cloud* do Debian usa um kernel sem driver de vídeo: o VNC mostra só o console de texto e
  o ambiente gráfico não aparece; com o kernel genérico, a tela de login e o Plasma funcionam;
- o `remote-viewer` conecta com a senha lida de um arquivo de conexão que ele apaga depois de ler, e
  fechá-lo não afeta a instância;
- a resolução começa em 1280 × 800 e pode ser trocada dentro do convidado (até 5120 × 2160), sendo
  guardada por usuário; o Lima não oferece forma de escolhê-la por fora.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Open the Graphical Display (Priority: P1)

O usuário liga a tela gráfica de uma instância desligada pelo diálogo **Edit**, inicia a instância e
abre a tela com o botão **Display**, sem digitar endereço nem senha.

**Why this priority**: É o objetivo da funcionalidade: usar o ambiente gráfico do convidado.

**Independent Test**: Numa instância de teste desligada, ligar a tela gráfica no **Edit**, iniciar,
clicar **Display** e ver a tela do convidado; fechar o visualizador e confirmar que a instância
continua ligada.

**Acceptance Scenarios**:

1. **Given** uma instância desligada sem tela gráfica, **When** o usuário marca **Graphical display
   (VNC)** no **Edit**, **Then** o comando equivalente mostra a alteração e, ao salvar, a operação é
   acompanhada na **Activity** e confirmada por nova listagem.
2. **Given** uma instância ligada com a tela gráfica ativa e o visualizador instalado, **When** o
   usuário clica **Display**, **Then** o visualizador abre a tela do convidado já autenticado, e a
   **Activity** informa que o visualizador foi aberto.
3. **Given** o visualizador aberto, **When** o usuário o fecha, **Then** a instância continua ligada
   e **Display** pode ser usado de novo.
4. **Given** uma instância com tela gráfica, **When** o usuário a desmarca no **Edit** com a instância
   desligada, **Then** a instância volta a não ter tela.

---

### User Story 2 - Know Why the Display Is Not Available (Priority: P2)

O usuário entende, pela área **Instance information**, por que **Display** está desabilitado e o que
fazer.

**Why this priority**: Evita tentativas sem efeito e explica passos que dependem de reiniciar ou de
instalar algo no computador.

**Independent Test**: Verificar o motivo exibido para cada condição: instância desligada, tela não
configurada, tela configurada mas ainda não ativa e visualizador ausente.

**Acceptance Scenarios**:

1. **Given** uma instância que não está ligada, **When** ela é selecionada, **Then** **Display** fica
   desabilitado com o motivo comum de estado.
2. **Given** uma instância ligada sem tela gráfica configurada, **When** ela é selecionada, **Then** o
   motivo orienta a ligar a tela no **Edit** com a instância desligada.
3. **Given** uma instância ligada cuja configuração tem VNC, mas que não o está oferecendo (por
   exemplo, configurada depois de iniciada), **When** ela é selecionada, **Then** o motivo orienta a
   reiniciar a instância.
4. **Given** um computador sem o visualizador, **When** uma instância com VNC ativo é selecionada,
   **Then** o motivo informa o que instalar.

---

### User Story 3 - Be Warned About Guests Without a Graphics Driver (Priority: P3)

O usuário é avisado quando o convidado ligado não tem driver de vídeo e, por isso, a tela mostrará só
texto.

**Why this priority**: É a causa mais provável de uma tela sem ambiente gráfico; o aviso economiza
diagnóstico, mas a tela ainda serve como console.

**Independent Test**: Selecionar uma instância Linux ligada com tela gráfica e kernel sem driver de
vídeo e ver o aviso; com o driver, o aviso não aparece.

**Acceptance Scenarios**:

1. **Given** uma instância Linux ligada com tela gráfica cujo convidado não tem dispositivo de vídeo,
   **When** ela é selecionada, **Then** **Instance information** avisa que a tela mostrará apenas
   texto e sugere um kernel com driver de vídeo, sem desabilitar **Display**.
2. **Given** a verificação do convidado indisponível, **When** a instância é selecionada, **Then**
   nenhum aviso é mostrado.

---

### Edge Cases

- **Outro valor de tela configurado fora da aplicação** (por exemplo, a janela dos modelos Windows):
  o **Edit** mostra a opção desmarcada com a explicação de que a instância usa outra forma de exibição
  e mantém o valor atual, a menos que o usuário escolha VNC; **Display** fica desabilitado com o
  motivo.
- **Senha**: nunca aparece na interface, no log, no comando equivalente nem na linha de comando do
  visualizador; o arquivo de conexão é privado e apagado pelo visualizador depois de lido.
- **Resolução**: escolhida dentro do convidado; **Instance information** informa isso quando a tela
  gráfica está ligada.
- **Visualizador que não inicia**: a **Activity** mostra o erro redigido.
- **Instância desligada durante a sessão**: o visualizador perde a conexão; a instância não é afetada
  pela aplicação.
- **Desempenho**: sem aceleração 3D, o convidado desenha a tela pela CPU; recursos maiores ajudam.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O diálogo **Edit** MUST oferecer a opção **Graphical display (VNC)**, marcada quando a
  instância usa VNC, e alterá-la MUST ser uma mudança do **Edit** como as demais (instância
  desligada, revalidação, confirmação por nova listagem e comando equivalente).
- **FR-002**: Marcar a opção MUST configurar a tela VNC do Lima; desmarcá-la MUST configurar a
  ausência de tela. Quando a instância usa outra forma de exibição, o valor atual MUST ser preservado
  enquanto a opção não for alterada.
- **FR-003**: A aplicação MUST oferecer o botão **Display** junto de **Shell** e **Console**,
  habilitado somente quando a instância está ligada, configurada com VNC, com a tela VNC ativa nesta
  execução e com o visualizador disponível no computador; caso contrário, **Instance information**
  MUST explicar o motivo e o que fazer.
- **FR-004**: **Display** MUST abrir o visualizador conectado à tela local da instância, autenticado
  sem que o usuário digite a senha, por um arquivo de conexão privado que o visualizador apaga ao ler.
- **FR-005**: A senha MUST NOT aparecer na interface, no log, nos comandos exibidos nem nos argumentos
  de processos.
- **FR-006**: Abrir e fechar o visualizador MUST NOT alterar o estado da instância; a **Activity** MUST
  registrar a abertura como faz com **Shell** e **Console**.
- **FR-007**: Quando a instância Linux ligada com tela gráfica não tem dispositivo de vídeo, **Instance
  information** MUST avisar, sem desabilitar **Display**.
- **FR-008**: Com a tela gráfica ligada, **Instance information** MUST informar que a resolução é
  escolhida nas configurações de tela do convidado.
- **FR-009**: O diálogo **CLI commands** MUST mostrar o comando para abrir a tela sem incluir a senha,
  indicando onde o Lima a guarda.
- **FR-010**: Comportamentos anteriores e a redação de caminhos pessoais MUST ser preservados.

### Key Entities *(include if feature involves data)*

- **Display Configuration**: forma de exibição da instância informada pelo Lima (nenhuma, VNC ou
  outra).
- **Display Session**: endereço local e senha que o Lima oferece enquanto a instância está ligada com
  VNC.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em 100% dos testes no Lima **2.0.0** e **2.3.0**, ligar e desligar a tela pelo **Edit**
  é confirmado pela listagem, e uma instância iniciada com VNC oferece endereço e senha.
- **SC-002**: O usuário abre a tela gráfica de uma instância preparada com 1 clique, sem digitar
  endereço nem senha.
- **SC-003**: Em 100% dos casos sem algum pré-requisito, **Display** fica desabilitado com o motivo
  correspondente, e nenhum processo é iniciado.
- **SC-004**: Em nenhum teste a senha aparece na interface, no log ou nos argumentos de processos.
- **SC-005**: Os controles cabem em **800 × 600** e **1024 × 768** nos temas claro e escuro, e 100% dos
  quality gates (`make verify`) continuam aprovados.

## Assumptions

- O visualizador é o `remote-viewer` (pacote `virt-viewer`), validado em Linux AMD64.
- A tela usa os padrões do Lima: somente `127.0.0.1`, senha gerada a cada início.
- A aplicação não instala nada no convidado nem no computador, e não troca o kernel do convidado.
- Escolher a resolução por fora, aceleração 3D, área de transferência compartilhada e áudio ficam
  fora desta especificação.
