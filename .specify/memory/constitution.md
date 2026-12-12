# Lima Desktop Constitution

Lima Desktop é uma aplicação desktop open source para administração de máquinas virtuais
gerenciadas pelo [Lima](https://lima-vm.io/). Os termos MUST, MUST NOT, SHOULD, SHOULD NOT e MAY
são interpretados conforme a RFC 2119.

## Core Principles

### I. Security by Design (NON-NEGOTIABLE)

- A aplicação MUST executar com os privilégios do usuário corrente.
- A aplicação MUST NOT exigir execução como root.
- Operações privilegiadas MUST utilizar exclusivamente os mecanismos oficialmente suportados pelo
  Lima e pelo sistema operacional.
- A execução de processos externos MUST utilizar argumentos explícitos e separados; entradas do
  usuário MUST NOT ser interpoladas em comandos shell.
- Entradas externas (usuário, arquivos, saída de processos, variáveis de ambiente) MUST ser
  validadas antes de serem utilizadas em operações.
- Operações destrutivas MUST exigir confirmação explícita do usuário.
- Credenciais, tokens e informações sensíveis MUST NOT ser registrados em logs.
- Toda dependência nova MUST ter necessidade, manutenção, licença e superfície de ataque
  avaliadas antes da adoção, com versão fixada e resolução reproduzível (`go.mod` e `go.sum`).
- Dependências MUST ser avaliadas quanto a vulnerabilidades conhecidas continuamente no pipeline
  de qualidade.
- Controles de segurança obrigatórios MUST NOT ser adiados para incrementos futuros.

**Rationale**: A aplicação controla máquinas virtuais, redes, montagens de diretórios e chaves
SSH do usuário. Privilégios mínimos, ausência de shell interpolation e validação de entradas
eliminam as classes de vulnerabilidade mais prováveis em uma ferramenta que orquestra processos
externos. Segurança é o pilar de maior prioridade.

### II. Simplicity and Additive Evolution

- Cada etapa MUST entregar valor próprio e ser construída sobre as etapas anteriores.
- Tarefas técnicas isoladas MAY compor um incremento, mas MUST NOT ser apresentadas como entrega
  funcional sem uma capacidade utilizável pelo usuário.
- Contratos, configurações ou comportamentos existentes MUST NOT ser descartados sem uma
  estratégia de migração documentada.
- Abstrações, interfaces, camadas, serviços e dependências MUST possuir um requisito concreto que
  justifique sua existência.
- Flexibilidade destinada exclusivamente a requisitos hipotéticos MUST NOT ser implementada.
- Funcionalidades equivalentes MUST seguir um único padrão de implementação.
- A biblioteca padrão do Go MUST ser priorizada sobre dependências externas.
- Corretude MUST preceder desempenho.
- Otimizações que aumentem a complexidade MUST ser justificadas por medições.
- A arquitetura MUST permanecer um monólito modular enquanto não existir requisito comprovado que
  justifique outra abordagem.
- A aplicação MUST NOT introduzir servidores HTTP, bancos de dados, sistemas de mensageria ou
  daemons próprios sem necessidade comprovada e revisão arquitetural.

**Rationale**: Cada componente adicional amplia a superfície de ataque, o custo de manutenção e
as formas de falha. Evolução aditiva preserva a confiança dos usuários e permite que o projeto
cresça sem reescritas.

### III. Idiomatic and Readable Go

- Todo código de aplicação MUST ser desenvolvido em Go.
- A interface gráfica MUST ser desenvolvida utilizando Fyne.
- A aplicação MUST NOT depender de JavaScript, TypeScript, Node.js, Electron ou frameworks
  frontend web.
- O código MUST seguir as convenções oficiais e idiomáticas do ecossistema Go (Effective Go, Go
  Code Review Comments).
- Implementações explícitas MUST ser preferidas a comportamentos implícitos.
- Interfaces MUST ser pequenas e introduzidas somente quando houver necessidade concreta.
- Erros MUST ser tratados explicitamente; erros MUST NOT ser descartados silenciosamente.
- Panic MUST NOT ser utilizado como mecanismo convencional de tratamento de erros.
- Estado global mutável MUST NOT ser utilizado sem justificativa técnica documentada.
- Funções init() com efeitos colaterais MUST NOT ser utilizadas sem justificativa técnica
  documentada.
- Comentários MUST explicar decisões, restrições e comportamentos não evidentes, em vez de repetir
  o código.
- O código MUST ser compreensível por um desenvolvedor que esteja aprendendo Go, sem sacrificar
  qualidade, segurança ou práticas idiomáticas.
- Nomes de pacotes, arquivos de código, funções, variáveis, constantes, tipos e comentários de
  código MUST utilizar inglês.

**Rationale**: Uma única linguagem e um único toolkit gráfico reduzem dependências e superfície
de ataque, e produzem um binário nativo. Código idiomático e explícito facilita revisão,
auditoria e contribuição da comunidade open source.

### IV. Native Lima Integration (NON-NEGOTIABLE)

- O Lima MUST permanecer responsável pelo gerenciamento do ciclo de vida das máquinas virtuais.
- O Lima MUST ser a única fonte de verdade (SSOT) para o estado e a configuração das instâncias.
- A integração MUST priorizar a CLI oficial `limactl` e suas interfaces documentadas.
- A aplicação MUST NOT reimplementar funcionalidades existentes no Lima.
- A aplicação MUST NOT depender de um fork do Lima.
- APIs internas, arquivos internos e pacotes Go sem contrato público de estabilidade MUST NOT ser
  utilizados sem justificativa documentada.
- Instâncias criadas pela CLI MUST permanecer administráveis pela interface gráfica, e instâncias
  criadas pela interface gráfica MUST permanecer administráveis pela CLI.
- Configurações válidas existentes MUST ser preservadas, inclusive campos desconhecidos pela
  aplicação.
- O encerramento da aplicação MUST NOT interromper máquinas virtuais em execução.
- A aplicação MUST detectar capacidades e limitações da versão instalada do Lima, do sistema
  operacional e do driver de virtualização.

**Rationale**: Lima Desktop é uma interface sobre o Lima, não um substituto. Delegar ao Lima o
ciclo de vida e o estado evita divergências, preserva compatibilidade com a CLI e reduz o custo de
acompanhar a evolução do upstream.

### V. Operational Robustness and Resilience

- Operações potencialmente bloqueantes MUST ser executadas sem bloquear a interface gráfica.
- Operações assíncronas MUST possuir tratamento explícito de erros, cancelamento e timeout quando
  aplicável.
- Goroutines MUST possuir ciclo de vida definido e condições de encerramento.
- Recursos externos (processos, arquivos, pipes, conexões) MUST ser liberados corretamente.
- Atualizações da interface gráfica MUST respeitar o modelo de concorrência do Fyne.
- Operações conflitantes sobre uma mesma instância MUST ser impedidas.
- O estado observado do Lima MUST ser distinguido do estado transitório de operações solicitadas
  pela aplicação.
- Observações do Lima MUST distinguir recurso presente, ausente e desconhecido; uma falha de
  observação MUST NOT ser interpretada como ausência.
- Resultados de observação ou de operação obsoletos MUST NOT substituir estado mais recente nem
  ser interpretados como estado atual.
- Decisões que derivam ações ou disponibilidade a partir do estado MUST ser funções puras,
  determinísticas e testáveis sem I/O.
- Falhas MUST ser apresentadas ao usuário de maneira clara e acionável.
- Erros MUST ser explícitos e estruturados, identificando contexto, causa conhecida, possibilidade
  de nova tentativa e ação recomendada; erros MUST NOT ser ocultados nem substituídos por mensagens
  genéricas que impeçam o diagnóstico.
- A aplicação MUST recuperar seu estado a partir do Lima após reinicializações ou falhas.
- O sucesso de uma operação MUST ser determinado pelo resultado efetivo da operação e, quando
  necessário, pela confirmação do estado observado.

**Rationale**: Operações sobre VMs são lentas e podem falhar parcialmente. Concorrência
controlada, separação entre estado observado e transitório, descarte de observações obsoletas e
recuperação a partir do Lima garantem que a interface nunca apresente um estado falso nem deixe
recursos órfãos. Decisões puras tornam as regras de estado verificáveis por testes.

### VI. Quality and Testability

- O código MUST ser formatado com `gofmt`.
- O projeto MUST utilizar Go Modules para gerenciamento de dependências.
- A lógica de integração com o Lima MUST ser testável independentemente da interface gráfica.
- Comportamentos críticos MUST possuir testes automatizados.
- Correções de defeitos MUST incluir testes de regressão quando tecnicamente aplicável.
- Testes unitários MUST NOT depender de uma instalação real do Lima.
- Testes de integração MUST utilizar ambientes controlados e possuir isolamento explícito.
- O pipeline de qualidade MUST executar `gofmt`, `go vet`, `golangci-lint`, `go test`,
  `govulncheck` e a análise do SonarQube do projeto.
- A configuração do `golangci-lint` MUST ser versionada no repositório, com o conjunto de linters
  explícito e incluindo análise de segurança (`gosec`); supressões de lint MUST conter
  justificativa.
- O quality gate do SonarQube MUST ser aprovado antes de cada integração nas branches `dev`, `stg`
  e `main`; a cobertura de testes do código novo MUST ser de no mínimo 80%.
- Toda interface do Lima consumida MUST possuir testes de contrato baseados em saídas reais do
  Lima, anonimizadas.
- Testes de contrato e de integração MUST cobrir a versão mínima suportada do Lima e a versão
  estável mais recente validada.
- Tokens e credenciais de ferramentas de análise MUST NOT ser versionados.
- Testes de concorrência MUST utilizar o race detector (`-race`) nas plataformas compatíveis.
- Falhas nos quality gates MUST impedir a integração de alterações.

**Rationale**: Quality gates automatizados tornam os princípios verificáveis. Isolar a
integração com o Lima da interface gráfica permite testes rápidos, determinísticos e
reproduzíveis em qualquer ambiente de CI. A análise contínua do SonarQube e a cobertura mínima no
código novo impedem a degradação gradual da qualidade, e os testes de contrato detectam mudanças
no Lima antes que cheguem ao usuário. Testar a versão mínima e a mais recente validada comprova a
faixa de compatibilidade declarada e revela diferenças de comportamento entre versões.

### VII. User Experience and Portability

- A interface MUST priorizar clareza, consistência, acessibilidade e simplicidade operacional.
- Operações equivalentes MUST apresentar comportamentos e padrões visuais consistentes.
- A interface MUST fornecer feedback durante operações demoradas.
- Mensagens de erro MUST informar o problema e, quando possível, indicar como resolvê-lo.
- Funcionalidades incompatíveis com o ambiente MUST ser desabilitadas ou identificadas
  claramente.
- A arquitetura MUST suportar Linux, macOS e Windows; decisões técnicas, dependências e
  interfaces MUST NOT impedir a execução em qualquer uma dessas plataformas.
- Linux AMD64 MUST ser a plataforma inicial de referência.
- Uma plataforma MUST ser declarada suportada somente após validação por especificação própria,
  com testes automatizados executados nessa plataforma.
- Particularidades de sistemas operacionais (caminhos, executáveis, variáveis de ambiente,
  diretórios de dados e drivers de virtualização) MUST permanecer isoladas em pontos únicos e
  explícitos do código.
- A aplicação MUST preservar a autonomia do usuário para administrar o Lima diretamente pela CLI.
- O Lima Desktop MUST possuir identidade própria: nome, identidade visual, linguagem, fluxos e
  conceitos.
- Outros produtos MAY ser consultados como referência; decisões de UX MUST ser justificadas pelos
  requisitos e princípios do Lima Desktop, e MUST NOT ser justificadas por paridade com outro
  produto.
- Código, assets, ícones, textos e identidade visual de terceiros MUST NOT ser reproduzidos.
- Mudanças visuais ou de layout relevantes MUST ser precedidas por propostas visuais em HTML
  interativo (protótipos descartáveis, fora do controle de versão), com alternância entre temas
  claro e escuro, navegação interativa quando houver seções e uso da paleta oficial, respeitando os
  recursos reais do Fyne, para comparação, escolha e aprovação antes da especificação final ou da
  implementação.

**Rationale**: O valor da aplicação está em tornar a administração do Lima mais clara, sem
retirar controle do usuário. O Lima e o Fyne suportam Linux, macOS e Windows; uma arquitetura
multiplataforma desde o início evita reescritas. Uma plataforma de referência inicial e a
validação gradual por especificação reduzem o escopo de cada entrega sem comprometer a
portabilidade, e o isolamento das particularidades de cada sistema operacional a preserva. O Lima
Desktop é a interface do Lima, não um clone de ferramentas de containers: seu modelo próprio (VMs
Linux completas, convivência com a CLI e o Lima como fonte da verdade) exige identidade e decisões
próprias, e a não reprodução de material de terceiros protege o projeto juridicamente. Protótipos
HTML interativos antes do código permitem comparar alternativas e validar hierarquia nos dois temas
com baixo custo, evitando retrabalho na interface.

### VIII. Spec-Driven Development

- O projeto MUST utilizar Spec-Driven Development através do GitHub Spec Kit.
- Cada funcionalidade MUST possuir uma especificação aprovada antes da implementação.
- A implementação MUST ser precedida pelo planejamento técnico e pela decomposição em tarefas.
- Requisitos funcionais (`spec.md`), decisões técnicas (`plan.md`, `research.md`) e tarefas
  (`tasks.md`) MUST permanecer em seus respectivos artefatos.
- Decisões técnicas MUST utilizar documentação oficial como fonte primária.
- Divergências de padrões consolidados MUST ser justificadas no `research.md` da funcionalidade.
- Violações da constituição MUST ser registradas no Complexity Tracking do `plan.md` e aprovadas
  explicitamente antes da implementação.
- Toda alteração MUST ser rastreável a um requisito do `spec.md` ou a uma tarefa do `tasks.md`,
  independentemente de ter sido produzida por pessoa ou por agente de IA.
- Alterações MUST ser incrementais, rastreáveis e verificáveis.
- Alterações de código feitas durante a validação de uma funcionalidade MUST ser registradas como
  tarefa no `tasks.md` dessa funcionalidade, e o `plan.md` MUST permanecer coerente com elas.
- Uma especificação que substitua requisitos de especificação anterior MUST declarar
  explicitamente os requisitos substituídos; os requisitos substituídos MUST permanecer inalterados
  como registro histórico, recebendo somente notas datadas de supersessão.
- Registros de validação MUST NOT declarar como verificado o que não foi executado e registrado;
  pendências MUST permanecer explícitas até seu encerramento com evidência.

**Rationale**: Especificações aprovadas antes do código tornam o escopo explícito e auditável,
inclusive para contribuições geradas por agentes de IA, e impedem que decisões técnicas sejam
tomadas sem registro. Supersessões declaradas e pendências explícitas impedem que requisitos
revogados pareçam vigentes e que validações não executadas pareçam concluídas.

### IX. Language and Documentation

- As regras deste princípio MUST ser aplicadas à documentação do produto e aos artefatos do Spec
  Kit; arquivos de regras dos agentes de desenvolvimento (`AGENTS.md`) seguem suas próprias
  regras.
- Todos os títulos e subtítulos da documentação MUST utilizar inglês.
- Todo conteúdo textual da documentação MUST utilizar português do Brasil.
- Termos técnicos consolidados SHOULD permanecer em seu idioma original quando a tradução
  comprometer a precisão.
- Os termos normativos MUST, MUST NOT, SHOULD, SHOULD NOT e MAY MUST permanecer em inglês.
- Identificadores de requisitos, entidades, componentes, comandos e artefatos MUST utilizar
  inglês.
- A documentação gerada pelo Spec Kit MUST seguir esse mesmo padrão, incluindo
  `constitution.md`, `spec.md`, `plan.md`, `research.md`, `data-model.md`, `quickstart.md`,
  `tasks.md` e checklists.
- A documentação MUST ser objetiva, consistente, tecnicamente precisa e livre de ambiguidades.
- A documentação do produto MUST refletir o comportamento implementado e MUST NOT apresentar
  capacidades futuras como existentes.
- Cada funcionalidade SHOULD produzir uma nota em `docs/learning/<feature>.md` com os conceitos de
  Go utilizados, sua localização no código e links para a documentação oficial.

**Rationale**: Títulos e identificadores em inglês mantêm a estrutura compatível com o Spec Kit e
com o ecossistema Go; conteúdo em português do Brasil atende ao público principal do projeto. Um
padrão único elimina ambiguidade entre artefatos. Notas de aprendizado tornam o projeto acessível
a quem está aprendendo Go, sem transformar comentários de código em material didático.

## Pillar Priority

Os pilares do projeto, em ordem de prioridade, são: **1. Segurança**, **2. Simplicidade**,
**3. Robustez**, **4. Resiliência**.

- Quando regras ou decisões entrarem em conflito, o pilar de maior prioridade MUST prevalecer, sem
  dispensar os requisitos obrigatórios dos demais pilares.
- Em condições equivalentes, MUST prevalecer a solução mais explícita, simples e verificável.
- A resolução de conflitos entre pilares MUST ser registrada no `research.md` da funcionalidade.
- Ganhos de simplicidade, robustez ou resiliência MUST NOT justificar a redução de segurança.

## Development Workflow and Quality Gates

- Toda alteração MUST seguir o fluxo do Spec Kit: especificação → planejamento → tarefas →
  implementação.
- O `plan.md` MUST conter um Constitution Check aprovado antes da Phase 0 e reavaliado após a
  Phase 1.
- Toda revisão de código MUST verificar a conformidade com esta constituição.
- Alterações MUST NOT ser integradas enquanto qualquer quality gate definido no Princípio VI
  falhar.
- Novas dependências MUST ser justificadas no `research.md` com finalidade, alternativas
  avaliadas (incluindo a biblioteca padrão), licença e resultado da avaliação de vulnerabilidades.
- O produto MUST utilizar SemVer 2.0 como versão única, com tags `vX.Y.Z` na branch principal.
- O `CHANGELOG.md` MUST seguir Keep a Changelog 1.1 e registrar as mudanças visíveis ao usuário.
- Commits MUST seguir Conventional Commits 1.0.0, com escopo referente ao pacote ou à área; mudanças
  incompatíveis MUST ser sinalizadas com `!` ou `BREAKING CHANGE:`.
- O repositório MUST manter as branches permanentes `dev` (integração), `stg` (homologação) e
  `main` (produção, a branch principal).
- Branches de funcionalidade MUST seguir o padrão `NNN-nome`, vinculadas ao diretório
  correspondente em `specs/`, MUST ser criadas a partir da `dev` e MUST ser integradas somente à
  `dev`.
- As mudanças MUST ser promovidas na ordem `dev` → `stg` → `main` e MUST NOT pular etapas,
  inclusive em correções urgentes.
- A `stg` e a `main` MUST NOT receber commits diretos: somente a integração da etapa anterior.
- Os quality gates do Princípio VI MUST ser aprovados antes de cada integração na `dev`, na `stg` e
  na `main`.

## Governance

- **Precedence**: Esta constituição MUST prevalecer sobre os demais documentos, convenções,
  templates, artefatos e decisões técnicas do projeto. Em caso de conflito, o documento divergente
  MUST ser corrigido. A conduta dos agentes de desenvolvimento é regida pelo `AGENTS.md`, que esta
  constituição detalha e torna mais rígida no que se refere ao projeto, sem contradizê-lo.
- **Project structure registry**: A estrutura vigente do repositório MUST estar documentada em
  `docs/architecture.md`, incluindo pacotes, responsabilidades e dependências permitidas entre
  eles. O `README.md` MUST indicar a localização desta constituição e do `docs/architecture.md`.
  Toda funcionalidade que alterar a estrutura MUST atualizar o `docs/architecture.md` na mesma
  entrega; a decisão e sua justificativa MUST permanecer no `plan.md` e no `research.md`.
- **Amendment process**: Alterações MUST ser propostas por pull request que modifique
  exclusivamente `.specify/memory/constitution.md`, contendo justificativa, impacto nos artefatos
  existentes e, quando aplicável, estratégia de migração. Alterações MUST ser aprovadas
  explicitamente pelos mantenedores antes da integração.
- **Versioning**: A constituição MUST utilizar versionamento semântico:
  - MAJOR: remoção ou redefinição incompatível de princípios ou regras de governança.
  - MINOR: adição de princípio ou seção, ou expansão material de regras existentes.
  - PATCH: esclarecimentos, correções de redação e refinamentos sem alteração semântica.
- **Dates**: A data de ratificação MUST registrar a adoção original e MUST NOT ser alterada. A
  data da última alteração MUST ser atualizada a cada amendment. Datas MUST utilizar o formato
  ISO 8601 (YYYY-MM-DD).
- **Compliance verification**: A conformidade MUST ser verificada no planejamento (Constitution
  Check do `plan.md`), na implementação (quality gates automatizados) e na revisão (pull request
  review). Não conformidades MUST bloquear a integração.
- **Applicability**: No Constitution Check, cada obrigação MUST ser classificada como conforme, não
  aplicável (`N/A`) ou não conforme, com evidência ou justificativa objetiva. A não aplicabilidade
  MUST NOT ser usada para contornar uma obrigação pertinente. Rótulos fora dessas três categorias
  MUST NOT ser utilizados. O uso de interface, arquivo interno ou pacote sem contrato público de
  estabilidade com justificativa documentada no `research.md`, conforme admitido pelo Princípio IV,
  MUST ser classificado como conforme, com a evidência apontando para a justificativa. Uma exceção
  aprovada MUST ser classificada como não conforme, com referência ao registro no Complexity
  Tracking. A evidência MUST apontar para artefatos versionados ou registros permanentes; locais
  descartáveis fora do controle de versão MUST NOT ser utilizados como evidência.
- **Analysis severity**: O `/speckit.analyze` MUST classificar violações de regras MUST como
  `CRITICAL`.
- **Architectural exceptions**: Exceções MUST ser registradas no Complexity Tracking do `plan.md`
  com a regra violada, a necessidade concreta e as alternativas mais simples rejeitadas, e MUST
  ser aprovadas explicitamente antes da implementação. O registro, isoladamente, MUST NOT
  autorizar uma violação. Exceções MUST ser limitadas à funcionalidade em que foram aprovadas e
  MUST NOT constituir precedente. Exceções recorrentes MUST motivar uma proposta de amendment.
- **Non-negotiable principles**: Princípios marcados como `NON-NEGOTIABLE` MUST NOT admitir
  exceções; sua alteração MUST ocorrer somente por amendment.
- **Template synchronization**: Cada amendment MUST incluir a verificação dos templates e
  documentos dependentes do Spec Kit (`.specify/templates/*`, comandos e documentação de
  orientação de agentes). Divergências identificadas MUST ser corrigidas no mesmo pull request ou
  registradas como pendência rastreável.
- **Definition of Done**: Uma alteração MUST ser considerada concluída somente quando: (1) objetivo
  e escopo estiverem atendidos; (2) os critérios de aceitação aplicáveis estiverem satisfeitos; (3)
  os quality gates estiverem aprovados; (4) contratos e comportamentos existentes estiverem
  preservados ou migrados; (5) os requisitos de segurança estiverem cumpridos; (6) documentação,
  `CHANGELOG.md` e registros afetados estiverem atualizados; e (7) o resultado estiver apto ao uso
  no contexto previsto.

Princípio final: construir a menor solução correta, segura e utilizável, validar seu valor e
evoluir progressivamente, sem introduzir complexidade antes da necessidade.

**Version**: 1.9.0 | **Ratified**: 2026-11-29 | **Last Amended**: 2026-12-11
