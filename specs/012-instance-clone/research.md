# Research: Instance Clone

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-01 com os binários oficiais do Lima **2.0.0** e **2.3.0** em
`LIMA_HOME` temporário (sondas em `.workspace/spec-012-013/`, fora do controle de versão) e leitura
do código-fonte das duas versões (`cmd/limactl/clone.go`, `pkg/instance/clone.go`,
`pkg/limatype/filenames/filenames.go`).

## R1. `limactl clone` Behaviour

- **Finding**: Nas duas versões:
  - `limactl clone -- <old> <new>` copia o diretório da instância desligada; a origem não muda.
  - Recusa origem `Running` (`cannot clone a running instance`), nome igual (`must be different`),
    destino existente (`already exists`) e nome cujo socket mais longo excede `UNIX_PATH_MAX`.
  - Não copia `protected` (`SkipOnClone`) nem, no 2.3.0, o estado do TPM (`swtpm`); ignora
    arquivos `.pid`, `.sock` e `.tmp`; copia todo o resto, **inclusive o disco com os snapshots
    internos e o `ha.stdout.log`**.
  - Usa copy-on-write quando o sistema de arquivos permite; em ext4 (o `~/.lima` do ambiente de
    validação) a cópia é completa.
  - `--start` só é perguntado em terminal interativo; com `--tty=false` e sem `--start`, a cópia
    fica desligada.
  - Aceita as flags de `limactl edit` na mesma chamada (não usadas nesta spec, por decisão da
    clarificação).
- **Decision**: Novo `lima.CloneRequest{Name, NewName}` executado por `Client.Clone` com argumentos
  separados `clone -- <old> <new>`, `--tty=false --log-format=json`, processo separado e sem
  `--start`, como as demais ações. Comando equivalente: `limactl clone <old> <new>`.
- **Alternatives considered**: reaproveitar `EditRequest` com um modo "clone" (rejeitado: mistura
  semânticas e flags que a clonagem não usa); `--start` (rejeitado: o `Start` separado é
  acompanhado na **Activity** como as demais operações).

## R2. Availability and Confirmation

- **Finding**: O rastreador já sabe reservar um segundo nome (`Request.TargetName`, `hasActive`) e
  confirmar operações de dois nomes (`Rename`).
- **Decision**:
  - `ActionClone` disponível somente em `Stopped`, com ambiente pronto, nome válido, versão
    atendida e nenhuma operação ativa; **permitida em instâncias protegidas** (a origem não muda).
  - Revalidação pré-execução: a mesma verificação de destino do `Rename` (nome válido, diferente da
    origem, inexistente na nova listagem), generalizada para as duas ações.
  - Confirmação: nova listagem com a origem **presente** e a cópia **presente** com CPUs, memória e
    disco iguais aos da origem.
  - Demora usual: limite das operações longas (3 min), porque a cópia é proporcional ao disco.
- **Alternatives considered**: confirmar apenas a presença da cópia (rejeitado: não detectaria uma
  cópia incompleta com configuração diferente).

## R3. Event Watch After a Clone

- **Finding**: Com `limactl watch --json --history` já em execução, clonar `src` → `copy` e anexar
  um evento ao `ha.stdout.log` da cópia **não gerou nenhum evento** de `copy`. Um `watch` novo com
  `--history` mostra para `copy` os eventos antigos herdados da origem (por exemplo, `exiting`).
- **Decision**: Depois de `Clone` confirmado, reiniciar o `watch` (como após `Rename`, correção
  `d81a01b`), e incluir `ActionClone` em `Tracker.settle` para os dois nomes, de modo que as fases
  herdadas, anteriores à clonagem, nunca virem operações externas falsas (FR-008).
- **Alternatives considered**: apagar o `ha.stdout.log` da cópia (rejeitado: a aplicação não altera
  arquivos internos do Lima).

## R4. Free Space Warning

- **Finding**: `limactl list --json` informa o tamanho **alocado** do disco, não o espaço ocupado;
  um disco de 20 GiB pode ocupar menos de 1 GiB. A cópia ocupa aproximadamente o tamanho dos
  arquivos do diretório da instância (`Instance.Dir`, já decodificado).
- **Decision**: Medir o tamanho do diretório da origem com `filepath.WalkDir` e `Lstat` (sem seguir
  links simbólicos, somente leitura, portável), fora da goroutine da interface, e avisar sem bloquear
  quando ele for maior que o espaço livre conhecido. Medição indisponível: nenhum aviso.
- **Alternatives considered**: comparar o disco alocado (rejeitado: avisos falsos frequentes);
  bloquear a confirmação (rejeitado: a criação também só avisa, FR-013 da 004).

## R5. Start After Cloning

- **Finding**: A criação já encadeia ações pelo mapa `followUps` em `continueCreation`.
- **Decision**: Registrar `followUp{start: true}` para o nome da cópia e, quando `Clone` terminar
  com sucesso, executar `Start` da cópia; em falha, descartar o pedido.

## R6. Name Suggestion

- **Decision**: Sugerir `<origem>-copy`, depois `<origem>-copy-2`, `-copy-3`…, o primeiro que for
  válido e não existir nem tiver operação ativa. Se nenhum for válido (por exemplo, nome no limite
  de tamanho), o campo começa vazio.
