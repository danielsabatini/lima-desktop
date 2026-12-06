# Implementation Plan: Disk Management

**Branch**: `017-disk-management` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

## Summary

Adicionar o botão **Disks** na barra superior (antes de **Refresh**) abrindo um diálogo modal
mestre-detalhe para gerenciar discos do Lima (`limactl disk`: listar, criar, redimensionar, excluir
e destravar trava órfã) com formulários inline no painel direito e acompanhamento na **Activity**;
estender o diálogo **Edit** de instâncias desligadas para anexar e desanexar discos adicionais via
`limactl edit`/`rename --set` preservando opções existentes no YAML; exibir discos configurados em
**Instance information**; e evoluir a área **Activity** para as colunas
`Time | Type | Name | Action | Status | Duration` com isolamento de concorrência por `(Type, Name)`.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum; Lima (`limactl`) permanece como única fonte da verdade (SSOT)
- **Testing**: `go test -race`, testes de contrato com saídas reais anonimizadas do Lima 2.0.0 e
  2.3.0, testes de integração no Lima 2.0.0 e 2.3.0, testes de UI em `800 × 600` e `1024 × 768`
  (claro e escuro), `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne validados com `go vet` para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Constraints**: leitura de discos sob demanda; nunca usar `--force` na exclusão; bloquear `Resize`
  em disco travado; bloquear `Delete` em disco travado ou referenciado por qualquer instância;
  liberar `Unlock` apenas para trava órfã; preservar campos avançados de `additionalDisks`

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Argumentos separados com `--`, sem shell; validação com `ValidateName`; redação de caminhos; sem `--force`; confirmações destrutivas; fail-safe em falhas de observação | Conforme | Conforme | R1, R2, R4, R5, R6 |
| II — Simplicity & Additive Evolution | Sem dependências novas; sem novos pacotes; reutiliza `Tracker`, `EditRequest`, `ValidateName`, padrão modal de `Settings` e confirmações de `Snapshots`/`Delete`; `import` fora deste incremento | Conforme | Conforme | R7, R8, R9 |
| III — Idiomatic Go | Go idiomático, nomes em inglês, erros explícitos, funções puras e arquivos coesos por responsabilidade | Conforme | Conforme | Project Structure |
| IV — Native Lima Integration | Somente `limactl disk` e `limactl edit`/`rename --set`; preservação de `additionalDisks` avançados; formato real lido do Lima (SSOT) | Conforme | Conforme | R1, R3, R7 |
| V — Operational Robustness & Resilience | Listagem sob demanda fora da UI; distinção presente/ausente/desconhecido; revalidação antes e confirmação por nova listagem depois; isolamento por `(TargetType, Name)` | Conforme | Conforme | R4, R5, R6, R9; data-model.md |
| VI — Quality & Testability | Testes escritos antes do código; cobertura >= 80% no código novo; `-race`; contratos e integração em 2.0.0 e 2.3.0; `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Ícone SVG original; `800 × 600` e `1024 × 768` claro/escuro; retorno de foco; legenda no **Help**; sem código OS-específico novo | Conforme | Conforme | R8, R9; contracts/ui.md |
| VIII — Spec-Driven Development | Spec aprovada → research/design → tasks → implementação; `003` estendida sem reescrita | Conforme | Conforme | spec.md aprovado em 2026-12-02 |
| IX — Language & Documentation | Textos da UI em inglês; docs e Spec Kit em pt-BR com títulos em inglês; atualização de `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/017-disk-management.md` | Conforme | Conforme | tasks.md |

## Project Structure

```text
internal/lima/actions.go                  # ActionDiskResize e ActionDiskUnlock
internal/lima/disk.go                     # Disk, DiskRequest, DiskCommand, ListDisks, DoDisk
internal/lima/disk_test.go                # testes de contrato (2.0.0/2.3.0), validação, redação e comandos
internal/lima/disk_integration_test.go    # integração no Lima 2.0.0 e 2.3.0 (disk + additionalDisks)
internal/lima/testdata/                   # saídas reais anonimizadas de limactl disk list --json (2.0.0 e 2.3.0)
internal/lima/list.go                     # decodificação de AdditionalDisks em Instance
internal/lima/list_test.go                # testes de contrato de additionalDisks
internal/lima/edit.go                     # AttachDisks/DetachDisks e expressões --set seguras
internal/lima/edit_test.go                # testes de EditCommand/Edit com additionalDisks
internal/inventory/disks.go               # regras puras: ReferencingInstances, MinimumDiskResizeGiB, CheckDiskAction, CheckDiskName, ParseDiskSize
internal/inventory/disks_test.go          # testes unitários das regras puras de disco
internal/inventory/editing.go             # RecheckEdit e ConfirmEdit com AttachDisks/DetachDisks
internal/inventory/editing_test.go        # testes de edição de additionalDisks
internal/inventory/operations.go          # TargetType, Request.TargetType/Disks/DiskSizeGiB, isolamento (Type, Name), revalidação e confirmação de disco
internal/inventory/operations_test.go     # testes do Tracker com TargetDisk e colisão de nomes
internal/ui/app.go                        # Services.NewDisks e creator.disks
internal/ui/environment_bar.go            # botão Disks (SVG original) antes de Refresh, habilitado só em Ready
internal/ui/disk_dialog.go                # modal Disks (mestre-detalhe, New disk/Resize inline, Delete/Unlock confirmações, CLI)
internal/ui/disk_test.go                  # testes de UI do Disk Manager, confirmações, foco e encaixe 800×600 / 1024×768
internal/ui/edit_dialog.go                # seção Additional disks em Edit (carregamento, Missing, falha, comando)
internal/ui/edit_test.go                  # testes de UI de Additional disks em Edit
internal/ui/instance_notes.go             # exibição dos discos adicionais em Instance information
internal/ui/instance_notes_test.go        # testes das notas de discos adicionais
internal/ui/activity_panel.go             # colunas Time | Type | Name | Action | Status | Duration e activitySummary
internal/ui/operation_feedback.go         # verbos Resizing…/Resized e Unlocking…/Unlocked
internal/ui/activity_test.go              # testes das novas colunas e isolamento Instance/Disk
internal/ui/topbar_test.go                # testes do botão Disks na barra superior
internal/ui/readability_test.go           # testes de encaixe em 800×600 e 1024×768
internal/ui/help_dialog.go                # legenda atualizada com Disks
internal/ui/format.go                     # formatação legível de tamanho de disco (MiB/GiB)
internal/ui/window.go                     # openDisks, close em mudança de ambiente, lançamento e log de operações de disco
cmd/lima-desktop/main.go                  # ligação de Services.NewDisks
README.md
CHANGELOG.md
docs/architecture.md
docs/learning/017-disk-management.md
```

As dependências permitidas entre pacotes (`docs/architecture.md`) permanecem inalteradas.

## Complexity Tracking

Nenhuma violação.
