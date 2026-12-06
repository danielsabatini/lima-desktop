# Implementation Plan: Network Management

**Branch**: `018-network-management` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Adicionar o botão **Networks** na barra superior (ao lado de **Disks** e antes de **Refresh**) abrindo
um diálogo modal mestre-detalhe para gerenciar redes do Lima (`limactl network`: listar, criar nos 4
modos `user-v2`, `shared`, `host` e `bridged` com validação CIDR e detecção de sobreposição de
sub-redes, e excluir redes personalizadas sem uso) com acompanhamento na **Activity** (`Type: Network`);
estender o diálogo **Edit** de instâncias desligadas para conectar e desconectar redes `lima:<name>` via
`limactl edit`/`rename --set` preservando opções existentes no YAML; e adicionar a terceira aba
**Network** no painel de detalhes da instância (conforme previsto na `019-instance-tabs`).

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e `net/netip` da biblioteca padrão do Go (sem dependências novas)
- **Storage**: nenhum; Lima (`limactl`) permanece como única fonte da verdade (SSOT)
- **Testing**: `go test -race`, testes de contrato com saídas reais anonimizadas do Lima 2.0.0 (onde
  `network list --json` omite `name` e é reconciliado com `network list`) e 2.3.0, testes de integração
  no Lima 2.0.0 e 2.3.0, testes de UI em `800 × 600` e `1024 × 768` (claro e escuro), `make verify`
