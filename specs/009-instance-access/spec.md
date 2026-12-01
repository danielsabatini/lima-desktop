# Feature Specification: Instance Access Details

**Feature Branch**: `009-instance-access`

**Created**: 2026-11-30

**Status**: Approved (2026-11-30)

**Input**: Exibir nos detalhes da instância como acessá-la (usuário do convidado, método/endereço SSH gerenciado pelo Lima), comando SSH copiável em CLI e orientação factual sobre login por senha no console serial, seguindo o modelo nativo, mais simples e seguro do Lima.

## Clarifications

### Session 2026-11-30

- Q: O usuário deve escolher ou criar uma chave SSH ao criar a VM, ou seguir o gerenciamento nativo
  do Lima? → A: Seguir o modelo nativo, mais simples e seguro do Lima (chave gerenciada pelo
  próprio Lima e `ssh.config` por instância), sem pedir escolha de chave na criação e sem exibir
  caminhos de chave privada.
- Q: Exibir se o convidado possui senha definida? → A: Não, porque o Lima não observa senhas do
  sistema convidado; exibir apenas os fatos observados pelo Lima (usuário e acesso SSH) e explicar
  em **Instance information** que o Lima usa chave SSH por padrão e exige senha definida no
  convidado para logar pelo console serial.

## Background

Com as funcionalidades [007-instance-shell](../007-instance-shell/spec.md) e
[008-instance-console](../008-instance-console/spec.md), a aplicação já abre sessões de **Shell**
e **Console**. Porém, o usuário ainda não vê nos detalhes qual é o nome de usuário configurado no
convidado, qual é o endereço/porta SSH enquanto a VM está ligada nem como conectar usando um
cliente SSH externo (como `ssh`, `scp` ou editores), além de não encontrar explicação sobre por
que o console serial pede senha sem existir senha padrão.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Inspect Guest User and SSH Access Details (Priority: P1)

O usuário seleciona uma instância e vê no quadro de detalhes o usuário do convidado e o modo de
acesso SSH informado pelo Lima (incluindo endereço e porta quando a instância estiver em execução).

**Why this priority**: Responde diretamente "como acessar esta VM" usando apenas fatos observados
pelo Lima, sem precisar consultar a CLI.

**Independent Test**: Selecionar uma VM `Stopped` e uma `Running` e conferir os campos de acesso
nos detalhes em 800 × 600 e 1024 × 768.

**Acceptance Scenarios**:

1. **Given** uma instância selecionada cujo `limactl list --json` informa o usuário do convidado,
   **When** os detalhes são exibidos, **Then** o quadro mostra o usuário (`Guest user`) e o tipo
   de acesso (`SSH access`), indicando a origem da chave (`Lima key` ou `Lima + ~/.ssh keys`).
2. **Given** a instância em estado `Running` com endereço e porta SSH conhecidos, **When** os
   detalhes são exibidos, **Then** o campo `SSH access` mostra também o endereço local
   (`<sshAddress>:<sshLocalPort>`).
3. **Given** a instância em estado `Stopped` (ou sem porta SSH reportada), **When** os detalhes são
   exibidos, **Then** o campo `SSH access` mostra apenas o método de chave sem inventar porta.
4. **Given** uma instância cujos dados de acesso não foram informados pelo Lima, **When** os
   detalhes são exibidos, **Then** o campo ausente mostra `"Not available"`.

---

### User Story 2 - Copy External SSH Command from CLI Dialog (Priority: P2)

O usuário abre o diálogo **CLI** para copiar o comando `ssh -F` gerado pelo Lima e usar a VM em
clientes externos (`ssh`, `scp`, editores) sem precisar saber onde fica a chave privada do Lima.

**Why this priority**: Preserva a autonomia com a CLI e evita expor ou copiar caminhos de chaves
privadas.

**Independent Test**: Abrir **CLI** em uma instância com `ssh.config` e `hostname` válidos,
copiar o comando SSH e confirmar que nada é executado ao copiar.

**Acceptance Scenarios**:

1. **Given** uma instância com nome válido, caminho de `ssh.config` seguro e `hostname` válido,
   **When** o usuário abre **CLI**, **Then** vê a seção **SSH** com o comando
   `ssh -F <ssh.config> <hostname>` pronto para copiar.
2. **Given** o usuário aciona **Copy** no comando SSH, **Then** o comando vai para a área de
   transferência sem executar nenhum processo.

---

### User Story 3 - Explain Default Passwordless Login for Serial Console (Priority: P3)

O usuário entende em **Instance information** por que o console serial mostra `login:` sem senha
padrão e como habilitar login de emergência se desejar.

