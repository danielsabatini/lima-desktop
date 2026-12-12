# Feature Specification: macOS Support

**Feature Branch**: `036-macos-support`

**Created**: 2026-12-10

**Status**: Approved (2026-12-10)

**Input**: User description: "Criar a versão para macOS do Lima Desktop. Deixar tudo pronto para rodar no Mac primeiro, inclusive os quality gates do projeto."

## Clarifications

### Session 2026-12-10

- Q: Qual o peso do macOS no produto? → A: O macOS é plataforma principal, no mesmo nível do Linux; o maior número possível de funcionalidades MUST funcionar nele.
- Q: Que ferramentas usar no macOS? → A: Somente recursos nativos do macOS e do Lima, sem emulação e sem programas de terceiros adicionais. O que não for possível de forma nativa fica indisponível no macOS, com o motivo em **Instance information** e na documentação, sem acrescentar complexidade para contornar.
- Q: O que fazer com **Console** e **Display** em instâncias `vz`? → A: **Display** usa a tela gráfica nativa do driver `vz`, aberta pelo próprio Lima. **Console** fica indisponível em instâncias `vz` e `krunkit`, porque o Lima só oferece console serial interativo no QEMU; o motivo aparece em **Instance information**.
- Q: Recursos exclusivos do Lima no macOS (Rosetta, rede `vzNAT`, `virtiofs`, discos de bloco do computador) entram nesta entrega? → A: Não. Esta entrega busca paridade com o Linux usando recursos nativos; recursos novos exclusivos do macOS ficam para specs futuras.
- Q: Quais Macs são suportados? → A: Somente Apple Silicon.
- Q: Esta entrega inclui a publicação oficial para macOS? → A: Não. Esta entrega gera o aplicativo localmente, sem assinatura; a publicação assinada e notarizada no GitHub Releases fica para uma spec própria.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Manage Instances on a Mac (Priority: P1)

Quem usa o Lima em um Mac abre o Lima Desktop e administra suas instâncias como no Linux: vê o diagnóstico do ambiente, a lista atualizada automaticamente (inclusive com mudanças feitas pela CLI), os detalhes de cada instância, e inicia, desliga, reinicia, cria, edita, clona, gerencia snapshots, discos e redes.

**Why this priority**: É o valor central do produto; sem ele não há versão para macOS.

**Independent Test**: Em um Mac com Lima instalado, abrir a aplicação, criar uma instância com os padrões sugeridos, iniciá-la, desligá-la e excluí-la, e conferir na CLI do Lima que cada operação ocorreu.

**Acceptance Scenarios**:

1. **Given** um Mac com Lima instalado, **When** o usuário abre a aplicação, **Then** o diagnóstico mostra o Lima, sua versão, o sistema, a arquitetura e os drivers de virtualização disponíveis, sem pedir pré-requisito que o macOS não exige.
2. **Given** um Mac sem Lima, **When** o usuário abre a aplicação, **Then** a orientação de instalação mostra os métodos oficiais para macOS.
3. **Given** instâncias criadas pela CLI do Lima com os drivers do macOS, **When** a lista é exibida, **Then** todas aparecem com estado, driver e recursos corretos e podem ser administradas.
4. **Given** o diálogo **New instance**, **When** ele abre, **Then** a memória sugerida respeita a memória do computador e os limites de recursos consideram a memória e o espaço livre reais do Mac.
5. **Given** uma instância criada pela aplicação, **When** o usuário a administra pela CLI do Lima, **Then** ela continua administrável pelos dois lados.

---

### User Story 2 - Access Instances from the Mac (Priority: P1)

O usuário abre uma sessão **Shell** de uma instância no Terminal do macOS, copia os comandos equivalentes em **CLI**, usa a tela gráfica nativa de instâncias `vz` e, em instâncias `qemu`, o console serial e a tela VNC com os programas do próprio macOS. O que não é possível de forma nativa aparece indisponível com o motivo.

**Why this priority**: Acesso à instância é parte do uso diário; sem ele o usuário volta para a CLI.

**Independent Test**: Com uma instância ligada, clicar em **Shell** e conferir que o Terminal abre logado na instância; habilitar a tela gráfica de uma instância `vz`, iniciá-la e conferir a janela; conferir **Console** e **Display** em uma instância de cada driver.

**Acceptance Scenarios**:

