# Validation: macOS Support

**Date**: 2026-12-10 | **Branch**: `036-macos-support`

> Registro em andamento: cada seção é preenchida quando a tarefa correspondente é concluída.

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

