# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos da interface em inglês. Sem tooltips. Compatível com `800 × 600` e `1024 × 768`, nos temas
claro e escuro.

## Instance Details — `Network` Tab

Os campos da aba **Network** são preenchidos em sequência da esquerda para a direita em grade de 3
colunas sem pular células (dentro do mesmo scroll da aba, preservando a altura fixa de **Overview**):

- Para 1 interface (caso padrão):
  - Linha 1: `NIC` | `Network name` | `Network address`
  - Linha 2: `IP address` | `Gateway` | `Host SSH access`
  - Linha 3: `Guest hostname` (1/3) | `Forwarded ports` (2/3)
- Rótulo: `Forwarded ports`
- Valor (selecionável, negrito `sizeDetailText`, quebra por palavra):

| Condition | Displayed Text |
|---|---|
| Lima < 2.1.0 ou versão desconhecida | `Shown from Lima 2.1.0` |
| Instância != `Running` | `Not running` |
| Instância `Running`, sem portas nem falhas | `None` |
| Instância `Running`, com portas/falhas | Entradas separadas por `, `, ordenadas (`tcp`, `udp`, `unix`) |

### Entry Format

- Encaminhamento ativo em loopback (`127.0.0.1` / `[::1]`): `<hostPort>:<guestPort>(<protocol>)`
  - Exemplo: `8080:8080(tcp), 9000:9000(tcp), 5353:5353(udp)`.
- Encaminhamento ativo fora de loopback (exposto na rede local): `<hostAddr>:<guestPort>(<protocol>)`
  - Exemplo: `0.0.0.0:8080:8080(tcp)`.
- Socket Unix: `<hostAddr>:<guestAddr>(unix)` (com pasta pessoal redigida como `~`).
- Falha de encaminhamento: `<mapping>(<protocol>, failed: <error>)` (ou `<mapping>(<protocol>, failed)`
  quando `error` vier vazio; sem `hostAddr`, `<guestPort>(<protocol>, failed)`).

## Instance Information (`Good to know`)

- Quando a instância está `Running` e há ao menos uma porta encaminhada ativa cujo endereço no host
  está fora de loopback (ex.: `0.0.0.0:8080` ou `[::]:8080`), adicionar aviso em **Instance
  information**:
  `"Forwarded ports exposed to the local network: <lista de hostAddr>."`

## Tab Title

- O título da aba **Network (N)** permanece contando somente as interfaces de rede (sem somar portas
  encaminhadas).