1. **Given** uma instância ligada, **When** o usuário clica em **Shell**, **Then** o Terminal do macOS abre uma sessão interativa na instância.
2. **Given** uma instância `vz` desligada, **When** o usuário habilita a tela gráfica em **Edit** e inicia a instância, **Then** o Lima abre a janela gráfica nativa da VM.
3. **Given** uma instância `vz` ligada com a tela gráfica habilitada, **When** o usuário vê **Display**, **Then** a ação indica que a tela já está na janela aberta pelo Lima; com a tela desabilitada, **Display** fica indisponível com o motivo e a orientação para habilitá-la em **Edit**.
4. **Given** uma instância `vz` ou `krunkit`, **When** o usuário vê **Console**, **Then** a ação fica indisponível com o motivo (o Lima só oferece console serial interativo no QEMU) em **Instance information**.
5. **Given** uma instância `qemu` ligada com console serial, **When** o usuário clica em **Console**, **Then** o console abre no Terminal do macOS como no Linux.
6. **Given** uma instância `qemu` ligada com VNC, **When** o usuário clica em **Display**, **Then** a tela abre no visualizador nativo do macOS sem expor a senha do VNC; se isso não for possível de forma nativa e segura, **Display** fica indisponível com o motivo.

---

### User Story 3 - Monitor the Mac and Its Instances (Priority: P2)

Com o monitoramento habilitado em **Settings → Monitoring**, o usuário vê em **Resources** o uso de CPU, memória e armazenamento do Mac e, na lista, o consumo de cada instância ligada medido no computador. **Instance monitoring** mostra as métricas de convidados Linux como no Linux.

**Why this priority**: Monitoramento já é parte da versão Linux; no Mac, sem ele, as telas ficariam vazias ou com valores falsos.

**Independent Test**: Habilitar o monitoramento, abrir **Resources** e comparar CPU, memória e armazenamento com o Monitor de Atividade do macOS; conferir o resumo de uso de uma instância ligada na lista.

**Acceptance Scenarios**:

1. **Given** o monitoramento do computador habilitado, **When** o usuário abre **Resources**, **Then** CPU, memória e armazenamento do Mac aparecem com valores coerentes com o Monitor de Atividade.
2. **Given** uma métrica que o macOS não fornece da mesma forma que o Linux, **When** a tela é exibida, **Then** a métrica aparece identificada como indisponível no macOS, nunca com valor zero ou inventado.
3. **Given** uma instância Linux ligada, **When** o usuário abre **Instance monitoring**, **Then** as métricas do convidado aparecem como no Linux.

---

### User Story 4 - Develop and Verify on a Mac (Priority: P1)

Quem contribui com o projeto em um Mac executa todos os quality gates do projeto (formatação, análise estática, lint com segurança, testes com race detector, testes de integração com as versões mínima e mais recente validada do Lima, vulnerabilidades e SonarQube) e obtém o mesmo veredito que obteria no Linux.

**Why this priority**: A constituição só permite declarar uma plataforma suportada com testes automatizados executados nela, e sem os gates não há integração na `dev`.

**Independent Test**: Em um Mac limpo com os pré-requisitos do `CONTRIBUTING.md`, executar a verificação completa do projeto e obter aprovação, inclusive no SonarQube.

**Acceptance Scenarios**:

1. **Given** um Mac com os pré-requisitos documentados, **When** o contribuidor executa a verificação completa, **Then** todos os gates executam e são aprovados, sem teste ignorado por causa da plataforma sem justificativa registrada.
2. **Given** os testes de integração, **When** executados no Mac, **Then** usam binários oficiais do Lima para macOS verificados por checksum, em diretório isolado, sem tocar no `~/.lima` do usuário.
3. **Given** uma alteração no código, **When** o pipeline automatizado roda, **Then** os gates também executam em macOS.

> Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): o projeto não tem pipeline
> disparado por alteração no código; o `.github/workflows/ci.yml` foi removido no commit `22df13e`
> (2026-11-30). O único workflow é o `.github/workflows/release.yml`, disparado por tag `v*` ou por
> `workflow_dispatch`, cujo job `validate-macos` executa os gates em macOS. Fora dele, os gates em macOS
> rodam com `make verify` local em um Mac. Este cenário vale nesse escopo.

---

### User Story 5 - Get Lima Desktop for macOS (Priority: P3)

O usuário obtém o Lima Desktop para macOS como aplicativo do Mac, com ícone e nome próprios, e o abre sem privilégios de administrador.

