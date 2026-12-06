# Data Model: Installation Image

**Feature**: [spec.md](spec.md)

Estende `CreateRequest` ([004](../004-instance-creation/data-model.md)). Tudo em memória; nada é
guardado entre usos do diálogo.

## Template (new, `internal/lima`)

Substitui a lista de nomes devolvida por `Client.Templates`.

| Field | Type | Description | Rule |
|---|---|---|---|
| `Name` | `string` | Nome do modelo | Mesmos filtros da 004 (`templatePattern`, sem `experimental/`) |
| `Driver` | `string` | `vmType` exigido, ou vazio | Mesma regra de disponibilidade de hoje |
| `OS` | `string` | Sistema convidado (`Linux`, `Windows`, …) | Informado pelo Lima |
| `Arch` | `string` | Arquitetura do computador preenchida pelo Lima | MUST casar com `^[a-z0-9_]+$` |
| `Image` | `string` | Localização da primeira imagem de `Arch` | Vazia se não houver |
| `LocalImage` | `bool` | `Image` é local (sem `://`, ou `file://`) | Calculado por `IsLocalLocation` |

## CreateRequest (extension)

| Field | Type | Description | Rule |
|---|---|---|---|
| `Image` | `string` | Caminho absoluto escolhido, ou vazio | Obrigatório quando o modelo tem `LocalImage`; MUST passar em `ImagePathProblem` |
| `ImageArch` | `string` | Arquitetura cuja imagem é trocada | `Template.Arch`; obrigatório com `Image` |

- Com `Image`, `flags()` inclui `--set` conforme o [contrato](contracts/limactl.md), usando
  `ImageArch` e o literal derivado de `Image`; sem `Image`, os argumentos são os da 004.
- `validate()` recusa `Image` com `ImagePathProblem` não vazio ou `ImageArch` inválida.

## Image Path Rules (`lima.ImagePathProblem`)

`ImagePathProblem(text, home string) (path, problem string)` é pura: expande `~/` com `home` e
devolve o caminho absoluto, ou o motivo da recusa.

| Case | Result |
|---|---|
| Vazio | `"Choose the installation image to create the instance."` |
| Contém `://` | `"Choose a file on this computer, not an address."` |
| Não absoluto (após expandir `~/`) | `"Use the full path of the file."` |
| UTF-8 inválido ou caractere de controle | `"This path cannot be used. Rename the file or its folder."` |
| Demais | Válido; aspas e barras invertidas são representadas conforme o [contrato](contracts/limactl.md) |

## Image File (new, `platform.InspectFile`)

| Field | Type | Description |
|---|---|---|
| `Size` | `int64` | Bytes do arquivo, seguindo links |
| `Problem` | `string` | Vazio, ou `"The file does not exist."`, `"Choose a file, not a folder."`, `"The file is empty."`, `"The file cannot be read."` (também quando a inspeção excede `inspectTimeout`, 5 s) |

## Create Dialog State (extension, UI)

| Field | Description | Rule |
|---|---|---|
| Template | `lima.Template` selecionado | A seção de imagem aparece só com `LocalImage` |
| Image path | Texto do campo | Preenchido com `Image` expandido se `InspectFile` não tiver problema; caso contrário, vazio |
| Inspection | Último resultado de `InspectFile` e o caminho a que se refere | Resultado de outro caminho é descartado; sem resposta em `inspectTimeout` (5 s), vale `"The file cannot be read."` |
| Windows notes | Nota de idioma e link | Somente com `LocalImage` e `OS == "Windows"` |
| Space warning | `CreationSpaceWarning(disk, size, host)` | Não bloqueia |

Transições:

- Trocar de modelo descarta o caminho e a inspeção; um modelo com `LocalImage` recalcula o
  pré-preenchimento.
- **Create** habilitado somente com as validações da 004, `ImagePathProblem` vazio e inspeção do
  caminho atual sem problema.
- Ao confirmar, `InspectFile` é executado de novo; com problema, nada é executado e o motivo aparece
  abaixo do campo.
