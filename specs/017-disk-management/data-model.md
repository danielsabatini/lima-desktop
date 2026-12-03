# Data Model: Disk Management

**Feature**: [spec.md](spec.md)

Estende `Instance`, `EditRequest`, `Action`, `Request` e `Operation` em memória. O Lima permanece
como única fonte da verdade (SSOT).

## Disk (new, `internal/lima`)

Representa uma linha decodificada de `limactl disk list --json`.

| Field | Type | Description | Rule |
|---|---|---|---|
| `Name` | `string` | Identificador do disco | Obrigatório no JSON; validar com `ValidateName` antes de qualquer comando |
| `Size` | `int64` | Tamanho virtual em bytes | `>= 0` |
| `Format` | `string` | Formato real reportado pelo Lima (`qcow2`, `raw`, etc.) | Exibido como informado |
| `Dir` | `string` | Diretório do disco no host | Redigido com `lima.Redactor` (`~`) |
| `Instance` | `string` | Instância que trava o disco (`in_use_by`), ou `""` | `!= ""` indica disco travado |
| `InstanceDir` | `string` | Diretório da instância que trava o disco, ou `""` | Redigido com `lima.Redactor` (`~`) |
| `MountPoint` | `string` | Ponto de montagem padrão informado pelo Lima (ex.: `/mnt/lima-<name>`) | — |

## AdditionalDisk (new, `internal/lima`)

Representa uma entrada decodificada de `config.additionalDisks` em `limactl list --json`.

| Field | Type | Description | Rule |
|---|---|---|---|
| `Name` | `string` | Nome do disco referenciado | Obrigatório quando presente |
| `MountPoint` | `string` | Ponto de montagem customizado, se configurado no YAML | Quando vazio, o padrão exibido é `/mnt/lima-<Name>` |

Extensão em `lima.Instance`:

| Field | Type | Description |
|---|---|---|
| `AdditionalDisks` | `[]AdditionalDisk` | Discos adicionais configurados na instância |
| `AdditionalDisksKnown` | `bool` | `true` quando `config` foi reportado (mesma regra de `MountsKnown`) |

## DiskAction & DiskRequest (new, `internal/lima`)

Ações novas em `lima.Action` (reutilizando `ActionCreate` e `ActionDelete` para manter a coluna
`Action` curta quando `Type == Disk`):

- `ActionCreate` (`"Create"`), `ActionDelete` (`"Delete"`), `ActionDiskResize` (`"Resize"`),
  `ActionDiskUnlock` (`"Unlock"`).

| Field | Type | Description | Rule |
|---|---|---|---|
| `DiskRequest.Action` | `Action` | `ActionCreate`, `ActionDiskResize`, `ActionDelete` ou `ActionDiskUnlock` | Outra ação é recusada |
| `DiskRequest.Name` | `string` | Nome do disco | MUST satisfazer `lima.ValidateName` |
| `DiskRequest.SizeGiB` | `int` | Tamanho em GiB inteiros | Obrigatório em `Create` e `Resize`: `MinimumDiskSizeGiB` (`1`; o mínimo de instâncias, `MinimumDiskGiB`, não se aplica) `<= SizeGiB <= MaximumDiskGiB`; omitido (`0`) em `Delete` e `Unlock` |

## EditRequest (extension, `internal/lima`)

| Field | Type | Description | Rule |
|---|---|---|---|
| `AttachDisks` | `[]string` | Discos a anexar em `.additionalDisks` | Cada nome MUST satisfazer `lima.ValidateName`, sem duplicatas nem interseção com `DetachDisks` |
| `DetachDisks` | `[]string` | Discos a remover de `.additionalDisks` | Cada nome MUST satisfazer `lima.ValidateName`, sem duplicatas |

`EditRequest.validate()` passa a considerar alterações em `AttachDisks` ou `DetachDisks` como
mudança válida mesmo que nome, CPUs, memória, disco raiz, mounts e display não mudem.

## TargetType, Request & Operation (extension, `internal/inventory`)

