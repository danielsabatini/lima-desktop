# Research: Disk Management

**Feature**: [spec.md](spec.md)

Verificações empíricas realizadas em 2026-12-02 com os binários oficiais do Lima **2.0.0** e
**2.3.0** (`bin/lima/2.0.0/bin/limactl` e `bin/lima/2.3.0/bin/limactl`) em diretórios `LIMA_HOME`
temporários isolados.

## R1. Disk Listing Contract (`limactl disk list --json`)

- **Finding**: Em ambas as versões (2.0.0 e 2.3.0), `limactl disk list --json` escreve um objeto JSON
  por linha (NDJSON) na saída padrão, ou saída vazia com código `0` quando não há discos. Os campos
  observados são idênticos nas duas versões:
  `{"name","size","format","dir","instance","instanceDir","mountPoint"}`.
  Quando o disco não está travado, `instance` e `instanceDir` são strings vazias (`""`). Quando o
  symlink `in_use_by` existe em `$LIMA_HOME/_disks/<name>/in_use_by`, `instance` traz o nome da
  instância e `instanceDir` o diretório dela.
- **Finding (broken disk)**: Se existir um disco corrompido em `_disks/` (por exemplo, criado via CLI
  com `--size 0`), o Lima registra erro no `stderr`, omite apenas o disco inválido do `stdout` e
  encerra com código `0`.
- **Decision**: Decodificar linha a linha (mesmo padrão de `internal/lima/list.go`), rejeitando
  linhas malformadas ou sem `name`, e redigir `dir` e `instanceDir` com `lima.Redactor`.
- **Alternatives considered**: Analisar a tabela textual de `limactl disk list` (rejeitado: frágil
  com caminhos com espaços e menos completo que `--json`).

## R2. Names, Flags and `--` Separator

- **Finding**: Nas duas versões, os nomes de disco usam exatamente a mesma regex de identificador do
  Lima (`^[A-Za-z0-9]+(?:[._-](?:[A-Za-z0-9]+))*$`, até 76 caracteres), já implementada em
  `lima.ValidateName`. Todos os subcomandos (`create`, `resize`, `delete`, `unlock`) aceitam `--`
  antes do argumento posicional nas duas versões.
- **Decision**: Reutilizar `lima.ValidateName` para nomes de disco e sempre passar `--` antes dos
  argumentos posicionais, com argumentos explícitos e separados (Princípio I).

## R3. Disk Creation Size and Format Quirk

- **Finding (`--size`)**: Diferente de `limactl create --disk` (em GiB), `limactl disk create --size`
  e `limactl disk resize --size` usam unidades (`go-units.RAMInBytes`). `--size 1` cria um disco de
  1 byte (arredondado para 512 B). `--size 0` encerra com código `0` mas grava um arquivo `qcow2`
  inválido que quebra `list` e `delete` posteriormente.
- **Finding (`--format`)**: Com `qemu-img` presente no `PATH` (cenário padrão Linux/QEMU),
  `limactl disk create X --size ... --format raw` registra `Creating raw disk`, porém gera um arquivo
  `qcow2` (confirmado por `file`, `qemu-img info` e `limactl disk list --json`). Sem `qemu-img` no
  `PATH`, tanto `--format qcow2` quanto `--format raw` caem no fallback nativo do Lima e geram `raw`.
- **Decision**: Exigir tamanho em **GiB inteiros** com mínimo de `1 GiB` e teto `MaximumDiskGiB`,
  formatando sempre como `<N>GiB`. Omitir `--format` na criação (usando o padrão do Lima) e exibir
  nos detalhes o formato real reportado por `limactl disk list --json` (SSOT, Princípio IV).
- **Alternatives considered**: Expor seletor `qcow2`/`raw` com aviso de bug upstream (rejeitado:
  confunde o usuário oferecendo uma escolha não honrada no Linux/QEMU).

## R4. Resize Safety (`in_use_by` Not Checked by Lima)

- **Finding**: Nas versões 2.0.0 e 2.3.0, `limactl disk resize` recusa diminuir o tamanho (`exit 1`),
  aceita o mesmo tamanho (`exit 0`), funciona tanto em `qcow2` quanto em `raw`, mas **não verifica**
  se o disco está travado (`in_use_by` presente), terminando com `exit 0` mesmo com trava ativa.
- **Decision**: Bloquear `Resize` sempre que `disk.Instance != ""` (tanto na disponibilidade quanto na
  revalidação antes de executar), exigir novo tamanho inteiro em GiB estritamente maior que o
  tamanho atual arredondado para cima (`wholeGiBRoundedUp(disk.Size)` + 1 quando exato, ou o teto em
  GiB quando fracionário), e confirmar o novo tamanho (`observed.Size >= requestedBytes`) em nova
  listagem.
- **Pillar resolution**: Segurança prevalece sobre conveniência; bloquear o redimensionamento de disco
  travado evita corrupção de imagem aberta pelo QEMU.

## R5. Delete Safety (`--force` Never Used; Stopped References Blocked)

