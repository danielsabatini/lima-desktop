# Research: Installation Image

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-01 com os binários oficiais do Lima **2.0.0** e **2.3.0**
(`bin/lima/<versão>`), em `LIMA_HOME` temporário (`.workspace/l14/`, removido depois), e leitura do
código-fonte do Lima 2.3.0 (`pkg/downloader/downloader.go`, `pkg/instance/start.go`,
`pkg/localpathutil/localpathutil.go`, `pkg/driver/qemu/qemu.go`).

## R1. Detecting a Local Image

- **Finding**:
  - `limactl template yq TEMPLATE EXPR` existe nas duas versões, preenche os padrões antes de avaliar
    a expressão (como `template copy --fill`) e responde em JSON com `to_json(0)`:

    ```text
    limactl template yq template:windows-11 \
      '{"vmType": .vmType, "os": .os, "arch": .arch, "images": [.images[] | {"location": .location, "arch": .arch}]} | to_json(0)'
    {"vmType":"qemu","os":"Windows","arch":"x86_64","images":[{"location":"~/Downloads/Win11_25H2_English_x64_v2.iso","arch":"x86_64"},{"location":"~/Downloads/Win11_25H2_English_Arm64_v2.iso","arch":"aarch64"}]}
    ```

  - `vmType` é `null` quando o modelo não o exige, como já acontece com `template copy --fill`
    (a linha não aparece). `arch` vem preenchido com a arquitetura do computador.
  - O tempo é igual ao de `template copy --fill` (cerca de 0,16 s por modelo no host de referência).
  - O Lima usa a primeira imagem cuja `arch` é a do computador para decidir a variante; trata como
    local uma localização sem `://` ou com `file://` (`downloader.IsLocal`) e expande `~/`
    (`localpathutil.Expand`).
  - No Lima 2.3.0, só `windows-11` e `windows` têm imagem local; `windows-2025` usa
    `https://aka.ms/WinServ2025iso-enus`. O Lima 2.0.0 não tem modelos Windows.
- **Decision**: Substituir a consulta `template copy --fill` de cada modelo por uma única consulta
  `template yq` com a expressão acima, que devolve o driver (mesma regra de hoje), o sistema, a
  arquitetura e as imagens. Um modelo exige imagem local quando a **primeira** imagem da
  arquitetura do computador é local pela regra do Lima. A lista continua com os mesmos filtros da
  004.
- **Alternatives considered**: manter `template copy --fill` e ler a lista `images:` linha a linha
  (rejeitado: frágil para listas YAML; uma biblioteca YAML seria dependência nova); consultar só o
  modelo selecionado ao abrir o diálogo (rejeitado: mais estado assíncrono no diálogo, sem ganho
  mensurável).

## R2. Passing the Image to Lima

- **Finding**:
  - `limactl create --set=EXPR` existe nas duas versões e aplica uma expressão `yq` ao modelo.
  - O Lima desabilita `env`, `strenv`, `load` e `load_str` em `--set` (`limactl help
    yq-restrictions`): o caminho precisa ir como literal na expressão.
  - Aspas escapadas preservam espaços, aspas, não ASCII e textos como `$HOME` e `{{.Dir}}`.
    A sonda `template yq` também preservou o caminho `/a/x") | .cpus = 99 | ("y.iso` sem
    alterar `cpus`.
  - O teste de integração mostrou que duplicar uma barra invertida não basta: o `yq` do Lima
    2.0.0 converte o `n` em `\\n` em uma quebra de linha. Decodificar a constante `XA==` com
    `@base64d` gera a barra fora do literal. A criação com barra, aspas, vírgula e espaço passou
    nas duas versões.
  - Criação real no 2.3.0 com `template:windows-11` e um ISO pequeno em
    `…/My "ISOs"/Win 11 {{.Dir}}.iso`: saída zero; `lima.yaml` com o caminho literal, a entrada
    `aarch64` e os comentários preservados; arquivo `iso` da instância com o mesmo SHA-256 do
    original; original inalterado; `virtio-win` copiado do cache.
  - Criação real no 2.0.0 e no 2.3.0 a partir de um modelo local com imagens locais inexistentes e
    `--set` apontando para um arquivo raw de 1 MiB: saída zero. Sem `--set`, as duas falham com
    `failed to download … no such file or directory` e deixam a instância listada como `Stopped`.
- **Decision**:
  - Enviar `--set=<expressão>` em um argumento antes do `--`, conforme o
    [contrato](contracts/limactl.md). A seleção inclui `arch` ausente ou vazia, porque o Lima aplica
    `--set` antes de preencher a arquitetura padrão das imagens.
  - `<arch>` é a arquitetura informada pelo Lima, aceita somente se casar com `^[a-z0-9_]+$`.
  - `<caminho>` é absoluto, em UTF-8 válido, sem caracteres de controle (U+0000–U+001F e
    U+007F–U+009F). As aspas são escapadas e os segmentos separados por barra invertida são
    concatenados com `("XA==" | @base64d)`. A expressão constante insere apenas a barra (FR-005).
  - O `digest` do modelo, se existir, é mantido (nenhum modelo com imagem local o declara).
  - A expressão troca **todas** as entradas da arquitetura do computador, não só a primeira. O Lima
    tenta as entradas em ordem e usa a primeira que conseguir; trocar só a primeira deixaria as
    seguintes como alternativa silenciosa a um arquivo que o usuário não escolheu. Nenhum modelo
    atual tem mais de uma entrada local por arquitetura; a regra fica registrada na spec (Edge
    Cases).
