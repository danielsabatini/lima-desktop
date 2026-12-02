# Research: Instance Snapshots

**Feature**: [spec.md](spec.md)

Verificações de 2026-12-01 com os binários oficiais do Lima **2.0.0** e **2.3.0** em `LIMA_HOME`
temporário (sondas em `.workspace/spec-013/`, fora do controle de versão) e leitura do código-fonte
das duas versões.

## R1. Stopped Instances

- **Finding**: `snapshot create|apply|delete --tag=<t> -- <instance>` e
  `snapshot list --quiet -- <instance>` respondem em menos de 1 s. `apply` e `delete` de tag
  inexistente e a listagem de instância inexistente terminam com código 1. `--quiet` escreve um nome
  por linha na saída padrão; o aviso de recurso experimental vai para a saída de erro. `--tag=-x` é
  aceito como nome.
- **Decision**: usar somente essas quatro formas, com `--tag=<nome>` em um argumento e `--` antes da
  instância.
- **Alternatives considered**: `--json` e `--id` (só no 2.3.0); a tabela do 2.0.0 (texto frágil).

## R2. Names

- **Finding**: As duas versões aceitam nomes repetidos, com espaços e acentos. No 2.0.0, `--quiet`
  corta o nome no primeiro espaço, e `apply --tag=1` age sobre o snapshot de número interno 1 mesmo
  sem existir um snapshot chamado `1`. No 2.3.0 o mesmo comando falha.
- **Decision**: a aplicação cria somente nomes
  `^[A-Za-z0-9]+([._-][A-Za-z0-9]+)*$`, até 64 caracteres, com ao menos uma letra e sem repetir.
  **Apply** e **Delete** ficam desabilitados para nomes repetidos ou só com dígitos.

## R3. Disk Formats

- **Finding**: No 2.3.0, uma instância com disco `raw` recusa os quatro comandos
  (`image type "raw" does not support snapshots`). No 2.0.0 o disco da instância (`diffdisk`) é
  qcow2 e os snapshots funcionam.
- **Decision**: a falha da listagem é exibida no diálogo, sem ações; nenhuma detecção própria de
  formato (o Lima é a fonte da verdade).

## R4. Running Instances

- **Finding**: Com a instância ligada: com pasta compartilhada `9p`, `create` termina com código 0
  sem criar nada; `apply` de snapshot só de disco termina com código 0 sem aplicar; no 2.0.0,
  `apply`/`delete` de nome inexistente terminam com código 0; criar com nome já usado sobrescreve;
  depois de `apply`, a conexão SSH que o Lima mantém fica presa até reiniciar (uma conexão nova
  responde).
- **Decision**: snapshots somente em `Stopped` (clarificação).

## R5. Reverting the Disk

- **Finding**: Com convidado real Alpine 3.24 nas duas versões: arquivo com `A`, desligar, criar o
  snapshot, ligar, gravar `B`, desligar, aplicar e ligar → o arquivo volta a `A`; excluir remove o
  snapshot da lista.

## R6. Confirmation

- **Decision**: antes de executar, o rastreador observa a instância e relê os nomes: `create` exige
  ausência, `apply` e `delete` exigem exatamente uma ocorrência. `create` e `delete` são confirmados
  por nova listagem de nomes; `apply` termina como concluído pelo código de saída, pois o Lima não
  informa o snapshot atual.
- **Alternatives considered**: confirmar `apply` comparando o disco (rejeitado: reimplementaria o
  Lima e leria arquivos internos).

## R7. Protection and Concurrency

- **Decision**: `apply` e `delete` bloqueados em instâncias protegidas; `create` permitido. Uma
  operação de snapshot ocupa a instância como as demais, impedindo `Start` durante a escrita no
  disco. A aplicação não impede que a linha de comando ligue a instância nesse intervalo; a
  revalidação imediatamente antes do comando reduz essa janela.

## R8. Reading the Number Cheaply (revision)

- **Finding**: `limactl list` não informa snapshots, e a listagem de uma instância leva cerca de 0,2 s
  (processo próprio). A lista de instâncias é atualizada a cada 2 s.
- **Decision**: ler somente a instância selecionada e `Stopped`, quando a seleção muda, ao voltar a
  `Stopped`, depois de operações de snapshot e na atualização manual; o diálogo, ao listar, alimenta
  o mesmo valor. A cor do botão usa a importância do botão do Fyne, sem widget novo.
- **Alternatives considered**: ler todas as instâncias desligadas a cada atualização (rejeitado:
  desperdício); contador desenhado sobre o botão (rejeitado: widget próprio, e a cor não deve ser a
  única informação).