**Why this priority**: Evita confusão ao usar o **Console** (spec 008) sem violar segurança com
senhas padrão.

**Independent Test**: Selecionar uma instância QEMU e conferir a nota em **Instance information**.

**Acceptance Scenarios**:

1. **Given** uma instância QEMU selecionada, **When** o usuário lê **Instance information**
   (`Good to know`), **Then** vê a orientação curta de que o Lima usa chave SSH por padrão e que
   logar pelo console serial exige definir uma senha antes pelo **Shell**.

---

### Edge Cases

- **Segurança de dados (FR-037 da 001)**: a aplicação MUST NOT decodificar nem exibir `IdentityFile`
  (chave privada), scripts de provisionamento ou parâmetros extras de `limactl list --json`.
- **Caminho `ssh.config` com espaços ou caracteres especiais**: o comando exibido em **CLI** MUST
  aplicar `shellQuote` seguro no caminho de `ssh.config` e omitir a seção **SSH** se o caminho não
  for absoluto ou contiver caracteres de controle (`\r`, `\n`, `\x00`) ou se `hostname` não for
  seguro para shell.
- **Instância desligada vs ligada**: o arquivo `ssh.config` é exibido em **CLI** mesmo quando
  desligada (pois o usuário pode querer preparar sua configuração SSH); a porta só aparece nos
  detalhes quando o Lima informa `sshLocalPort > 0` em estado `Running`.
- **Espaço na janela mínima (800 × 600)**: a nova linha de detalhes MUST caber acima de
  **Instance information** sem exigir rolagem do cabeçalho/detalhes (preservando o teste
  `TestDetailsFitTheSmallestWindow`).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST decodificar de `limactl list --json` apenas os campos de acesso
  necessários: usuário do convidado (`config.user.name`), `config.ssh.loadDotSSHPubKeys`,
  `hostname`, `sshAddress`, `sshLocalPort` e `sshConfigFile`, mantendo excluídos `IdentityFile` e
  demais dados sensíveis.
- **FR-002**: O quadro de detalhes MUST exibir `Guest user` e `SSH` na grade de três colunas
  alinhada aos cartões de recursos e aos botões inferiores (com valores em 12 pt, 2 pt menores que
  o texto padrão), cabendo sem rolagem dos detalhes em 800 × 600 e 1024 × 768.
- **FR-003**: O campo `SSH` MUST indicar a origem da chave na legenda (`SSH (Lima key)` ou
  `SSH (Lima + ~/.ssh)`) e mostrar `<sshAddress>:<sshLocalPort>` somente quando a instância
  estiver `Running` com endereço e porta válidos (`> 0`), ou `Not running` quando desligada.
- **FR-004**: O diálogo **CLI commands for \<name\>** MUST incluir a seção **SSH** com o comando
  `ssh -F <sshConfigFile> <hostname>` (com quoting seguro) quando os valores forem válidos e
  seguros para shell, permitindo copiá-lo sem executá-lo.
- **FR-005**: A área **Instance information** (`Good to know`) MUST informar, para instâncias
  QEMU, que o Lima usa chave SSH por padrão e que logar pelo console serial exige definir uma
  senha antes pelo **Shell**.
- **FR-006**: A aplicação MUST NOT tentar detectar, armazenar ou definir senhas no convidado, nem
  exibir o caminho da chave privada.

### Key Entities *(include if feature involves data)*

- **Access (parte de `Instance`)**: dados observados de acesso da instância (`User`, `Hostname`,
  `SSHAddress`, `SSHLocalPort`, `SSHConfigFile`, `LoadDotSSHPubKeys`).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Nas duas versões suportadas do Lima (**2.0.0** e **2.3.0**), os campos de acesso
  exibidos nos detalhes correspondem exatamente aos valores retornados por `limactl list --json`
  nos estados `Stopped` e `Running`.
- **SC-002**: Em 100% dos casos com `ssh.config` ou `hostname` inseguros ou ausentes, nenhum
  comando SSH inseguro é exibido em **CLI**.
- **SC-003**: Nas duas dimensões de janela suportadas (**800 × 600** e **1024 × 768**), todo o
  quadro de detalhes continua cabendo sem rolagem acima de **Instance information**, e 100% dos
  testes das funcionalidades anteriores continuam aprovados.

## Assumptions

- O gerenciamento de chaves permanece 100% sob responsabilidade do Lima (chave própria em
  `~/.lima/_config/user` e `ssh.config` por instância).
- Escolher chaves `.pub` personalizadas ou habilitar `loadDotSSHPubKeys` na criação fica fora
  desta especificação e pode ser avaliado futuramente se houver demanda concreta.
- Nenhuma dependência externa nova é necessária.
