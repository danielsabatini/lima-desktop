# Quickstart: Installation Image

**Feature**: [spec.md](spec.md)

Requer Lima 2.3.0 e um ISO qualquer para os passos de criação (o Windows não precisa instalar; a
validação termina na criação). Use nomes de laboratório (por exemplo, `win-lab`) e exclua as
instâncias ao final; nunca use `smarkee-dev-1`.

1. Abra **New instance** e escolha `default`: a seção **Installation image** não aparece e o
   comando é o mesmo de antes.
2. Escolha `windows-2025`: a seção também não aparece.
3. Sem `~/Downloads/Win11_25H2_English_x64_v2.iso`, escolha `windows-11`: a seção aparece com
   `Installation image (x86_64)`, o campo vazio, a mensagem
   `Choose the installation image to create the instance.`, a nota do arquivo esperado, a nota de
   idioma, o link **Download Windows 11** e **Create** desabilitado.
4. Digite `https://example.com/a.iso`, um caminho relativo, o caminho de uma pasta e o de um arquivo
   vazio: confira a mensagem de cada caso e **Create** desabilitado.
5. Clique **Choose…**: o seletor abre em `~/Downloads`. Cancele: o campo não muda. Escolha um ISO
   fora de `~/Downloads`, com outro nome: a mensagem some, **Create** é habilitado e o comando
   equivalente mostra `--set` com a arquitetura `x86_64` e o caminho `~/…` (ver
   [exemplo](contracts/limactl.md#equivalent-command)).
6. Copie o comando e confira que ele contém o caminho escolhido com `~`.
7. Com o arquivo escolhido, renomeie-o no terminal e clique **Create**: nada é executado e a
   mensagem `The file does not exist.` aparece. Volte o nome original.
8. Crie `win-lab` com **Start after creating** desmarcado. Confira na **Activity** `Create` →
   `Created`, com a etapa `Preparing the image`; em `limactl list`, `win-lab` `Stopped`; e que o
   arquivo original continua no lugar, com o mesmo tamanho.
9. Troque para `windows-11` com o arquivo esperado presente em `~/Downloads`: o campo vem
   preenchido e **Create** habilitado.
10. Confira em `~/.local/state/lima-desktop/lima-desktop.log` a linha `action=Create
    instance=win-lab`, sem o caminho do ISO.
11. Repita os passos 3 e 5 em 800 × 600 e no tema escuro.
12. Exclua `win-lab`.

Integração automatizada (`make test-integration`): no Lima 2.0.0 e 2.3.0, criação a partir de um
modelo local de teste com imagens locais inexistentes e `Image` apontando para um arquivo raw de
1 MiB em uma pasta com espaço e aspas, sem containerd; e a mesma criação sem `Image` falhando.
