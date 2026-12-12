# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos da interface em inglês. Sem tooltips. Protótipo aprovado em 2026-12-01
(fora do controle de versão; caminho local retirado,
nota de 2026-12-11, [038](../../038-docs-consistency-review/spec.md)).

## New Instance Dialog — Installation Image Section

Logo abaixo de **Template**, somente quando o modelo selecionado tem imagem local.

| Element | Text / State | Behaviour |
|---|---|---|
| Título do campo | `Installation image (<arch>)` | `<arch>` informada pelo Lima |
| Campo do caminho | Placeholder `Choose the ISO file` no Windows ou `Choose the installation image` nos demais modelos; pré-preenchido com o caminho do modelo quando o arquivo existe e é válido | Aceita digitar ou colar; cada alteração é validada e inspecionada; Enter não confirma; `Esc` cancela o diálogo |
| Botão `Choose…` (ícone de pasta) | Sempre habilitado | Abre o seletor na pasta do caminho do modelo, se existir, senão na pasta pessoal; sem filtro; cancelar mantém o valor |
| Problema | Mensagens de `ImagePathProblem` ou `InspectFile`, em destaque de erro | Oculto quando válido |
| Nota | `The template expects <arquivo> in <pasta>.` | Sempre visível na seção; pasta com `~` |
| Nota Windows | `Use the English (United States) ISO for <arch>; other languages stop the installation.` | Somente com `os: Windows` |
| Link | `Download Windows 11` → `https://www.microsoft.com/en-us/software-download/windows11` | Somente com `os: Windows` |

## Other Elements

| Element | Change |
|---|---|
| Aviso de espaço | Com arquivo válido, usa `CreationSpaceWarning`: `"The disk (<d> GiB) and the copy of the image (<i> GiB) are larger than the free space (<f> GiB)."` |
| Comando equivalente | Inclui `--set=…` com o caminho escolhido; sem arquivo válido, `"Fix the values above to see the command."` |
| `Create` | Desabilitado enquanto a seção tiver problema ou a inspeção do caminho atual não tiver terminado |

Modelos sem imagem local: diálogo idêntico ao da 004.

O seletor usa os textos localizados do próprio Fyne.

## Activity and Log

- Sem mudanças: `Create` / `Creating…` / `Created`, com a etapa `Preparing the image`.
- Falha na revalidação antes de executar: nada é executado; o motivo aparece abaixo do campo e o
  diálogo continua aberto.
