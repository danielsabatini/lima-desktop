# Contract: Extended Guest Activity Collection and History Rules

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

## 1. Extended Single-Command Guest Script (`internal/lima/guest_metrics.go`)

A coleta do convidado Linux permanece em **uma única chamada** `limactl shell --start=false --workdir=/ <name> sh -c <guestMetricsScript>`, sem interpolação de entrada do usuário, com limite de saída ampliado para `128 KiB` (`131072` bytes).

Seções adicionadas ao final do script existente da `022`:

```sh
printf '===BLOCK===\n'
ls -1 /sys/block 2>/dev/null || true
printf '===DISKSTATS===\n'
cat /proc/diskstats 2>/dev/null || true
printf '===NETDEV===\n'
cat /proc/net/dev 2>/dev/null || true
```

## 2. Parsing and Deduplication Contracts

### A) Per-vCPU Counters (`===STAT===`)
- Além da linha agregada `cpu `, cada linha `cpu<N>` (onde `<N>` é inteiro não negativo `0..1023`) tem os 8 primeiros campos parseados via `parseCPUFields`.
- Resultado armazenado ordenado por índice `<N>` em `GuestMetricsSample.PerCPU` (`PerCPUKnown = true` quando ao menos 1 vCPU válida for lida).

### B) Storage Activity (`===BLOCK===` + `===DISKSTATS===`)
- **Conjunto de dispositivos inteiros elegíveis**:
  - Se `===BLOCK===` estiver presente e não vazio: usa os nomes listados em `/sys/block`.
  - Fallback quando `===BLOCK===` estiver vazio/ausente: aceita nomes de disco inteiro que casem `^(vd|sd|hd|xvd)[a-z]+$|^nvme[0-9]+n[0-9]+$|^mmcblk[0-9]+$`.
  - **Exclusões obrigatórias** (evitando dispositivos virtuais sem I/O real e dupla contagem com dispositivos empilhados): prefixos `loop`, `ram`, `zram`, `sr`, `fd`, `dm-`, `md`.
- **Colunas de `/proc/diskstats`** (mínimo 10 campos):
  - `fields[2]`: nome do dispositivo (validado sem caracteres de controle/ANSI).
  - `fields[5]`: setores lidos → `ReadBytes = sectorsRead * 512`.
  - `fields[9]`: setores escritos → `WriteBytes = sectorsWritten * 512`.
- Partições (como `vda1`, `sda2`, `nvme0n1p1`) não constam em `/sys/block` e são sempre excluídas (`FR-002`).

### C) Network Activity (`===NETDEV===`)
- Ignora as duas linhas de cabeçalho (`Inter-|` e `face |`).
- Separa cada linha pelo primeiro `:` (`strings.Cut(line, ":")`), tratando contadores colados ao `:` sem espaço.
- Nome da interface = `strings.TrimSpace(left)` (validado sem controle/ANSI).
- **Regra documentada de exclusão de interfaces (`FR-004`)**:
  - Exclui exatamente `lo` (loopback).
  - Exclui interfaces virtuais, bridges e interfaces de containers com prefixos: `veth`, `docker`, `br-`, `virbr`, `cni`, `podman`, `flannel`, `cali`, `kube`, `nerdctl`, `cilium`, `lxcbr`, `incusbr`, `dummy`, `tunl`, `sit`, `ip6tnl`, `gre`.
- **Colunas após `:`** (mínimo 9 campos):
  - `fields[0]`: `RXBytes`.
  - `fields[8]`: `TXBytes`.
- Se nenhuma interface elegível existir no convidado, `NetIOKnown = false` (`Not available`).

## 3. Rate Calculation, Dynamic Transitions and Gap Contract (`internal/inventory`)

- **Intervalo máximo sem lacuna**: `maxGap = max(30*time.Second, 3*collectionInterval)`.
- **Disco (Read/Write em bytes/s)**:
  - Requer baseline anterior válida (`gap > 0 && gap <= maxGap && !rebooted`).
  - Se o conjunto de dispositivos elegíveis mudou OU algum dispositivo teve `curr.ReadBytes < prev.ReadBytes` ou `curr.WriteBytes < prev.WriteBytes`: `StorageIO.Known = false`, registra `AppendGap` em `ChartGuestStorageIO` e substitui a baseline.
  - Caso contrário: soma `deltaRead` e `deltaWrite` de todos os dispositivos elegíveis e divide por `gap.Seconds()`.
- **Rede (RX/TX em bits/s + acumulados em bytes)**:
  - `TotalRXBytes` / `TotalTXBytes` (soma das interfaces elegíveis atuais) estão disponíveis desde a 1ª amostra válida (`TotalsKnown = true`).
  - Taxas `RXBitsPerSec` / `TXBitsPerSec` requerem baseline anterior válida (`gap > 0 && gap <= maxGap && !rebooted`) e o **mesmo conjunto de interfaces elegíveis** sem diminuição de contador em nenhuma interface; caso contrário `RatesKnown = false`, registra `AppendGap` em `ChartGuestNetworkIO` e substitui a baseline.
  - Conversão: `bitsPerSec = float64(deltaBytes) * 8 / gap.Seconds()`.
- **Per-vCPU (%)**:
  - Requer baseline anterior com mesmo comprimento e índices correspondentes; se algum índice reiniciou contador ou houve reboot/salto, marca o respectivo `PerVCPUUsage.Percent.Known = false`.

## 4. Contract Tests
- Estender `internal/lima/testdata/guest/metrics-debian.txt` e `metrics-alpine-noswap.txt` (ou adicionar fixtures dedicadas) com seções reais anonimizadas de `===BLOCK===`, `===DISKSTATS===` (incluindo disco + partições + `loop0`) e `===NETDEV===` (incluindo `lo`, `eth0`, `docker0`, `veth*`, `br-*` e contador colado em `:`).
- Manter compatibilidade com a `022` (fixtures sem as novas seções continuam válidas com coleta parcial).
