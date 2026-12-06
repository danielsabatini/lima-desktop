# UI Contract: Main Window Layout

## Instance Counts

```text
<N> instances | <R> running | <S> stopped
```

- `running` com `SuccessImportance` (verde); `S` = total − em execução.

## Details Panel Order

```text
<name>                                    <state icon> <state>
<action icons>                            <Start> <Stop> <Restart>
[Allocated CPUs] [Allocated memory] [Allocated disk] [Connected network]
[Shell] [Console] [Display] [CLI]
┌ Overview | Storage (N) | Network (N) ─────────────────────────────┐
│ <current tab>                                                     │
└───────────────────────────────────────────────────────────────────┘
┌ Instance information ─────────────────────────────────────────────┐
```

## Tiles

Uma linha quando os quatro cartões cabem na largura do painel (`1024 × 768`); duas linhas de dois
quando não cabem (`800 × 600`).

Os botões usam as mesmas quatro colunas e o mesmo vão dos cartões; em duas linhas, cada cartão
ocupa a largura de dois botões.

## Connected Network

| Situação | Valor |
|---|---|
| Redes desconhecidas ou modo de rede em leitura | `Not available` |
| Conexão do Lima na rede padrão (user-mode), sem outras | `Default` |
| Conexão do Lima na rede `user-v2` `lab`, sem outras | `lab` |
| Conexão do Lima + `N` redes adicionais | `<nome> +N` |

`N` = número de interfaces do título `Network (N)` − 1.

## Storage Tab

```text
Root disk          Snapshots          Shared folders
Boot | /           <snapshots>        <location> | <access>
Additional disks
<name> | <mount point>
```

## Activity

- Aberta e vazia: barra com `No activity yet`; títulos `Time`, `Type`, `Name`, `Action`, `Status`,
  `Duration`; nenhuma mensagem abaixo dos títulos.
