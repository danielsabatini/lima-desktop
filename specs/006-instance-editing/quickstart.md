# Quickstart: Instance Editing

**Feature**: [spec.md](spec.md)

Use uma instância descartável, aqui chamada `edit-check`. O cenário de compartilhamento substitui
as pastas atuais; use uma pasta de teste vazia.

1. Com `edit-check` **Running**, verifique que **Edit** está desabilitado e **Instance information**
   explica o motivo.
2. Desligue `edit-check`. À direita de **Directory**, confira se **Edit** e **CLI** têm a mesma
   largura. Clique em **Edit** e confira os valores atuais preenchidos e **Save** desabilitado.
3. Tente diminuir o disco abaixo do atual. Esperado: motivo do mínimo e **Save** desabilitado.
4. Altere CPUs e memória, confira o comando `limactl edit`, clique em **Save** e acompanhe
   "Edit / Editing… / Edited" na **Activity** e os novos valores nos detalhes.
5. Com a instância desligada, adicione a pasta de teste pela CLI
   (`limactl edit --mount=/caminho/pasta-de-teste -- edit-check`). Edite apenas as CPUs e confirme
   em `limactl list --json edit-check` que a pasta continuou lá. Depois abra **Edit** e marque o
   compartilhamento da pasta pessoal, conferindo o aviso abaixo da caixa de seleção.
