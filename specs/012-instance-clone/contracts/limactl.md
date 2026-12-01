# Contract: limactl

**Feature**: [../spec.md](../spec.md)

Todas as chamadas usam `--tty=false --log-format=json`, argumentos separados e nenhum shell.

## Clone

```text
limactl clone -- <old> <new>
```

- `<old>` e `<new>` satisfazem `lima.ValidateName` e são diferentes; caso contrário, nada é
  executado.
- `--start` e flags de edição nunca são enviados.
- Processo separado (`Detached: true`), sem prazo e sem cancelamento, como as demais ações.
- Comando equivalente copiável: `limactl clone <old> <new>`.
- Saída diferente de zero termina como `Failed`, com a causa redigida do Lima (por exemplo,
  `cannot clone a running instance`, `already exists`, `too long`).

## Watch

- Depois de `Clone` confirmado, a aplicação encerra o `limactl watch --json --history` em execução e
  inicia outro, que lê o histórico também da cópia (R3 de [research.md](../research.md)).
