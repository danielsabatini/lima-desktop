# Contract: Host and Guest Metrics Collection

**Feature**: [spec.md](../spec.md) | **Research**: [research.md](../research.md)

## 1. Host Metrics Contract (`internal/platform`)

### Read-Only Sources (Linux AMD64)
1. **Logical CPUs**: `runtime.NumCPU()`.
2. **Host CPU Ticks**: leitura direta de `/proc/stat`.
   - Procura a primeira linha iniciada por `"cpu "`.
   - Exige ao menos 4 campos numéricos (`user`, `nice`, `system`, `idle`); aceita até os 8 primeiros campos (`iowait`, `irq`, `softirq`, `steal`). Campos `guest` (9º) e `guest_nice` (10º) **não** são somados novamente ao total porque o kernel Linux já os inclui em `user` e `nice`.
   - `Total = user + nice + system + idle + iowait + irq + softirq + steal`; `Idle = idle + iowait`.
3. **Host Memory**: leitura direta de `/proc/meminfo`.
   - Lê `MemTotal` e `MemAvailable` (em KiB, multiplicados por 1024).
   - Fallback quando `MemAvailable` não está presente: `MemFree + Buffers + Cached`.
   - Se `MemTotal == 0` ou a memória disponível não puder ser obtida, retorna `MemoryKnown = false`.
4. **Host Lima Storage**: `syscall.Statfs(dir, &stats)` sobre `env.LimaHome` (subindo para o pai existente mais próximo se `dir` ainda não existir, igual a `FreeSpace`).
   - Rejeita caminhos relativos (`!filepath.IsAbs(dir)` → `StorageKnown = false`).
   - `Total = stats.Blocks * uint64(stats.Bsize)`, `Used = (stats.Blocks - stats.Bfree) * uint64(stats.Bsize)`, `Available = stats.Bavail * uint64(stats.Bsize)`.
5. **Instance Host Disk Footprint**: `AllocatedDirSize(dir string) (uint64, bool)`.
   - Rejeita caminhos relativos (`!filepath.IsAbs(dir)` → `0, false`).
   - Percorre `dir` com `filepath.WalkDir`, considerando apenas arquivos regulares (`entry.Type().IsRegular()`, nunca seguindo symlinks).
   - Em plataformas Unix, usa `stat.Blocks * 512` (blocos reais alocados no sistema de arquivos) e deduplica hardlinks por `(stat.Dev, stat.Ino)`.
   - Em plataformas `!unix`, retorna `(0, false)`.

### Non-Linux Fallback (`//go:build !linux`)
- `ReadHostSample` retorna `LogicalCPUs = runtime.NumCPU()`, `CPUKnown = false`, `MemoryKnown = false`, `StorageKnown = false` — permitindo compilação e `go vet` multiplataforma (`darwin`, `windows`) sem apresentar zeros falsos.

---

## 2. Guest Metrics Contract (`internal/lima`)

### Command Invocation
- Função: `Client.GuestMetrics(ctx context.Context, name string) (GuestMetricsSample, error)`.
- Pré-condição obrigatória: `ValidateName(name) == nil` (nunca passa nome não validado ao `limactl`).
- Execução via interface oficial, sem shell interpolation de entrada do usuário, com argumentos explícitos e separados:
  ```text
  limactl shell --start=false --workdir=/ <name> sh -c <guestMetricsScript>
  ```
- Flags obrigatórias:
  - `--start=false`: proíbe iniciar uma instância desligada (`FR-008`, `FR-011`).
  - `--workdir=/`: evita depender de montagens de diretórios do host.
- Limite de saída (`StdoutLimit`): `64 KiB` (`65536` bytes).
- Timeout: respeita `ctx` (o coletor passa timeout explícito de `4s`, abaixo do intervalo de `5s`).

### Fixed Read-Only Guest Script (`guestMetricsScript`)
Constante literal imutável executada dentro do convidado Linux (compatível com Ubuntu, Debian, Fedora e Alpine/BusyBox):

```sh
printf '===STAT===\n'
grep '^cpu' /proc/stat 2>/dev/null || true
printf '===LOAD===\n'
cat /proc/loadavg 2>/dev/null || true
printf '===MEM===\n'
cat /proc/meminfo 2>/dev/null || true
printf '===UPTIME===\n'
cat /proc/uptime 2>/dev/null || true
printf '===KERNEL===\n'
cat /proc/sys/kernel/osrelease 2>/dev/null || true
printf '===ROOTFS===\n'
LC_ALL=C df -P -k / 2>/dev/null || true
```

### Parsing and Partial-Data Rules (`ParseGuestMetrics`)
- A saída é dividida pelos marcadores `===STAT===`, `===LOAD===`, `===MEM===`, `===UPTIME===`, `===KERNEL===`, `===ROOTFS===`.
- Cada seção é interpretada de forma independente:
  1. `STAT`: primeira linha `"cpu "` → `CPU` (`CPUKnown = true`); contagem de linhas iniciadas por `"cpu"` seguido de dígitos (`cpu0`, `cpu1`, ...) → `VCPUs` (`VCPUsKnown = true` quando contagem > 0).
  2. `LOAD`: 3 primeiros campos parseados como `float64` finitos e `>= 0` → `Load` (`LoadKnown = true`).
  3. `MEM`: `MemTotal` e `MemAvailable` (fallback `MemFree + Buffers + Cached`) → `MemoryKnown = true` quando `MemTotal > 0`; `SwapTotal` e `SwapFree` → `SwapKnown = true` quando ambos presentes (permitindo `SwapTotal == 0` como ausência confirmada de swap).
  4. `UPTIME`: 1º campo parseado como `float64` finito e `>= 0` → `UptimeSeconds` (`UptimeKnown = true`).
  5. `KERNEL`: primeira linha não vazia, sanitizada (somente caracteres imprimíveis, sem sequências ANSI/controle, máximo de 80 runas) e redigida com `Redactor` → `Kernel` (`KernelKnown = true` quando não vazia).
  6. `ROOTFS`: ignora cabeçalho; seleciona a linha cujo último campo seja exatamente `/` e que possua ao menos 6 campos; lê colunas `1024-blocks`, `Used` e `Available` (multiplicando por 1024) → `RootStorage` (`RootStorageKnown = true` quando `Total > 0`). Qualquer montagem que não seja `/` é ignorada.
- Se ao menos uma seção for válida, retorna `(sample, nil)` (coleta parcial bem-sucedida, deixando apenas os campos ausentes como `*Known = false`).
- Se nenhuma seção for válida, retorna erro estruturado `unreadableOutput`.

### Security and Error Redaction
- Todo erro de execução passa por `Client.cause` com redação de caminhos pessoais (`~`) e `LIMA_HOME`.
- Nenhum campo vindo do guest é exibido sem validação/sanitização prévia.

### Contract Tests
- Fixtures anonimizadas em `internal/lima/testdata/guest/` cobrindo:
  - saída completa de convidado Linux (Debian/Ubuntu e formato BusyBox/Alpine);
  - convidado sem swap (`SwapTotal: 0 kB`);
  - saída parcial (ex.: `ROOTFS` ausente ou `LOAD` ausente);
  - saída corrompida ou vazia (deve retornar erro);
  - tentativa de injeção de caracteres de controle / escapes ANSI em `KERNEL`.
- Testes de integração (`-tags integration`) nos binários do Lima `2.0.0` e `2.3.0` validando que `GuestMetrics` com `--start=false` nunca inicia uma instância desligada e valida nomes antes da execução.
