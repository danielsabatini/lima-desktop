# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos separados e nenhum shell.

## Template Query

Substitui `limactl template copy --fill template:<nome> -` na leitura dos modelos.

```text
limactl template yq template:<nome> '{"vmType": .vmType, "os": .os, "arch": .arch, "images": [.images[] | {"location": .location, "arch": .arch}]} | to_json(0)'
```

- Saída: uma linha JSON, até 1 MiB. `vmType` pode ser `null`.
- Saída ilegível ou sem `images` exclui o modelo, como hoje.
- Exemplo real (Lima 2.3.0): ver R1 de [research.md](../research.md).

## Create with an Installation Image

```text
limactl create --name=<nome> --cpus=<n> --memory=<n> --disk=<n> <montagem> \
  --set=(.images[] | select(.arch == "<arch>" or .arch == null or .arch == "")).location = "<caminho>" -- template:<modelo>
```

- `--set` só é enviado quando o modelo tem imagem local; um único argumento, antes do `--`. Troca
  todas as entradas de `<arch>` (R2 de [research.md](../research.md)).
- A seleção inclui entradas sem `arch` explícita: o Lima herda a arquitetura do modelo para essas
  entradas depois de aplicar `--set`.
- `<arch>` casa com `^[a-z0-9_]+$`; `<caminho>` passa em `ImagePathProblem`. Aspas são escapadas e
  barras invertidas são inseridas pela expressão constante `("XA==" | @base64d)`.
- O Lima copia o arquivo para o diretório da instância (`iso` para ISO 9660, `disk` para os demais);
  o arquivo original não é alterado.
- Saída diferente de zero termina como `Failed`, com a causa redigida do Lima, como na 004.

## Equivalent Command

```text
limactl create --name=win1 --cpus=4 --memory=4 --disk=100 --mount-none --set='(.images[] | select(.arch == "x86_64" or .arch == null or .arch == "")).location = "~/ISOs/Win11_25H2_English_x64.iso"' template:windows-11
```

- O valor de `--set` passa por `shellQuote`; a pasta pessoal aparece como `~`, e o comando colado no
  terminal produz o mesmo resultado.
