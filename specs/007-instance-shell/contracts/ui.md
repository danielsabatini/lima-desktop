# Contract: User Interface

- Protótipo aprovado: **Shell**, **Edit**, **CLI**, nesta ordem, na linha **Directory**.
  **Edit** e **CLI** continuam adjacentes e com a mesma largura.
- Em instância desligada ou ocupada, **Shell** é desabilitado e o motivo aparece em
  **Instance information**. A disponibilidade é revalidada antes de abrir.
- **CLI commands for \<name\>** inclui `limactl shell --start=false -- <name>` com **Copy**.
- **Activity** mostra o pedido de abrir o terminal e informa falhas detectadas no lançamento.
  O resultado **Terminal launched** refere-se ao lançamento local. A conexão e seus erros
  são apresentados pelo terminal.

> A [funcionalidade 008](../../008-instance-console/contracts/ui.md) move "Edit" para a barra
> superior e organiza "Shell", "Console" e "CLI" em uma linha própria com largura igual abaixo de
> "Directory".
