# Quickstart: Instance Snapshots

**Feature**: [spec.md](spec.md)

Use uma VM de laboratório descartável ou um clone; nunca `smarkee-dev-1`.

1. Com a VM **Running**, confira que **Snapshots** está desabilitado com o motivo.
2. Na VM ligada, crie um arquivo (`echo A > ~/mark`) e desligue. Abra **Snapshots**: confira a nota
   e `"No snapshots yet."`.
3. Digite nomes inválidos (`two words`, `123`) e confira a mensagem e **Create** desabilitado. Enter
   não cria.
4. Crie `before-change`; acompanhe a **Activity** e reabra o diálogo: o snapshot está na lista, e um
   segundo com o mesmo nome é recusado.
5. Ligue, mude o arquivo (`echo B > ~/mark`), desligue, aplique `before-change` (cancele uma vez
   antes). Ligue e confira que o arquivo voltou a `A`.
6. Proteja a VM: **Apply** e **Delete** ficam desabilitados; **Create** continua. Desproteja.
7. Exclua `before-change` e confira que some da lista.
8. Confira no log as ações com `snapshot=<name>`.

## Snapshot Indicator (revision)

1. Selecione uma VM desligada sem snapshots: o campo **Snapshots** mostra `None` e o botão tem a
   aparência comum. Selecione uma VM ligada: `Shown when stopped`.
2. Crie um snapshot: ao fim da operação o campo mostra `1` e o botão fica destacado, sem abrir o
   diálogo. Crie outro: `2`.
3. Exclua todos: volta a `None`. Crie um pela linha de comando e use a atualização manual: o campo
   acompanha.
