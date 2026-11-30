# Data Model: Instance Manager

**Feature**: [spec.md](spec.md) | **Research**: [research.md](research.md) | **Date**: 2026-11-29

Este documento descreve as entidades conceituais da [spec.md](spec.md) com os atributos, as regras
de validação e as transições de estado necessárias ao planejamento. Não há persistência: toda
entidade sobre instâncias é reconstruída a partir do Lima (FR-049). Nomes de entidades e de campos
usam inglês; a forma exata dos tipos Go é decidida na implementação.

## Environment

O host e sua instalação do Lima, obtidos por descoberta (FR-001–FR-011).

| Field | Description | Source |
|---|---|---|
| `HostOS` | Sistema operacional do host | `info.hostOS`; sem Lima, o runtime do Go |
| `HostArch` | Arquitetura do host | `info.hostArch`; sem Lima, o runtime do Go, com os nomes usados pelo Lima |
| `LimaVersion` | Versão instalada do Lima | `info.version` |
| `LimaHome` | Diretório de dados do Lima em uso | `info.limaHome` |
| `VMTypes` | Drivers de virtualização disponíveis | `info.vmTypes` |
| `Readiness` | `Ready`, `LimaMissing`, `LimaInaccessible`, `LimaIncompatible`, `PrerequisiteMissing` | Derivado |
| `Prerequisites` | Lista de `Prerequisite` | Derivado |

**Rules**:

- `Readiness = Ready` somente se o Lima estiver acessível, com `LimaVersion ≥ 2.0.0`, e todos os
  pré-requisitos obrigatórios estiverem presentes (R4, R10).
- Ações de ciclo de vida só existem quando `Readiness = Ready` (FR-011).

## Prerequisite

| Field | Description |
|---|---|
| `Name` | `lima` ou o driver padrão do host (no Linux, `qemu`) |
| `Required` | Se a ausência impede `Readiness = Ready` |
| `Status` | `Present`, `Missing`, `Inaccessible`, `Incompatible`, `BelowRecommended` |
| `Problem` | Explicação de um `Status` diferente de `Present`, em inglês |
| `DetectedVersion` | Versão detectada, quando disponível |
| `Guidance` | `InstallationGuidance` associada, quando `Status ≠ Present` |

**Rules**: `BelowRecommended` (QEMU < 6.2.0) gera aviso e não altera `Readiness` (FR-006).

## InstallationGuidance

| Field | Description |
|---|---|
| `Summary` | Texto curto, em inglês, do que fazer (FR-056) |
| `Commands` | Zero ou mais comandos sugeridos, copiáveis (FR-008) |
| `DocumentationURL` | Link para a documentação oficial (FR-007) |

**Rules**: O conteúdo vem exclusivamente das fontes oficiais listadas em R16. Quando a
distribuição não é identificada, `Commands` fica vazio e só o link é exibido.

## Observation

Resultado de uma execução de `limactl list --json` (R6).

| Field | Description |
|---|---|
| `Sequence` | Número crescente atribuído quando a listagem é iniciada |
| `StartedAt` | Momento de início |
| `Outcome` | `Succeeded` ou `Failed` |
| `Instances` | Instâncias reportadas, quando `Outcome = Succeeded` |
| `Error` | Erro estruturado, quando `Outcome = Failed` |

**Rules**:

- Uma `Observation` só é aplicada se `Sequence` for maior que a da última aplicada; caso contrário,
  é descartada (princípio V).
- Presença de uma instância: `Present` (reportada pela última observação bem-sucedida aplicada),
  `Absent` (não reportada por uma observação bem-sucedida) ou `Unknown` (última observação falhou).
- Uma observação com falha MUST NOT tornar instâncias `Absent`; o inventário anterior é mantido e
  marcado como desatualizado (FR-020).
- Recuperação: na próxima observação bem-sucedida, cada instância volta a `Present` ou passa a
  `Absent`. Se a instância selecionada ficar `Absent`, aplica-se o FR-045. Operações em andamento
  não são afetadas pela falha de observação; sua confirmação aguarda uma observação válida (R12).
- Sem observação bem-sucedida nos últimos 10 segundos, o inventário é exibido como "Outdated"
  (R6).

## Instance

Uma máquina virtual reportada por `limactl list --json` (contrato em
[contracts/limactl.md](contracts/limactl.md)).

| Field | Description | Availability |
|---|---|---|
| `Name` | Identificador único no `LimaHome` | Sempre; validado (R9) |
| `Status` | `ObservedState` | Sempre; vazio = `Unknown` |
| `Dir` | Diretório da instância | Opcional |
| `VMType` | Driver de virtualização | Opcional |
| `Arch` | Arquitetura do sistema convidado | Opcional |
| `OS` | Tipo do sistema operacional convidado (`config.os`) | Opcional |
| `Resources` | `AllocatedResources` | Opcional por campo |
| `Protected` | Protegida contra exclusão | Sempre presente desde o Lima 2.0.0 |
| `MinimumLimaVersion` | Versão mínima exigida pela instância | Opcional (`config.minimumLimaVersion`) |
| `Message` | Mensagem informativa do Lima | Opcional |
| `Errors` | Erros reportados pelo Lima | Opcional |

**Rules**:

- Identidade: `Name`. Uma instância com nome que não passe na validação de R9 é exibida como
  anômala e sem ações (princípio I).
- `Incompatible = MinimumLimaVersion > Environment.LimaVersion` (FR-019); `MinimumLimaVersion`
  inválido também torna a instância incompatível (R4).
- `Errors` não vazio gera alerta na instância, sem alterar a disponibilidade de ações.
- Nenhum outro campo da saída do Lima é decodificado (R5, FR-037).

