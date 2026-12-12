# Validation: macOS Support

**Date**: 2026-12-10 | **Branch**: `036-macos-support`

> Registro da validação feita em um Mac Apple Silicon (macOS 27.2.1, Go 1.27.5, Lima 2.3.1). O que
> **não** foi feito está em [Pending](#pending): esta especificação ainda não pode ser declarada
> concluída.

## T006: Lint Finding Not Reported by Earlier Validations

**Observation**: `revive` (`unexported-return`) aponta `ComputeInstanceHostConsumption`
(`internal/inventory/monitoring_host_processes.go`), exportada e retornando o tipo não exportado
`hostProcBaseline`. As validações das entregas 024 a 034 registram `golangci-lint` com `0 issues`,
e a `v0.1.0` foi publicada com o pipeline de release executando `make check`.

**Reproduction** (2026-12-10, macOS 27.2.1 arm64, Go 1.27.5, `golangci-lint` 2.15.0 instalado com
`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`, checkouts limpos em
`git worktree`):

| Commit | Result |
|---|---|
| `7b1abc0` (introduz a função) | 1 apontamento `unexported-return` |
| `73f31c0` | 1 apontamento `unexported-return` |
| `v0.1.0` | 1 apontamento `unexported-return` |

**Conclusion** (2026-12-10, com o `gh` autenticado e uma segunda reprodução): o apontamento **só
existe quando o lint roda no macOS**; não é uma regressão de código nem um erro do pipeline.

| Onde | Linter | `v0.1.0` (commit `e54500e`) |
|---|---|---|
| Pipeline real do GitHub (`ubuntu-22.04`, run `47661181654`) | oficial `2.15.0` | `0 issues.` |
| Linux amd64 (contêiner `ubuntu:22.04`, Go 1.27.5), inclusive com `GOOS=darwin` | oficial `2.15.0` | `0 issues.` |
| macOS arm64 (Go 1.27.5) | oficial `2.15.0` (SHA-256 verificado) | 1 apontamento (`revive`, `unexported-return`) |
| macOS arm64 (Go 1.27.5) | `go install ...@v2.15.0` | 1 apontamento (`revive`, `unexported-return`) |

**Not determined**: por que o `revive` reporta no macOS e não no Linux, com o mesmo binário, a mesma
versão do Go e a mesma configuração. Fica descartado que seja a forma de instalar o linter. Consequência
prática: o gate do macOS pega algo que o do Linux não pega, o que justifica mantê-lo; e o código
corrigido (função não exportada) passa nas duas plataformas.

**Fix**: `computeInstanceHostConsumption` agora é não exportada (T003); `golangci-lint` sem
apontamentos em `internal/inventory`.

## T039: Host Metrics Against the System Tools

**Method** (2026-12-10, macOS 27.2.1, Apple Silicon, 12 CPUs, 24 GiB): o código de produção
(`ReadHostSample`, `ReadHostProcessesSample`) foi executado em um teste temporário e os valores foram
comparados com as ferramentas do próprio macOS, em janelas alinhadas.

| Metric | Application | System tool | Difference |
|---|---|---|---|
| CPU ocupada (janela de 3 s) | 9,0 % | 13,4 % (`top`, mesma janela) | 4,4 pontos percentuais |
| Memória em uso | 13,49 GiB | 13,50 GiB (contas do `vm_stat`: app + wired + compressed) | 0,01 GiB |
| Rede `en0` recebida | 3 076 871 168 B | 3 076 873 275 B (`netstat -ibn`) | 2 KB (leitura ~1 s depois) |
| Rede `en0` enviada | 192 166 912 B | 192 232 934 B (`netstat -ibn`) | 66 KB (leitura ~1 s depois) |
| Disco principal, leitura | 39 892 963 328 B | 39 892 992 000 B (`ioreg`) | 28 KB (leitura depois) |
| Disco principal, escrita | 35 424 145 408 B | 35 424 260 096 B (`ioreg`) | 115 KB (leitura depois) |
| Armazenamento total / disponível | 494,4 GB / 108,1 GB | 494,4 GB / 108,2 GB (`df`) | 0,1 GB |

- **SC-003** (CPU e memória a até 10 pontos percentuais do Monitor de Atividade): a CPU ficou a
  4,4 pontos do `top` na mesma janela. A memória usa a definição documentada pela Apple para
  **Memory Used** (App Memory + Wired + Compressed) com os mesmos contadores do `vm_stat`. **Limite:**
  o valor exibido pelo Monitor de Atividade não pôde ser lido pela linha de comando e não foi
  comparado diretamente; o "used" do `top` (21 GB) usa outra definição, que inclui o cache de
  arquivos.
- **Armazenamento usado**: 386,2 GB contra 361,0 GB do `df`. A aplicação calcula `total - livre` no
  contêiner APFS (como no Linux); o `df` mostra só o volume de dados. Total e disponível coincidem.
- **Discos**: dos três drivers de bloco do IOKit, entram só os de interconector físico; o de
  `Virtual Interface` (imagem de disco montada) fica de fora.
- **Processos**: a árvore a partir do PID de `ha.pid` inclui os filhos, o CPU avança com trabalho e
  o horário de início permanece estável; um arquivo de PID de outro boot (`kern.bootsessionuuid`
  diferente), o PID `1`, negativo ou inexistente não atribuem processo algum.

## Automated on macOS

Todos executados em 2026-12-10, no Mac, sobre o commit `7e0abc9` (mais a cobertura do commit seguinte).

| Check | Result |
|---|---|
| `make fmt-check`, `make vet` | Aprovado |
| `make vet-portable` (`darwin`, `windows`) e `CGO_ENABLED=0 GOOS=darwin go vet` (como o CI do Linux) | Aprovado |
| `make lint` (`golangci-lint` 2.15.0, com `gosec`) | `0 issues` |
| `make test` (`-race`) | Aprovado, 0 *data races* |
| `make test-integration` com Lima `2.0.0` e `2.3.0` (Darwin arm64), com QEMU instalado e sem ele | Aprovado nos quatro casos |
| `make vuln` (`govulncheck`) | `No vulnerabilities found` |
| `make verify` (os anteriores e `make sonar`) | `exit=0`, `QUALITY GATE STATUS: PASSED` |

Cobertura de `make test`: `internal/ui` 96,3 %; `internal/inventory` 93,8 %; `internal/lima` 93,1 %;
`internal/applog` 90,9 %; `internal/buildinfo` 88,9 %; `internal/environment` 88,5 %;
`internal/singleinstance` 79,6 %; `internal/platform` 77,9 %; `cmd/lima-desktop` 10,6 %.

- **`internal/platform` abaixo de 80 %:** o que não é coberto são os lançadores que abririam janelas ou
  trocariam o processo (`launchTerminal`, `launchScreenSharing`, `RunTerminalRequest`, `execProgram`),
  verificados à mão de ponta a ponta (research R5 e R8), os caminhos de Linux que não executam no Mac
  (`remote-viewer`) e o modo bruto do terminal, que exige um pseudo-terminal. Não foi acrescentado teste
  só para elevar o número.

### SonarQube

Projeto `lima-desktop` criado na primeira análise do SonarQube local (26.10, Community). Medidas:
cobertura total **89,3 %**; **0** bugs, **0** vulnerabilidades, **0** *security hotspots*, **0**
*code smells*; duplicação **0,4 %**; classificações de confiabilidade, segurança e manutenibilidade
**A**; 18 880 linhas de código.

**Segunda análise** (2026-12-10, `HEAD` `4411c44`): o *quality gate* passou a avaliar condições:
cobertura do código novo **100 %** (mínimo 80 %), duplicação do código novo **0 %** (máximo 3 %) e **0**
violações novas; cobertura total **89,4 %**. **Limite:** na primeira análise o gate não avaliou nenhuma
condição (`"conditions": []`, sem período de código novo), e na segunda o "código novo" é só a diferença
desde a primeira análise (a correção do **Display**), e não a feature inteira. A regra de 80 % para todo o
código desta entrega foi atendida por outro caminho: a cobertura de cada pacote em `make test` (tabela
acima), com `internal/platform` em 77,9 % pelas razões ali explicadas.

## Automated on Linux AMD64

Contêiner `ubuntu:22.04` em `linux/amd64` (emulado no Mac pelo Docker Desktop), com as mesmas
dependências do `release.yml` (Go 1.27.5 e `golangci-lint` 2.15.0, ambos verificados por SHA-256),
sobre o `HEAD` `c1de2af` (as mudanças posteriores são só de documentação):

| Check | Result |
|---|---|
| `make fmt-check`, `make vet`, `make vet-portable` | Aprovado |
| `make lint` | `0 issues` (o apontamento do `revive` da T006 não ocorre mais) |
| `make test` (`-race`) | Aprovado; `internal/platform` 80,4 %, `internal/ui` 96,3 % |
| `make vuln` | Aprovado |
| `make test-integration` (Lima `2.0.0` e `2.3.0`) | Aprovado, em uma rodada anterior sobre `56069f9` |

- **`make test-integration` exige usuário comum:** o Lima se recusa a rodar como root
  (`panic: must not run as the root user`), então o contêiner usa o usuário `dev`, com `openssh-client`
  e fuso horário, que o runner do GitHub já tem. Duas rodadas anteriores falharam por esses artefatos do
  ambiente de teste, não pelo código.
- **Limite:** o ambiente é emulado e é um contêiner, não um Linux físico nem o runner do GitHub; o
  pipeline real só roda numa tag.

## Success Criteria

| Criterion | Status | Evidence |
|---|---|---|
| SC-001 (cenários do `quickstart.md`) | Atendido, por relato | O responsável executou o `quickstart.md` em 2026-12-10 e relatou que tudo funcionou, sem detalhar cenário a cenário. O log da aplicação confirma operações reais (parar, desproteger e excluir uma instância). O relato não foi acompanhado de capturas |
| SC-002 (mesmos passos do Linux) | Atendido, por relato | Idem |
| SC-003 (CPU e memória a até 10 pontos do Monitor de Atividade) | Parcial | CPU a 4,4 pontos do `top`; memória pela definição da Apple, ver T039; o Monitor de Atividade não foi lido diretamente |
| SC-004 (nenhum valor falso) | Atendido | Testes de UI e das leituras; leitura que falha vira `Not available`, nunca zero |
| SC-005 (gates em macOS e Linux, local e pipeline, 80 % no código novo) | **Parcial** | macOS local e Linux (contêiner): aprovados; SonarQube avaliou 100 % no código novo da segunda análise. **Não executado:** o job `validate-macos` no GitHub, que só roda numa tag |
| SC-006 (fechar o app mantém as VMs) | **Pendente** | O comportamento do Linux foi preservado, mas não foi verificado com uma VM ligada no Mac. Observação não relacionada: fechar a **janela** do `vz` encerra a VM (T028) |

## Pending

1. **Job `validate-macos` no GitHub:** só roda em uma tag; o primeiro run será o da release.
2. **Causa da diferença do `revive` entre macOS e Linux** (T006): reproduzida e delimitada (ver acima),
   mas o motivo dentro do linter não foi investigado; o código foi corrigido e passa nas duas plataformas.
3. **SC-006:** fechar a aplicação com uma VM ligada no Mac não foi verificado de forma isolada.
4. **Declarar o macOS "suportado"** (FR-017): a documentação diz que o macOS roda a partir do código-fonte
   e de um `.app` local; só deve passar a "suportado" depois do primeiro run do pipeline e da publicação
   do `.app`, que exige especificação própria (assinatura e notarização).

## Closure

Seção acrescentada em 2026-12-11 ([038](../038-docs-consistency-review/spec.md)), somente com a
evidência registrada em outras specs; nada foi executado de novo.

- **Job `validate-macos` no GitHub (Pending 1; parte "Não executado" do SC-005):** encerrado. O
  [pipeline da `v0.2.0`](https://github.com/danielsabatini/lima-desktop/actions/runs/48583607976)
  aprovou `make check` no Linux AMD64 e no macOS ARM64, com Lima `2.0.0` e `2.3.0`
  ([037 validation.md](../037-macos-dmg-release/validation.md) Baseline). O SonarQube não faz parte do
  `make check` do pipeline; o *quality gate* aprovado é o da execução local registrada acima.
- **Gates por alteração no código:** não há CI por push desde a remoção do `ci.yml` (commit
  `22df13e`); os gates em macOS rodam no `release.yml` e com `make verify` local (nota em
  [spec.md](spec.md) FR-014).
- **Assinatura e notarização (Pending 4):** a exigência de "assinatura e notarização" para publicar o
  aplicativo foi superada pela decisão da [037](../037-macos-dmg-release/spec.md) (Clarifications,
  2026-12-10) de publicar o `.dmg` com assinatura *ad-hoc*, sem Developer ID e sem notarização. O
  `.dmg` foi publicado na `v0.3.0`, e a documentação foi atualizada para a disponibilidade no macOS na
  T017 da [037](../037-macos-dmg-release/tasks.md).
- **Causa da diferença do `revive` (Pending 2):** continua não investigada; o código corrigido passa
  nas duas plataformas.
- **SC-006 (fechar o app mantém as VMs no Mac):** continua **Pendente**; não há evidência registrada
  de verificação com uma VM ligada no Mac.