- **Target Platform**: Linux AMD64 (pacotes sem Fyne validados com `go vet` para `darwin` e `windows`)
- **Project Type**: Aplicação desktop
- **Constraints**: leitura de redes sob demanda; bloquear `Delete` das 4 redes padrão (`user-v2`,
  `shared`, `host`, `bridged`) e de qualquer rede referenciada por instâncias ou com inventário
  desconhecido; bloquear sobreposição de sub-redes e gateways inválidos; bloquear anexação de modos
  privilegiados em Linux com Lima < 2.3.0; nunca executar `sudo` nem escrever `/etc/sudoers.d/lima`

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Argumentos separados com `--`, sem shell; validação estrita de nome (`ValidateName`), modo, CIDR (`net/netip`) e interface; sem `sudo`; bloqueio de exclusão de redes padrão e referenciadas; fail-safe em falhas de observação | Conforme | Conforme | R2, R3, R4, R5 |
| II — Simplicity & Additive Evolution | Sem dependências novas (usa `net/netip`); sem novos pacotes; reutiliza `Tracker`, `EditRequest`, `detailTabs` e padrão modal de `Disks` | Conforme | Conforme | R3, R6, R7 |
| III — Idiomatic Go | Go idiomático, nomes em inglês, erros explícitos, funções puras e arquivos coesos por responsabilidade | Conforme | Conforme | Project Structure |
| IV — Native Lima Integration | Somente `limactl network` e `limactl edit`/`rename --set`; fallback tabular para o bug de `name` omitido no Lima 2.0.0; preservação de `.networks` avançados | Conforme | Conforme | R1, R6 |
| V — Operational Robustness & Resilience | Listagem sob demanda fora da UI; distinção presente/ausente/desconhecido (`NetworksKnown`); revalidação antes e confirmação por nova listagem depois; isolamento por `(TargetType, Name)` | Conforme | Conforme | R1, R5, R6; data-model.md |
| VI — Quality & Testability | Testes escritos antes do código; cobertura >= 80% no código novo; `-race`; contratos e integração em 2.0.0 e 2.3.0; `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Ícone SVG original; `800 × 600` e `1024 × 768` claro/escuro; retorno de foco; 3ª aba **Network** sem alterar altura; legenda no **Help** | Conforme | Conforme | R7; contracts/ui.md |
| VIII — Spec-Driven Development | Spec aprovada → research/design → tasks → implementação; completa a aba **Network** prevista na `019` | Conforme | Conforme | spec.md aprovado em 2026-12-03 |
| IX — Language & Documentation | Textos da UI em inglês; docs e Spec Kit em pt-BR com títulos em inglês; atualização de `README.md`, `CHANGELOG.md`, `docs/architecture.md` e `docs/learning/018-network-management.md` | Conforme | Conforme | tasks.md |

## Project Structure

```text
internal/lima/network.go                     # Network, NetworkMode, NetworkRequest, NetworkCommand, Networks, Network, ParseSubnetCIDR, UserV2Gateway
internal/lima/network_test.go                # testes de contrato (2.0.0 com fallback tabular e 2.3.0), CIDR, interface e comandos
internal/lima/network_integration_test.go    # integração no Lima 2.0.0 e 2.3.0 (network list/create/delete + edit --set networks)
internal/lima/testdata/v2.0.0/               # network-list.jsonl e network-list.txt reais anonimizados do Lima 2.0.0
internal/lima/testdata/v2.3.0/               # network-list.jsonl real anonimizado do Lima 2.3.0
internal/lima/list.go                        # decodificação de InstanceNetwork e NetworksKnown em Instance
internal/lima/list_test.go                   # testes de contrato de config.networks
internal/lima/edit.go                        # AttachNetworks/DetachNetworks e expressões --set seguras sobre .networks
internal/lima/edit_test.go                   # testes de EditCommand/Edit com AttachNetworks/DetachNetworks
internal/inventory/networks.go               # regras puras: NetworkInstances, CheckNetworkName, CheckNetworkSubnet, CheckNetworkAction, NetworkAttachBlock, PrimaryNetwork, PrimaryChangeProblem
internal/inventory/networks_test.go          # testes unitários das regras puras de rede (incluindo sobreposição de sub-rede e Linux < 2.3.0)
internal/inventory/network_operations.go     # executeNetwork, checkNetwork, networkConfirmed, requireNetworks
internal/inventory/network_operations_test.go# testes do Tracker com TargetNetwork, colisão de nomes e reserva durante Edit
internal/inventory/editing.go                # NetworkChanges, RecheckEdit e ConfirmEdit com AttachNetworks/DetachNetworks
internal/inventory/editing_test.go           # testes de edição de redes
internal/inventory/operations.go             # TargetNetwork, Request.Networks/Network/RequireNetworks, isolamento (Target, Name)
internal/ui/app.go                           # Services.NewNetworks, Networks e creator.networks
internal/ui/environment_bar.go               # botão Networks ao lado de Disks antes de Refresh, habilitado só em Ready
internal/ui/network_dialog.go                # modal Networks (mestre-detalhe, lista, detalhes e Network information)
internal/ui/network_forms.go                 # formulário inline New network (seletor de modo, Gateway CIDR / Host interface, notas)
internal/ui/network_confirm.go               # confirmação Delete digitando nome + diálogo CLI
internal/ui/network_test.go                  # testes de UI do Network Manager, formulários, confirmações, foco e 800×600 / 1024×768
internal/ui/details_tabs.go                  # extensão para 3 abas: Overview, Storage e Network (com contador)
internal/ui/details_network.go               # aba Network do painel de detalhes
internal/ui/details_view.go                  # integração da aba Network em detailsView
internal/ui/details_tabs_test.go             # testes da aba Network e navegação por teclado
internal/ui/edit_dialog.go                   # seção Networks em Edit (carregamento, Missing, Linux < 2.3.0, falha, comando)
internal/ui/edit_networks_test.go            # testes de UI de Networks em Edit
internal/ui/instance_notes.go                # notas de redes user-v2 e modos privilegiados em Instance information
internal/ui/instance_notes_test.go           # testes das notas de rede
internal/ui/operation_feedback.go            # prefixo "Network <name>" em targetLabel
internal/ui/activity_test.go                 # testes de Type: Network na Activity
internal/ui/topbar_test.go                   # testes do botão Networks na barra superior
internal/ui/readability_test.go              # testes de encaixe em 800×600 e 1024×768
internal/ui/help_dialog.go                   # legenda atualizada com Networks
internal/ui/window.go                        # openNetworks, close em mudança de ambiente, lançamento e log de operações de rede
cmd/lima-desktop/main.go                     # ligação de Services.NewNetworks
README.md
CHANGELOG.md
docs/architecture.md
docs/learning/018-network-management.md
```

As dependências permitidas entre pacotes (`docs/architecture.md`) permanecem inalteradas.

## Complexity Tracking

Nenhuma violação.
