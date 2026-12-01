# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos separados e nenhum shell.

## Rename (with optional Edit flags)

Quando `EditRequest.NewName != ""`:

```text
limactl rename [--cpus=<n>] [--memory=<n>] [--disk=<n>]
               [--mount-none | --mount-only=<home>] -- <old> <new>
```

- Somente as opções dos campos alterados são enviadas; quando apenas o nome muda, envia
  `rename -- <old> <new>`.
- `--start` nunca é enviado.
- Processo separado (`Detached: true`), sem prazo e sem cancelamento, como as demais ações.
- Comando equivalente copiável (com `shellQuote` na pasta pessoal quando presente):
  `limactl rename [<flags>...] <old> <new>`.
