# Validation: Instance Clone

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Clonar origem protegida sem alterá-la; cópia desligada, desprotegida e com os mesmos recursos; destino existente recusado | `TestIntegrationClone` no Lima 2.0.0 e 2.3.0 | Aprovado nas duas versões |
| Argumentos separados `clone -- <old> <new>`, sem `--start`; nomes inválidos ou iguais não executam | `TestClientCloneArguments`, `TestClientCloneRefusesUnsafeInput` | Aprovado com `-race` |
| Disponibilidade, sugestão de nome, aviso de espaço, revalidação, confirmação de origem e cópia, reserva do nome da cópia e limpeza sugerida após falha | `internal/inventory/cloning_test.go` | Aprovado com `-race` |
| Tamanho do diretório sem seguir links simbólicos | `TestDirSize`, `TestDirSizeUnknown` | Aprovado com `-race` |
| Diálogo, bloqueios, avisos, **Activity**, seleção da cópia, reinício do `watch`, **Start after cloning** e encaixe em 800 × 600 e 1024 × 768 | `internal/ui/clone_test.go` e capturas | Aprovado com `-race` |

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (incluindo `darwin` e `windows`), `golangci-lint`
(0 issues), `go test -race` com cobertura, integração no Lima 2.0.0 e 2.3.0, `govulncheck`
(sem vulnerabilidades) e quality gate do SonarQube (`PASSED`).

## Manual Validation

O responsável confirmou em 2026-12-01 que testou a funcionalidade na janela real via
`go run ./cmd/lima-desktop` e a aprovou. A confirmação não detalhou individualmente cada item do
[`quickstart.md`](quickstart.md).

## Revision: Identity Reset

### Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| `--set` com o script em um único argumento, comando equivalente, entradas inseguras recusadas e remoção só da chave fixada da cópia | `internal/lima/clone_test.go` | Aprovado com `-race` |
| Caixa desmarcada, token novo por diálogo, convidado não Linux desabilitado e encaixe nas janelas | `internal/ui/clone_test.go` e capturas | Aprovado com `-race` |
| Script gravado íntegro na cópia, origem inalterada e `ssh.known_hosts` removido só da cópia | `TestIntegrationCloneReset` no Lima 2.0.0 e 2.3.0 | Aprovado nas duas versões |

### Real Guests

Em 2026-12-01, com o comando exatamente como a aplicação o exibe, em `LIMA_HOME` temporário.
Comparação de `machine-id` e chave de host ED25519.

| Guest (Lima) | Cópia redefinida | Estável após reiniciar | Cópia de cópia | Origem |
|---|---|---|---|---|
| Debian 13 (2.3.0) | `machine-id` e chaves novos | Sim | Redefinida uma vez; sem a caixa, mantém a identidade | Inalterada |
| Alpine 3.24 (2.3.0) | Chaves novas (não há `machine-id`) | Sim | Não testado | Inalterada |
| Fedora 45 (2.3.0) | `machine-id` e chaves novos | Sim | Não testado | Inalterada |
| Debian 13 (2.0.0) | `machine-id` e chaves novos | `machine-id` sim; as chaves mudam a cada boot (comportamento do Lima 2.0.0, também na origem) | Não testado | `machine-id` inalterado |

### Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (incluindo `darwin` e `windows`), `golangci-lint`
(0 issues), `go test -race` com cobertura, integração no Lima 2.0.0 e 2.3.0, `govulncheck`
(sem vulnerabilidades) e quality gate do SonarQube (`PASSED`).

### Manual Validation

O responsável validou em 2026-12-01 na janela real, clonando uma instância Alpine com a redefinição
e reiniciando a cópia, e a considerou funcionando. A inspeção somente leitura da cópia confirmou o
marcador da redefinição, chave de host ED25519 diferente da fixada na origem, as três chaves de host
iguais antes e depois do reinício e nenhum aviso no log do Lima.

## Success Criteria

> Rastreamento acrescentado em 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): cada
> critério da [spec.md](spec.md) aponta somente para a evidência já registrada neste arquivo ou em
> [tasks.md](tasks.md). Nenhuma verificação nova foi executada.

| Criterion | Evidence |
|---|---|
| SC-001 | Automated Evidence: `TestIntegrationClone` no Lima 2.0.0 e 2.3.0 e confirmação de origem e cópia em `internal/inventory/cloning_test.go` (tarefas T005, T013 e T015) |
| SC-002 | Automated Evidence: `TestClientCloneRefusesUnsafeInput`, `internal/inventory/cloning_test.go` (disponibilidade e revalidação) e bloqueios em `internal/ui/clone_test.go` (tarefas T005 e T009) |
| SC-003 | Sem evidência registrada da contagem de interações; a Manual Validation (tarefa T016) registra só a aprovação do responsável |
| SC-004 | Automated Evidence: `internal/ui/clone_test.go` e capturas em 800 × 600 e 1024 × 768; Quality Gates: `make verify` aprovado (tarefa T015); protótipo nos temas claro e escuro aprovado (tarefa T001). Sem evidência registrada da implementação no tema escuro |
| SC-005 | Revision: Identity Reset, Real Guests: cópia redefinida inicia, com identidade nova e origem inalterada, em Debian 13, Alpine 3.24 e Fedora 45 (2.3.0) e Debian 13 (2.0.0) (tarefa T023). Ver a nota abaixo |

> Limite do SC-005 (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)): o Alpine
> 3.24 não tem `machine-id`, e nele só as chaves de host foram comparadas. A cópia de cópia só foi
> validada no Debian 13 (2.3.0); nos demais convidados está registrada como "Não testado". No
> Debian 13 (2.0.0), as chaves de host mudam a cada boot, também na origem. O critério não foi
> alterado.