- **Finding**: `limactl disk delete` sem `--force` recusa discos travados (`exit 1`), mas permite
  excluir discos referenciados em `additionalDisks` de instâncias `Stopped` (que falham ao iniciar
  depois). Em disco inexistente, emite `warning` e encerra com `exit 0`.
- **Decision**: Nunca passar `--force`. Bloquear `Delete` quando o disco estiver travado **ou**
  quando qualquer instância observada o referenciar em `additionalDisks` (inclusive `Stopped`),
  orientando a desanexar em **Edit** antes. Exigir confirmação digitando o nome exato do disco,
  revalidar tanto discos quanto instâncias imediatamente antes da execução (falha de qualquer
  listagem descarta a operação — fail-safe) e confirmar a ausência do disco em nova listagem.

## R6. Unlock Safety (Orphaned Lock Recovery Only)

- **Finding**: `limactl disk unlock` remove `in_use_by` incondicionalmente, **sem verificar** se a
  instância referenciada está `Running`. Em disco já destravado ou inexistente, emite `warning` e
  encerra com `exit 0`.
- **Decision**: Permitir `Unlock` somente quando o disco estiver travado (`disk.Instance != ""`) **e**
  o inventário de instâncias válido indicar que a instância associada está `Stopped`, `Broken` ou
  ausente (trava órfã), e sem operação ativa sobre essa instância. Se a instância estiver `Running`
  ou ocupada (ou se a listagem de instâncias falhar na revalidação), bloquear/descartar `Unlock` com
  explicação clara do risco. Confirmar `observed.Instance == ""` em nova listagem.

## R7. Attaching and Detaching via `additionalDisks` and `limactl edit --set`

- **Finding**: Em 2.0.0 e 2.3.0:
  - `limactl list --json` sempre normaliza `additionalDisks` (inclusive a forma curta `- "nome"`)
    para uma lista de objetos `[{"name": "...", "format": ..., "fsType": "...", "mount": ..., "mountPoint": "..."}]`.
  - `limactl edit --tty=false --set='...'` e `limactl rename --tty=false --set='...'` aceitam:
    - anexar: `.additionalDisks = (.additionalDisks // []) + [{"name": "<disk>"}]`
    - desanexar: `del(.additionalDisks[] | select(. == "<disk>" or .name == "<disk>"))`
  - Testado com YAML contendo simultaneamente entrada curta (`- "shorthand_disk"`) e entrada com
    opções avançadas (`format: false`, `fsType: "xfs"`, `mountPoint: "/srv/data"`): os outros discos
    e seus campos são preservados integralmente nas duas versões.
- **Decision**: Estender `lima.Instance` para decodificar `additionalDisks` (nome e `mountPoint`) e
  estender `lima.EditRequest` com `AttachDisks []string` e `DetachDisks []string`. Revalidar em
  `RecheckEdit` que a lista de `additionalDisks` da instância não mudou desde a abertura de **Edit**
  e que todos os discos em `AttachDisks` ainda existem em `limactl disk list --json`; confirmar na
  nova listagem após o comando que cada disco de `AttachDisks` está presente e cada disco de
  `DetachDisks` está ausente.
- **Alternatives considered**: Reescrever todo o array `.additionalDisks = [...]` (rejeitado:
  violaria o Princípio IV ao apagar opções configuradas fora da aplicação como `format`, `fsType`,
  `mount` e `mountPoint`).

## R8. Disk Manager UI Pattern and On-Demand Listing

- **Decision**: Seguir o padrão modal mestre-detalhe da `016-settings-window` (`680 px` de largura,
  lista à esquerda, detalhes à direita), com ícone **Disks** original em SVG na barra superior antes
  de **Refresh**. Formulários de **New disk** e **Resize** substituem o painel direito inline
  (evitando empilhar modais); confirmações de **Delete** e **Unlock** usam um único overlay no padrão
  de `snapshot_dialog.go` / `delete_dialog.go`. Ao confirmar qualquer operação de disco, os diálogos
  de disco fecham para que o usuário acompanhe o progresso e resultados na **Activity**. Listagem de
  discos sob demanda (ao abrir **Disks**, no **Refresh** do modal e ao abrir **Edit**), sem impacto
  no polling de 2 s da janela principal.

## R9. Activity Columns and Resource Isolation

- **Finding**: Em `internal/ui/activity_panel.go`, as larguras fixas atuais somam `470 px` + mínimo
  `200 px` para `Status` = `670 px`. Adicionar a coluna `Type` com `68 px` (exibindo `Instance` ou
  `Disk`) eleva a largura mínima para `738 px`, mantendo ~`246 px` livres para `Status` em
  `800 × 600` e ~`470 px` em `1024 × 768`.
- **Decision**: Introduzir `inventory.TargetType` (`TargetInstance = "Instance"`,
  `TargetDisk = "Disk"`), padronizando `TargetInstance` quando vazio para preservar compatibilidade
  com testes e fluxos existentes. Isolar concorrência no `Tracker` por par `(TargetType, Name)` e
  exibir `Time | Type | Name | Action | Status | Duration` na **Activity**, com rótulos curtos de
  ação (`Create`, `Resize`, `Delete`, `Unlock`).
