# Research: Host Disk and Network I/O Activity

Verificações realizadas em 2026-12-04 no Linux AMD64 de desenvolvimento (`/proc/diskstats`, `/proc/net/dev`, `/sys/block`, `/sys/class/net`) e no código vigente na `dev` (`internal/platform/host_metrics*.go`, `internal/lima/guest_metrics.go`, `internal/inventory/monitoring.go`, `internal/inventory/monitoring_activity.go`).

## R1. Counter Sources

- **Decision**: Ler `/proc/diskstats` (campo 3 = nome; campos 6 e 10 = setores lidos e escritos, sempre de 512 bytes) e `/proc/net/dev` (após `:`, coluna 0 = `rx_bytes` e coluna 8 = `tx_bytes`), os mesmos formatos já usados para o convidado na `023` (R1).
- **Rationale**: ABI estável do kernel, leitura sem privilégios, sem comandos externos e sem dependências.
- **Alternatives considered**: `iostat`/`ip -s link` (rejeitados: pacotes externos e saída variável); netlink (rejeitado: mais código sem ganho para totais).

## R2. Physical Device Selection

- **Decision**: Um disco entra na soma quando aparece em `/sys/block` (somente discos inteiros, nunca partições), possui o link `device` e não tem prefixo de dispositivo virtual ou empilhado (`loop`, `ram`, `zram`, `sr`, `fd`, `nbd`, `dm-`, `md`). Uma interface entra quando possui `/sys/class/net/<name>/device` e não está na lista de exclusão do convidado (`023` R2) acrescida de `tap`, `vnet`, `tun`, `wg` e `br`.
- **Rationale**: Dispositivos virtuais (loop, zram, device-mapper, bridges, veth, tun, wg) ficam em `/sys/devices/virtual` e não têm o link `device`; o teste foi confirmado na máquina de desenvolvimento, onde só `nvme0n1` e `enp4s0` o possuem entre `loop0`–`loop7`, `zram0`, `docker0`, `br-*`, `veth*` e `virbr0`. A lista de nomes cobre exceções, como `sr0` (unidade óptica física sem relevância para I/O de VMs).
- **Alternatives considered**: Somente lista de nomes (rejeitado: nomes de interfaces físicas variam, como `enp*`, `eno*`, `wlp*`, `eth*`); somente o disco do diretório do Lima (rejeitado pelo responsável na Clarification).

## R3. Rate Calculation Reuse

- **Decision**: Reusar `inventory.ComputeStorageActivity` e `inventory.ComputeNetworkActivity`, com contadores por dispositivo e base própria do host (`hostPrevDisk`, `hostPrevNet`, `hostPrevIOAt`), descartada ao desabilitar o monitoramento do host.
- **Rationale**: As funções já tratam reinício de contador, mudança do conjunto de dispositivos, intervalo inválido e intervalo acima de `MaxGapForInterval`, retornando taxa desconhecida (lacuna) em vez de valor negativo.
- **Alternatives considered**: Somar os contadores antes do cálculo (rejeitado: um dispositivo removido produziria queda do total e taxa negativa).

## R4. No Charts

- **Decision**: Sem histórico nem gráficos para as taxas do host. A UI também remove os gráficos da `023`/`024` (`chartDialog`, `timeSeriesChart`, `metricTrigger`) e o campo **History retention**; o domínio mantém o histórico existente até uma limpeza dedicada.
- **Rationale**: Decisão do responsável (Clarifications): cartões exatamente como as imagens, apenas com barras de uso. Remover a UI primeiro elimina a superfície visível com baixo risco; a limpeza do domínio toca a `022`–`024` e fica isolada.

## R5. Platform Support

- **Decision**: `HostSample.IOSupported` verdadeiro somente no Linux; a UI oculta a grade quando falso. Em Linux com fontes ilegíveis, a grade aparece com `Not available`.
- **Rationale**: Mesma estratégia `*_linux.go`/`*_other.go` da coleta do host da `022`; mantém compilação em `darwin` e `windows`.
