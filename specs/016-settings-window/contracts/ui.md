# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Complementa [010](../../010-top-bar-and-help/contracts/ui.md) e substitui o botão **Troubleshoot**
da barra superior. Textos da interface em inglês.

## Top Bar

- Grupo de utilitários: **Refresh** (`ViewRefreshIcon`), **Settings** (`SettingsIcon`, engrenagem),
  **Help** (`HelpIcon`), na mesma posição e tamanho (`30 × 30`) de antes. Nenhum ícone de chave
  inglesa.

## Settings Dialog

- Diálogo modal, título `Settings`, botão `Close`; `Esc` também fecha. Ao fechar, o foco volta ao
  botão **Settings**.
- Tamanho `680 × 440`; cabe em 800 × 600 e 1024 × 768.
- Esquerda: lista de seções (largura 140) seguida de separador vertical. Seções: `Troubleshoot`,
  selecionada ao abrir. A lista recebe foco por `Tab` e muda a seleção pelas setas.
- Direita: conteúdo da seção selecionada, com rolagem vertical.

### Troubleshoot Section

Igual ao diálogo **Troubleshoot** anterior ([001](../../001-instance-manager/spec.md), FR-042 e
FR-043c):

1. **Log file**: caminho com **Copy** e **Open logs folder**; `Log file unavailable` sem arquivo;
   `The folder could not be opened. Copy the path above.` quando a pasta não abre.
2. **Last failure**: resultado e diagnóstico da última falha, ou `No recent failures`.
3. **Warnings**: somente quando houver avisos do ambiente.
4. **Check environment again**: fecha a área e verifica o ambiente; durante uma verificação, fica
   desabilitado com o texto de verificação em andamento.

## Help Dialog

- Linha da barra superior na legenda: `Top bar: System / Light / Dark theme  |  Refresh, Settings
  (gear) with Troubleshoot, Help (?)`.
