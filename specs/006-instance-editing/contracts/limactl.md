# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos separados e nenhum shell.

## Edit

```text
limactl edit [--cpus=<n>] [--memory=<n>] [--disk=<n>]
             [--mount-none | --mount-only=<home>] -- <name>
```

- Somente as opções dos campos alterados são enviadas.
- Processo separado, sem prazo e sem cancelamento, como as demais ações.
