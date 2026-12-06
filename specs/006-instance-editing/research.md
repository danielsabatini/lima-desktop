# Research: Instance Editing

**Feature**: [spec.md](spec.md)

Verificações em 2026-11-30 com os binários oficiais do Lima 2.0.0 e 2.3.0, em `LIMA_HOME`
temporários.

## R1. limactl edit flags and behaviour

- **Finding**: nas duas versões, `limactl edit` aceita `--cpus=<n>`, `--memory=<n>`, `--disk=<n>`,
  `--mount-none`, `--mount-only=<home>` e `-- <name>`, e altera os valores informados por
  `limactl list --json` imediatamente. Exige a instância `Stopped` ("cannot edit a running
  instance") e recusa reduzir o disco ("shrinking the disk is not supported"). Quando nada muda, sai
  com código 0 e "Aborting, no changes made to the instance".
- **Decision**: enviar somente as opções dos campos que o usuário alterou; não enviar `--mount-*`
  quando o compartilhamento não foi alterado, preservando pastas configuradas pela CLI.
- **Security**: argumentos separados, sem shell, com `--` antes do nome. A pasta pessoal segue as
  mesmas regras de `Shareable` da criação (004, R2).

## R2. Current values and custom mounts

- **Finding**: `limactl list --json` informa `cpus`, `memory` e `disk` em bytes, além de
  `config.mounts[]` (004, R13). Para máquinas com disco não inteiro em GiB, `--disk` precisa ser ao
  menos o tamanho atual arredondado para cima em GiB inteiros (mínimo 5 GiB).
- **Decision**: uma instância tem "pastas configuradas fora da aplicação" quando `MountsKnown` é
  verdadeiro e `Mounts` contém mais de uma pasta, uma pasta diferente de `~` ou uma pasta com
  `Writable: true`. Nesse caso, alterar a caixa de compartilhamento exibe aviso antes de salvar.

## R3. Confirming the edit

- **Decision**: na listagem que precede a execução, o rastreador confirma a disponibilidade da
  ação. Quando o pedido altera pastas, também compara as montagens reportadas com as exibidas
  ao abrir o diálogo. Para crescer o disco, confere o tamanho atual em bytes.
- **Decision**: após `limactl edit` sair com código zero, uma nova listagem confirma que CPUs,
  memória, disco e (se alterado) o compartilhamento correspondem ao pedido, antes de marcar
  `Succeeded`.