**Why this priority**: Depois que o produto funciona e é verificado no Mac, o aplicativo local permite validá-lo como o usuário final o usará; a publicação oficial fica para uma spec própria.

**Independent Test**: Gerar o aplicativo localmente, copiá-lo para `Applications`, abri-lo e conferir ícone, nome, versão em **About** e `--version`.

**Acceptance Scenarios**:

1. **Given** o build local para macOS, **When** o usuário abre o aplicativo gerado, **Then** ele mostra nome, ícone e versão do Lima Desktop.
2. **Given** o aplicativo gerado localmente, **When** é aberto pelo Finder, **Then** encontra o Lima e funciona como quando executado pelo terminal.
3. **Given** o pipeline de release, **When** uma tag é publicada, **Then** nenhum artefato macOS é publicado nesta entrega.

### Edge Cases

- Lima instalado fora do `PATH` padrão do macOS (por exemplo, `/opt/homebrew/bin` quando a aplicação é aberta pelo Finder, que não herda o `PATH` do shell).
- Instâncias com drivers diferentes (`vz`, `qemu`, `krunkit`) na mesma lista.
- Arquivos de execução do Lima remanescentes de uma instância parada (por exemplo, arquivos de PID após um desligamento abrupto) não podem fazer a instância parecer ligada nem atribuir processos de outro programa a ela.
- Atalhos de teclado: `Command` no lugar de `Ctrl`, exceto `Ctrl+]` do console serial, que é interpretado pelo próprio console.
- Fechar a última janela no macOS encerra a aplicação sem interromper VMs, como no Linux.
- Mac com Lima 2.0.0 oficial: criação bloqueada como no Linux, com a mesma orientação de atualização.
- O usuário fecha a janela gráfica nativa de uma instância `vz`: o efeito sobre a VM é o definido pelo Lima, a aplicação reflete o estado observado e a documentação descreve o comportamento.
- Instância `qemu` no Mac sem QEMU instalado: aparece na lista com o problema reportado pelo Lima, sem que a aplicação exija ou instale o QEMU.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A aplicação MUST executar no macOS em Apple Silicon com todas as funcionalidades da versão Linux que não dependem de recurso exclusivo de outro sistema operacional, com os privilégios do usuário corrente.
- **FR-002**: O diagnóstico do ambiente MUST tratar o Lima como único pré-requisito obrigatório no macOS, MUST listar os drivers de virtualização disponíveis e MUST orientar a instalação pelos métodos oficiais do Lima para macOS.
- **FR-003**: A aplicação MUST localizar o `limactl` também quando aberta pelo Finder, sem depender do `PATH` do shell do usuário, e MUST continuar respeitando a variável `LIMACTL`.
- **FR-004**: A memória sugerida e os limites de criação, edição e clonagem MUST usar a memória e o espaço livre reais do Mac.
- **FR-005**: **Shell** MUST abrir a sessão interativa no Terminal do macOS, com argumentos separados e sem interpolação em shell.
- **FR-006**: No macOS, a aplicação MUST usar somente recursos nativos do macOS e do Lima, MUST NOT exigir QEMU nem programas de terceiros adicionais e MUST NOT emular recursos ausentes. Toda funcionalidade indisponível no macOS MUST aparecer indisponível com o motivo em **Instance information** (ou na tela correspondente) e MUST constar das limitações conhecidas do `docs/user-guide.md`.
- **FR-007**: Em instâncias `vz`, **Edit** MUST permitir habilitar e desabilitar a tela gráfica nativa do driver, e **Display** MUST refletir esse estado; a janela gráfica MUST ser aberta e gerenciada pelo Lima.
- **FR-008**: **Console** MUST ficar disponível somente em instâncias `qemu` com console serial; em instâncias `vz` e `krunkit`, MUST ficar indisponível com o motivo.
- **FR-009**: **Display** de instâncias `qemu` com VNC MUST usar o visualizador nativo do macOS sem expor a senha do VNC em argumentos de processo, logs ou arquivos legíveis por outros usuários; se não houver forma nativa e segura, MUST ficar indisponível com o motivo.
- **FR-010**: O monitoramento do computador MUST medir, com interfaces nativas do macOS, CPU, memória, armazenamento e taxas de leitura/escrita e RX/TX do Mac e o consumo de cada instância ligada; métricas sem equivalente nativo MUST aparecer como indisponíveis, nunca como zero.
- **FR-011**: A atribuição de processos do computador a instâncias MUST continuar validando os arquivos de PID do Lima, para não atribuir processos de outros programas.
- **FR-012**: Log, canal de instância única e preferências MUST usar os diretórios do usuário no macOS e MUST NOT gravar em `~/.lima`.
- **FR-013**: Os atalhos de teclado MUST usar `Command` no macOS, e a ajuda (**Help → Keyboard shortcuts**) e o `docs/user-guide.md` MUST mostrar a tecla correta para cada plataforma.
- **FR-014**: Todos os quality gates do projeto MUST executar e ser aprovados em macOS, localmente e no pipeline automatizado.
  - Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): "pipeline automatizado" é o `.github/workflows/release.yml` (tag `v*` ou `workflow_dispatch`, job `validate-macos`); não há CI por push desde a remoção do `ci.yml` no commit `22df13e`. Localmente, os gates em macOS rodam com `make verify`.
