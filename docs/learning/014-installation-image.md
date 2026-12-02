# Installation Image

**Feature**: [spec.md](../../specs/014-installation-image/spec.md)

## Template Metadata

[`internal/lima/templates.go`](../../internal/lima/templates.go) pede ao Lima, via `template yq`,
uma projeção JSON do modelo resolvido. O mesmo processo que informa o driver retorna a imagem
efetiva para a arquitetura da instância. A leitura usa
[`encoding/json`](https://pkg.go.dev/encoding/json); a aplicação não precisa interpretar YAML.

## Quoting

[`internal/lima/image.go`](../../internal/lima/image.go) monta a expressão com o caminho como dado.
Uma barra invertida é representada por uma constante decodificada pelo `yq`, pois sequências como
`\n` não ficam literais ao duplicar a barra. A execução usa argumentos separados; somente a prévia
em [`internal/lima/create.go`](../../internal/lima/create.go) aplica o escape do shell.

## File Inspection

[`internal/platform/file.go`](../../internal/platform/file.go) verifica tipo, tamanho e permissão
de leitura. Em [`internal/ui/create_image.go`](../../internal/ui/create_image.go), o prazo de
[`context.WithTimeout`](https://pkg.go.dev/context#WithTimeout) limita a espera, e um canal com
capacidade de um impede o acúmulo de chamadas ao sistema de arquivos que ainda não retornaram.
A instância só é criada depois de uma nova inspeção do arquivo.
