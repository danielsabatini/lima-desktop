# Research: Instance Details Tabs

**Feature**: [spec.md](spec.md)

## R1. Keyboard Access to Tabs

- **Finding**: No Fyne v2.8.3, `container.AppTabs` não implementa foco nem teclado.
- **Decision**: barra de abas própria, com um botão focável por aba (`Space` e `Enter` selecionam;
  `Tab` percorre) e um traço sob a aba atual, para não depender somente de cor.
- **Alternatives considered**: `AppTabs` (rejeitado: não atende o FR-006); `widget.RadioGroup`
  horizontal (rejeitado: não se lê como aba).

## R2. Height

- **Finding**: Em 800 × 600, a área de detalhes tem 499 px e o conteúdo acima de **Instance
  information** termina em 358 px: sobram 140 px. Um botão ocupa 36 px. A garantia vigente
  ([004](../004-instance-creation/spec.md), FR-028) admite rolagem somente nas informações.
- **Decision**: **Overview** mantém três linhas de campos (**Display** ocupa o lugar de
  **Snapshots**); o quadro tem a altura de **Overview** em qualquer aba, e **Storage** rola dentro
  dele. Um layout próprio calcula a altura por **Overview** mesmo quando ela está oculta, porque
  `container.NewStack` ignora objetos ocultos.

## R3. Mount Point by Lima Version

- **Finding**: Em `pkg/limatype/lima_yaml.go` do Lima, `Disk` tem `name`, `format`, `fsType` e
  `fsArgs` nas versões 2.0.0, 2.0.3, 2.1.0 e 2.2.0; `mount` e `mountPoint` existem na 2.3.0. Com os
  binários, `limactl list --json` da 2.0.0 descarta os dois campos e o da 2.3.0 os informa.
- **Decision**: decodificar `mount`. Sem `mountPoint`, mostrar `/mnt/lima-<nome>`; com
  `mount: false`, mostrar `Not mounted`.
- **Consequence**: a limitação conhecida registrada na
  [validação da 017](../017-disk-management/validation.md) está errada e será corrigida.

## R4. Data

- **Decision**: usar somente o que a listagem já traz (`AdditionalDisks`, `Mounts`, `Display`) e a
  leitura de snapshots existente. Nenhum comando novo (FR-009).