- **Alternatives considered**: gerar um modelo em arquivo temporário (rejeitado: deixa de ser o
  modelo oficial, contraria o FR-003 da 004 e o comando equivalente não seria reproduzível);
  substituir toda a lista `.images` (rejeitado: descarta as outras arquiteturas, FR-008); remover o
  `digest` (rejeitado: reduz uma verificação de segurança); usar `strenv` (indisponível no Lima).

## R3. Path and File Checks

- **Finding**: O Lima copia a imagem local com `fs.CopyFile` (segue links simbólicos) e só depois
  detecta se é ISO 9660; um arquivo inexistente falha antes de criar o disco, mas depois de criar o
  diretório da instância.
- **Decision**:
  - O campo aceita caminho absoluto ou iniciado por `~/` (expandido com a pasta pessoal); recusa
    endereços (`://`), caminhos relativos e os casos de R2.
  - O arquivo é inspecionado fora da goroutine da interface por `platform.InspectFile`: `os.Stat`
    (segue links; link quebrado falha), arquivo regular, tamanho maior que zero e abertura para
    leitura. A interface recebe a função por `Services.InspectFile`, como `DirSize` na 012.
  - A inspeção acontece ao escolher ou digitar o caminho e de novo antes de executar (FR-007); um
    resultado obsoleto (caminho já alterado) é descartado.
  - `os.Stat` e a abertura não aceitam contexto e podem travar em um sistema de arquivos de rede
    indisponível. A interface espera a inspeção por no máximo **5 s** (constante `inspectTimeout`);
    depois disso, o resultado é `"The file cannot be read."` e **Create** continua desabilitado. A
    goroutine da inspeção termina quando a chamada ao sistema retornar e o seu resultado é
    descartado como obsoleto. Um canal por janela limita a uma as chamadas de inspeção ou de
    resolução da pasta inicial do seletor; uma nova verificação não acumula chamadas bloqueadas.
  - A expansão de `~/` é feita por `lima.ImagePathProblem(text, home)`, função pura que recebe a
    pasta pessoal e devolve o caminho absoluto e o motivo da recusa; a interface passa
    `Services.Home`.
  - O conteúdo não é verificado (clarificação de 2026-12-01).
- **Alternatives considered**: verificar a assinatura ISO 9660 (rejeitado pela clarificação e por
  reimplementar o Lima); inspecionar dentro de `ui` (rejeitado: `ui` não faz entrada e saída,
  `docs/architecture.md`).

## R4. Choosing the File

- **Finding**: O Fyne v2.8.3 oferece `dialog.NewFileOpen`, com pasta inicial (`SetLocation`) e
  filtro por extensão; o seletor ocupa a janela e não depende de componentes nativos.
- **Decision**: Botão **Choose…** abre `dialog.NewFileOpen` na pasta do caminho esperado pelo
  modelo, se existir, senão na pasta pessoal; sem filtro de extensão (um ISO pode vir como `.ISO`) e
  sem guardar a última pasta (FR-013). Cancelar mantém o valor. O campo também aceita digitar ou
  colar o caminho.
- **Alternatives considered**: diálogo nativo do sistema (rejeitado: dependência nova); filtro
  `.iso` (rejeitado: esconde arquivos válidos e não serve a modelos com outros formatos).

## R5. Windows Notes

- **Finding**: Os modelos `windows-11` e `windows` declaram `os: Windows` e orientam, em comentário,
  usar o ISO **English (United States)** baixado em
  `https://www.microsoft.com/en-us/software-download/windows11`.
- **Decision**: Quando o modelo exige imagem local **e** `os` é `Windows`, o diálogo mostra a nota
  de idioma e arquitetura e o link **Download Windows 11** para esse endereço. Hoje isso equivale
  exatamente aos dois modelos citados no FR-010, sem depender dos nomes.
- **Alternatives considered**: comparar nomes de modelo (rejeitado: quebra se o Lima criar outro
  alias).

## R6. Free Space Warning

- **Decision**: `inventory.CreationSpaceWarning(diskGiB, imageBytes, host)` substitui o uso de
  `DiskWarning` no diálogo: com imagem conhecida, avisa quando disco + imagem (arredondada para cima,
  em GiB) excede o espaço livre (`"The disk (<d> GiB) and the copy of the image (<i> GiB) are larger
  than the free space (<f> GiB)."`); sem imagem, mantém a mensagem atual. Não bloqueia.
- **Alternatives considered**: somar também o `virtio-win` (rejeitado: tamanho desconhecido antes de
  baixar; o aviso é aproximado, como na 004).

## R7. Equivalent Command, Activity and Log

- **Finding**: Com a imagem local, o Lima registra `Attempting to download the image` e `Downloaded
  the image from …`; a primeira já vira a etapa `Preparing the image` (`internal/lima/progress.go`).
- **Decision**:
  - `lima.CreateCommand` acrescenta `--set=<expressão>` com `shellQuote`, antes do modelo. A
    redação troca a pasta pessoal por `~` também dentro da expressão, e o comando continua válido,
    porque o Lima expande `~/`.
  - O log continua registrando `action=Create instance=<nome>`, sem o caminho.
  - As etapas da criação não mudam.

## R8. Pillar Conflicts

Segurança e simplicidade convergem: a única entrada nova chega ao Lima como literal validado, sem
shell, sem arquivo temporário e sem alterar o modelo oficial além da imagem. Nenhum conflito a
registrar.
