# Quickstart: Instance Rename

**Feature**: [spec.md](spec.md)

Use uma VM descartável de teste (ou `lab-1` se desejar depois renomear de volta), nunca
`smarkee-dev-1`.

1. Com a instância **Stopped** e **Protected**, clique no ícone **Edit** (lápis). Confira que o
   campo **Name** está desabilitado com o aviso `"Protected instances cannot be renamed. Use
   Unprotect first."`, enquanto CPUs/memória/disco continuam editáveis.
2. Desproteja a instância (**Unprotect**) e abra **Edit** novamente. Confira que **Name** está
   habilitado e preenchido com o nome atual, e **Save** está desabilitado enquanto nada mudar.
3. Digite um nome inválido (ex.: `bad name`) ou o nome de outra instância existente. Confira a
   mensagem de erro abaixo de **Name** e **Save** desabilitado.
4. Digite um nome novo válido (ex.: `rename-check`), confira o comando `limactl rename <old>
   rename-check` e clique em **Save**.
5. Acompanhe `"Rename / Renaming… / Renamed"` na **Activity**. Confira que a lista atualiza para
   o novo nome, a seleção passa automaticamente para `rename-check` e nenhum banner
   `"no longer exists"` aparece.
6. Opcional: abra **Edit** em `rename-check`, mude o nome de volta **e** altere CPUs ao mesmo
   tempo, conferindo `limactl rename --cpus=... rename-check <old>` e os valores aplicados.
