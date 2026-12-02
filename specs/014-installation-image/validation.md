# Validation: Installation Image

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Metadados dos modelos, formatos de caminho, argumentos e comando copiável | `internal/lima/templates_test.go`, `internal/lima/image_test.go`, `internal/lima/create_test.go` | Testes direcionados aprovados com `-race` |
| Inspeção de arquivos e aviso de espaço | `internal/platform/file_test.go`, `internal/inventory/creation_test.go` | Testes direcionados aprovados com `-race` |
| Campo condicional, seletor, cancelamento, mudança de modelo, prazo de inspeção e bloqueio ao perder o arquivo antes de criar | `internal/ui/create_test.go` | Testes direcionados aprovados com `-race` |
| Imagem local com espaço, vírgula, aspas e barra invertida no nome; outra arquitetura e original preservados; falha sem imagem | `TestIntegrationCreateWithLocalImage` | Aprovado no Lima 2.0.0 e 2.3.0 |

## Windows 11 Template

No Lima 2.3.0, `limactl create` com o comando da 014 e o modelo oficial `windows-11`
criou uma instância temporária `Stopped` a partir de um ISO de teste fora de `~/Downloads`.
O arquivo copiado para a instância era idêntico ao original e a entrada `aarch64` permaneceu.
A instalação do Windows não faz parte desta verificação.

## Quality Gates

`go build` e a etapa `make check` de `make verify` passaram: formatação, `go vet` (inclusive
para Darwin e Windows nos pacotes portáveis), lint, testes com `-race`, integração no Lima
2.0.0 e 2.3.0 e `govulncheck`. Com a credencial existente disponível ao scanner, a primeira
análise do SonarQube aprovou a cobertura de código novo (90,8%), mas reprovou o gate por
complexidade no teste `TestLocalInstallationImage` (`go:S3776`). As verificações do envio da
requisição e do log passaram para uma função de teste própria, e o teste passou com `-race`.
Em 2026-12-02, a nova execução de `make sonar` concluiu com `QUALITY GATE STATUS: PASSED` (T015).

## Visual Validation

Capturas da implementação com o diálogo Fyne em 800 × 600 e 1024 × 768, nos temas claro e
escuro. Na janela mínima, o campo e o motivo do bloqueio aparecem com os botões no rodapé; os
demais campos e o comando equivalente são acessíveis pela rolagem.

O responsável confirmou a validação e a aprovação da funcionalidade na sessão de 2026-12-01
(T016). A leitura antecipada dos modelos, questionada durante a validação, foi confirmada pelos
testes de abertura, espera pela consulta em andamento e nova tentativa após falha.