```go
type TargetType string

const (
    TargetInstance TargetType = "Instance"
    TargetDisk     TargetType = "Disk"
)
```

| Field | Type | Description | Rule |
|---|---|---|---|
| `Request.TargetType` | `TargetType` | Alvo da operação (`TargetInstance` quando vazio) | Isola concorrência por `(TargetType, Name)` |
| `Request.Disks` | `DiskListFunc` | `func(context.Context) ([]lima.Disk, error)` | Obrigatório para operações de disco; opcional em `Edit` (revalidação de `AttachDisks`) |
| `Request.DiskSizeGiB` | `int` | Novo tamanho esperado em GiB para `Create` / `Resize` de disco | Usado na revalidação (`Resize`) e confirmação |
| `Operation.TargetType` | `TargetType` | Exibido na coluna `Type` da **Activity** e no log | `TargetInstance` ou `TargetDisk` |

### Pure Rules (`internal/inventory/disks.go`)

1. **ReferencingInstances(diskName, instances)**: retorna os nomes ordenados das instâncias que
   contêm `diskName` em `AdditionalDisks`.
2. **MinimumDiskResizeGiB(sizeBytes)**: menor inteiro em GiB estritamente maior que `sizeBytes`:
   - `sizeBytes <= 0` → `1`;
   - múltiplo exato de `1 GiB` (`sizeBytes % (1<<30) == 0`) → `(sizeBytes >> 30) + 1`;
   - fracionário (ex.: `512 MiB` ou `1.5 GiB`) → `wholeGiBRoundedUp(sizeBytes)` (`1` ou `2`).
3. **CheckDiskAction(env, disk, instances, instancesKnown, diskActive, instanceActive, action)**:
   - Pré-condições comuns: `env.Readiness == environment.Ready`, `lima.ValidateName(disk.Name) == nil`,
     `!diskActive`.
   - `ActionDiskResize`: exige `disk.Instance == ""` e `MinimumDiskResizeGiB(disk.Size) <= MaximumDiskGiB`.
   - `ActionDelete`: exige `disk.Instance == ""`, `instancesKnown == true` e
     `len(ReferencingInstances(disk.Name, instances)) == 0`.
   - `ActionDiskUnlock`: exige `disk.Instance != ""`, `instancesKnown == true`, `!instanceActive(disk.Instance)`
     e que a instância `disk.Instance` não exista em `instances` ou esteja `Stopped` / `Broken`.
4. **Revalidation & Confirmation (`Tracker`)**:
   - `Create`: revalida disco ausente em nova `DiskListFunc`; confirma disco presente.
   - `Resize`: revalida disco presente, `Instance == ""`, e `Size < int64(DiskSizeGiB)<<30`; confirma
     `observed.Size >= int64(DiskSizeGiB)<<30`.
   - `Delete`: revalida nova `DiskListFunc` **e** nova `ListFunc` (instâncias), exigindo disco
     presente, `Instance == ""`, e nenhuma instância referenciando; confirma disco ausente.
   - `Unlock`: revalida nova `DiskListFunc` **e** nova `ListFunc` (instâncias), exigindo disco
     presente, `Instance != ""`, e instância ausente/`Stopped`/`Broken` e sem operação ativa; confirma
     `observed.Instance == ""`.
   - Falha de qualquer listagem na revalidação descarta a operação (`StateDiscarded`).
   - Falha na confirmação após a janela de 10 s encerra como `StateUnconfirmed`.

## Disk Manager Dialog State (UI)

- Estado da listagem: `Loading` → `Listed` (`[]lima.Disk`, vazio ou populado) ou `Failed` (erro
  estruturado + **Try again**).
- Modo do painel direito: `Details` (disco selecionado ou estado vazio) | `CreateForm` | `ResizeForm`.
- Confirmações em overlay único: `Delete` (digitação exata do nome) | `Unlock` (confirmação simples).
- Fechamento automático ao confirmar qualquer operação mutável ou quando o ambiente é redescoberto.
