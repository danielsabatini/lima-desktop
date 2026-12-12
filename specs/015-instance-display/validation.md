# Validation: Instance Graphical Display

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Listagem de `Display`/`DisplayActive`, `--set` no edit e no rename, leitura validada da sessão (links, tamanho, endereço, senha), comando sem senha, `GuestGraphics` | `internal/lima/display_test.go`, `internal/lima/edit_test.go` | Aprovado com `-race` |
| Arquivo de conexão `0600` em diretório `0700`, senha fora dos argumentos, limpeza e falhas | `internal/platform/viewer_test.go` | Aprovado com `-race` |
| Disponibilidade e motivos, mudança e confirmação do `Edit`, driver do convidado | `internal/inventory/display_test.go` | Aprovado com `-race` |
| Opção no **Edit**, botão **Display**, motivos, **CLI commands** sem senha, avisos, nota de resolução e encaixe em 800 × 600 e 1024 × 768 | `internal/ui/display_test.go` e capturas | Aprovado com `-race` |
| Ligar e desligar a tela com edit e com rename, valor listado, instância parada sem sessão, valor inválido recusado | `TestIntegrationDisplay` no Lima 2.0.0 e 2.3.0 | Aprovado nas duas versões |

## Real Guest

Em 2026-12-01, na instância `debian-13-gui` (Debian 13, kernel genérico, Plasma, Lima 2.3.0), com o
código da aplicação (`lima.ReadDisplaySession`, `platform.OpenViewer`, `Client.GuestGraphics`):

| Verificação | Resultado |
|---|---|
| Listagem informa `Display: vnc` e `DisplayActive: true` com a instância ligada | Sim |
| Comando de **CLI**: `remote-viewer vnc://127.0.0.1:5900`, com a senha só no arquivo do Lima | Sim |
| `GuestGraphics` | `true` |
| `remote-viewer` abre autenticado e o QEMU informa 1 cliente VNC | Sim |
| A senha aparece em algum argumento de processo | Não |
| Diretório de conexão após fechar o visualizador | Removido |
| Estado da instância depois de fechar o visualizador | `Running` |
| Sessão VNC das versões 2.0.0 e 2.3.0 (instâncias Alpine temporárias): arquivos `0600`, escuta só em `127.0.0.1`, removidos ao parar, cliente autenticado | Sim nas duas |

A resolução foi verificada na pesquisa: começa em 1280 × 800 e a troca dentro do Plasma foi aplicada
e confirmada em quatro tamanhos.

## Quality Gates

`make verify` aprovado: `gofmt`, `go vet` (incluindo `darwin` e `windows`), `golangci-lint` (0
issues), `go test -race` com cobertura, integração no Lima 2.0.0 e 2.3.0, `govulncheck` (sem
vulnerabilidades) e quality gate do SonarQube (`PASSED`). A primeira execução reprovou o gate por
quatro pontos de refatoração (dois textos repetidos, a rotina que pergunta aos convidados e o
`main`); foram resolvidos sem mudar o comportamento.

## Manual Validation

O responsável validou em 2026-12-01 na janela real, via `go run ./cmd/lima-desktop`, todos os
cenários do [`quickstart.md`](quickstart.md) com a instância `debian-13-gui`, e aprovou a
funcionalidade.

## Traceability

Ligação de requisitos e critérios sem rastreamento às tarefas e evidências existentes (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Evidence |
|---|---|
| [FR-010](spec.md) (comportamentos anteriores e redação de caminhos pessoais preservados) | Evidência indireta: suíte de regressão do `make verify` aprovada (**Quality Gates** acima; [tasks.md](tasks.md) T013) e validação manual do [quickstart.md](quickstart.md) aprovada ([tasks.md](tasks.md) T014). Teste específico da redação de caminhos pessoais nesta entrega: sem evidência registrada |