## GuestOS

Distribuição e versão informadas pelo sistema convidado (R25). É informação em memória, nunca
persistida.

| Field | Description |
|---|---|
| `InstanceName` | Instância |
| `Name` | Texto sanitizado, até 80 caracteres |
| `NextAttempt` | Momento a partir do qual uma consulta que falhou pode ser repetida |

**Rules**: consultar apenas instâncias `Running`, com `OS = Linux`, nome válido, compatíveis e sem
operação ativa; descartar quando a instância deixa `Running`, desaparece ou recebe uma operação;
repetir após falha somente depois de 10 s.

## ObservedState

Valores reportados pelo Lima (R7), mapeados para exibição:

| Lima status | ObservedState | Display |
|---|---|---|
| `Running` | `Running` | Running |
| `Stopped` | `Stopped` | Stopped |
| `Broken` | `Broken` | Broken (anômalo) |
| `Installing` | `Installing` | Installing |
| `Uninitialized` | `Uninitialized` | Uninitialized (anômalo) |
| `""` ou outro valor | `Unknown` | Unknown (anômalo) |

## AllocatedResources

| Field | Unit | Rule |
|---|---|---|
| `CPUs` | núcleos | Ausente → indisponível; nunca exibido como zero (FR-015) |
| `Memory` | bytes, exibido em GiB | Idem |
| `Disk` | bytes, exibido em GiB | Idem |

Rótulo obrigatório "Allocated" na interface (FR-036).

## Operation

Estado transitório da aplicação, nunca fonte da verdade (FR-029).

| Field | Description |
|---|---|
| `Kind` | `Start`, `Stop`, `Restart`, `Delete` |
| `InstanceName` | Instância alvo |
| `StartedAt` | Momento de início |
| `Elapsed` | Tempo decorrido, atualizado na interface |
| `SlowThreshold` | 3 min (`Start`, `Restart`) ou 1 min (`Stop`, `Delete`) (R12) |
| `State` | Ver transições abaixo |
| `Result` | `OperationResult`, quando concluída |

**Rules**:

- No máximo uma `Operation` em `Requested`, `Running` ou `Confirming` por `InstanceName` (FR-027).
- `Running` e `Confirming` contam como "operação em andamento" para o aviso de encerramento
  (FR-048) e para o indicador de operações da interface.
- Operações sobre instâncias diferentes podem coexistir (FR-028).

**State transitions**:

```text
Requested ──(confirmation dialog accepted, action revalidated)──▶ Running
Requested ──(dialog cancelled or action no longer valid)───────▶ Discarded
Running   ──(limactl exit code ≠ 0)─────────────────────────────▶ Failed
Running   ──(limactl exit code = 0)─────────────────────────────▶ Confirming
Confirming ──(observation started after exit matches, ≤ 10 s)──▶ Succeeded
Confirming ──(observed state differs after 10 s)────────────────▶ Unconfirmed
```

Estados finais: `Discarded`, `Failed`, `Succeeded`, `Unconfirmed`. Em todos eles o estado exibido da
instância é o `ObservedState` mais recente (FR-030).

| Kind | Expected observed state |
|---|---|
| `Start` | `Running` |
| `Stop` | `Stopped` |
| `Restart` | `Running` |
| `Delete` | Instância ausente da listagem |

## OperationResult

| Field | Description |
|---|---|
| `Outcome` | `Succeeded`, `Failed`, `Unconfirmed` |
| `Context` | Ação e instância afetadas |
| `Cause` | Causa conhecida, quando identificada |
| `Retryable` | Se uma nova tentativa pode ter resultado diferente |
| `Message` | Texto para o usuário, em inglês |
| `SuggestedAction` | Opcional (FR-041) |
| `Diagnostic` | Opcional |

O mesmo formato estruturado (contexto, causa, possibilidade de nova tentativa e ação recomendada)
é usado nos erros de descoberta do ambiente e de observação (princípio V).

## Diagnostic

| Field | Description |
|---|---|
| `ExitCode` | Código de saída do `limactl` |
| `Messages` | Mensagens `warning`, `error` e `fatal` do stderr JSON, com redação (R11), até 50 linhas |
| `InstanceErrors` | `errors` e `message` da listagem, com redação |

## Action availability

Regra única usada pela interface (FR-025, FR-055), implementada como função pura e determinística,
sem I/O, que recebe ambiente, instância e operação ativa e devolve a disponibilidade e o motivo
(princípio V); é testada por tabela. Uma ação fica **disponível** somente se todas
as condições da coluna forem verdadeiras; caso contrário, fica desabilitada com o motivo indicado.

| Condition | Start | Stop | Restart | Delete |
|---|---|---|---|---|
| `Environment.Readiness = Ready` | ✓ | ✓ | ✓ | ✓ |
| Sem `Operation` ativa na instância | ✓ | ✓ | ✓ | ✓ |
| Instância compatível (`Incompatible = false`) e nome válido | ✓ | ✓ | ✓ | ✓ |
| `ObservedState` | `Stopped` ou `Broken` | `Running` | `Running` | `Stopped` |
| `Protected = false` | — | — | — | ✓ |

| Disabled reason | Display text |
|---|---|
| Ambiente não pronto | "Lima is not ready" |
| Operação ativa | "Another operation is in progress for this instance" |
| Nome inválido | "The instance name is not valid" |
| Incompatível | "Requires Lima <versão> or later" |
| Estado não elegível | "Not available while the instance is <estado>" |
| Protegida | "Instance is protected against deletion. Use Unprotect first" ([004](../004-instance-creation/contracts/ui.md)) |

Antes de executar, a mesma regra é reavaliada contra uma listagem nova (FR-026, R8).
