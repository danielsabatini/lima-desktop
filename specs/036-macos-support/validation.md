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

**Conclusion**: o apontamento não é uma regressão de código nem específico do macOS: aparece no
commit que introduziu a função. A diferença está entre o ambiente em que ele foi reproduzido e o
ambiente das validações anteriores (Linux AMD64 e o runner do pipeline).

**Not determined**: a causa dessa diferença não foi identificada. O `gh` não está autenticado neste
computador, então não foi possível consultar o histórico do pipeline. Hipóteses não verificadas:
diferença entre o binário oficial da release e o instalado com `go install`; versão diferente do
`golangci-lint` usada nas validações locais anteriores (o `CONTRIBUTING.md` aceita "ou compatível").

**Follow-up**: na máquina Linux, executar `golangci-lint version` e `make lint` na `v0.1.0` e
comparar; registrar o resultado aqui. Enquanto isso, o `make lint` aprovado nesta entrega vale para
o código corrigido (função não exportada).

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

**Limite:** o *quality gate* devolveu `"conditions": []`, isto é, **nenhuma condição foi avaliada**.
Esta é a primeira análise do projeto nesta instância, que ainda não tem período de código novo; portanto
a regra de cobertura de no mínimo 80 % no **código novo** (Princípio VI) não foi medida. O status
`PASSED` é real, mas não prova essa regra. A próxima análise, depois de um commit novo, a avaliará.

## Success Criteria

| Criterion | Status | Evidence |
|---|---|---|
| SC-001 (cenários do `quickstart.md`) | Atendido, por relato | O responsável executou o `quickstart.md` em 2026-12-10 e relatou que tudo funcionou, sem detalhar cenário a cenário. O log da aplicação confirma operações reais (parar, desproteger e excluir uma instância). O relato não foi acompanhado de capturas |
| SC-002 (mesmos passos do Linux) | Atendido, por relato | Idem |
| SC-003 (CPU e memória a até 10 pontos do Monitor de Atividade) | Parcial | CPU a 4,4 pontos do `top`; memória pela definição da Apple, ver T039; o Monitor de Atividade não foi lido diretamente |
| SC-004 (nenhum valor falso) | Atendido | Testes de UI e das leituras; leitura que falha vira `Not available`, nunca zero |
| SC-005 (gates em macOS e Linux, local e pipeline, 80 % no código novo) | **Parcial** | macOS local: aprovado. **Não executados:** `make check` no Linux AMD64, o job `validate-macos` no GitHub e a medição de código novo |
| SC-006 (fechar o app mantém as VMs) | **Pendente** | O comportamento do Linux foi preservado, mas não foi verificado com uma VM ligada no Mac |

## Pending

1. **T028 (observado, com limite):** fechar a janela nativa de uma instância `vz` **encerra a VM**.
   Em 2026-12-10, em uma VM real (`t028`, `vz`, Alpine), o responsável fechou a VM sem querer; o
   hostagent registrou `"exiting":true` às 12:04:00 e a VM passou a `Stopped`, sem **Stop** da
   aplicação no log. Isso é coerente com o código do Lima, que roda a janela na thread principal do
   hostagent (research R7). Limite: foi um acidente, e não um teste planejado, então não se verificou
   se o desligamento é limpo para o convidado. A VM reiniciou normalmente com `limactl start`.
2. **T046:** `make check` no Linux AMD64 (FR-018), execução completa do `quickstart.md` pelo
   responsável e o primeiro run do job `validate-macos` em uma tag.
3. **Causa do lint na `v0.1.0`** (T006), a conferir na máquina Linux.
4. **Declarar o macOS suportado** (FR-017): a documentação diz "em validação" de propósito, e só deve
   mudar depois dos itens acima.

