# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Complementa o [contrato da funcionalidade 001](../../001-instance-manager/contracts/limactl.md).
Todas as chamadas usam `--tty=false --log-format=json`, argumentos separados e nenhum shell.

## Template List

- `limactl info`: campo `templates[].name`. Ficam de fora os iniciados por `_` e os que contêm
  `experimental/`.
- Para cada um, `limactl template copy --fill template:<name> -`: a linha `vmType: <driver>` de nível
  superior. O modelo é oferecido se não declarar `<driver>` (o Lima escolhe ao criar) ou se
  `<driver>` estiver em `vmTypes`. Uma saída sem a chave `images` é ilegível.
- Somente leitura, com o prazo das consultas. Se nenhum modelo puder ser oferecido, o erro é o da
  primeira falha; para `template "_images/…" not found`, a ação sugerida é atualizar o Lima para
  2.0.1 ou posterior.

## Protection

`limactl protect -- <name>` e `limactl unprotect -- <name>`, como as ações de ciclo de vida; o
resultado é o campo `protected` da listagem.

## Progress

Durante `create`, `start` e `restart`, a saída de erro é lida enquanto o comando roda, conforme a
tabela da pesquisa R8. Mensagens não reconhecidas são ignoradas.

## Create

```text
limactl create --name=<name> --cpus=<n> --memory=<n> --disk=<n>
               (--mount-none | --mount-only=<home>) -- template:<template>
```

- Uma das opções de compartilhamento é sempre enviada; `--mount-only` nunca recebe `:w`.
- Processo separado, sem prazo e sem cancelamento, como as ações de ciclo de vida.
- `start` nunca é usado para criar.
