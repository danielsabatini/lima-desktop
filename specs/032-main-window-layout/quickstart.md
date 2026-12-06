# Quickstart: Main Window Layout

## Prerequisites

- Lima instalado, com ao menos uma instância.
- Para o cenário de redes: uma rede `user-v2` criada em **Networks** e anexada a uma instância
  desligada pelo **Edit**.

## Automated

```sh
make verify
```

## Manual

1. Abrir a aplicação e expandir **Activity** sem operações: `No activity yet` só na barra.
2. Conferir a contagem acima da lista: `<N> instances | <R> running | <S> stopped`.
3. Selecionar uma instância só com a rede padrão: **Connected network** = `Default`.
4. Selecionar uma instância com a rede `user-v2` como conexão do Lima e mais uma rede:
   `<nome> +1`.
5. Conferir **Shell**, **Console**, **Display** e **CLI** entre os cartões e as abas, trocando de
   aba e usando `Tab` para alcançá-los.
6. Abrir **Storage**: `Boot | /`; **Snapshots** e **Shared folders** na 1ª linha; **Additional
   disks** na 2ª.
7. Repetir em `800 × 600` e `1024 × 768`, temas claro e escuro, conferindo que nada é cortado ou
   sobreposto. Referência: [contracts/ui.md](contracts/ui.md).