- **FR-015**: Os testes de integração MUST executar em macOS contra a versão mínima e a mais recente validada do Lima, com binários oficiais verificados por checksum e diretório do Lima isolado.
- **FR-016**: O projeto MUST gerar localmente, sem credenciais, um aplicativo macOS com nome, ícone e metadados de versão do Lima Desktop; o pipeline de release MUST NOT publicar artefatos macOS nesta entrega.
- **FR-017**: A documentação (`README.md`, `CONTRIBUTING.md`, `docs/user-guide.md`, `docs/release.md`, `docs/architecture.md` e `SECURITY.md`) MUST refletir o suporte ao macOS e suas limitações conhecidas, e MUST NOT declarar o macOS suportado antes de FR-014 e FR-015 serem atendidos.
- **FR-018**: O comportamento no Linux MUST permanecer inalterado.

### Key Entities

- **Host platform capabilities**: o que o computador oferece (memória, espaço livre, métricas, terminal, visualizador), por sistema operacional, com estado presente, ausente ou desconhecido.
- **Instance driver capabilities**: o que o driver de uma instância (`vz`, `qemu`, `krunkit`) permite à aplicação (console, tela gráfica), lido do Lima.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em um Mac Apple Silicon, 100% dos cenários do `quickstart.md` das funcionalidades existentes que não dependem de recurso exclusivo do Linux passam.
- **SC-002**: Criar, iniciar, desligar e excluir uma instância pela aplicação leva no máximo o mesmo número de passos que no Linux.
- **SC-003**: CPU e memória do Mac exibidos em **Resources** diferem no máximo 10 pontos percentuais do Monitor de Atividade no mesmo momento.
- **SC-004**: Nenhuma métrica, ação ou botão aparece com valor falso no macOS: 100% dos recursos indisponíveis mostram o motivo.
- **SC-005**: A verificação completa do projeto é aprovada em macOS e em Linux, localmente e no pipeline, com cobertura mínima de 80% no código novo.
- **SC-006**: Fechar a aplicação no Mac mantém 100% das VMs ligadas em execução.

## Assumptions

- Somente Apple Silicon (`darwin/arm64`): o macOS 27 só roda em Apple Silicon, e o driver padrão do Lima no macOS (`vz`) é o caminho principal de uso.
- Versão mínima do macOS: a mais antiga suportada simultaneamente pelo Lima e pelo Go 1.27, definida no planejamento com base na documentação oficial; a validação ocorre no macOS 27.
- O terminal é o aplicativo Terminal do macOS e o visualizador VNC é o do próprio macOS; outros programas ficam fora do escopo.
- A opção de tela gráfica em **Edit** e as mensagens de indisponibilidade reaproveitam os padrões visuais existentes; se o planejamento identificar mudança visual relevante (por exemplo, no menu da aplicação do macOS), ela será precedida de protótipo HTML, como exige o Princípio VII.
- Linux e macOS são plataformas principais do produto. O Linux AMD64 continua sendo a plataforma inicial de referência da constituição (Princípio VII), e esta entrega não altera seu comportamento.
- Windows e Linux ARM64 ficam fora do escopo.
- Fora do escopo desta entrega, para specs futuras: publicação assinada e notarizada para macOS; recursos exclusivos do Lima no macOS (Rosetta, rede `vzNAT`, `virtiofs`, discos de bloco do computador).
- Fora do escopo por decisão: console serial em instâncias `vz` e `krunkit` (o Lima não o oferece) e qualquer recurso que exija emulação ou programa de terceiros no macOS.
