# Research: Main Window Layout

Verificações em 2026-12-05 no código vigente da `dev` (`internal/ui/activity_panel.go`,
`internal/ui/instance_list.go`, `internal/ui/details_view.go`, `internal/ui/details_network.go`,
`internal/ui/details_storage.go`, `internal/ui/frame.go` e `internal/inventory/networks.go`).

## R1. Empty Activity

- **Decision**: Remover o rótulo `empty` do painel (`activity_panel.go:56`, `:76` e `:160`). A
  barra continua com `No activity yet` pelo `summary`, e os títulos das colunas continuam em
  `top` quando o painel está aberto.
- **Rationale**: A mensagem da barra já cobre o estado vazio; manter o rótulo oculto não teria uso
  (princípio II).
- **Alternatives considered**: Ocultar também os títulos (rejeitada na Clarification).

## R2. Connected Network Value

- **Decision**: Função pura `connectedNetworkText(instance, modes)`:
  - `networkCount(instance, modes) == 0` (redes desconhecidas ou modo de rede ainda em leitura) →
    `Not available`;
  - nome = `inventory.PrimaryNetwork` ou `Default` quando vazio (`Default user-mode` não cabe
    no cartão: 193 px contra 101 px em `800 × 600`, medidos em 2026-12-05);
  - redes adicionais = `networkCount − 1`; quando maior que zero, acrescenta ` +N`.
- **Rationale**: `networkCount` e `PrimaryNetwork` já definem a conexão do Lima e o número de
  interfaces exibidos no título da aba **Network** (`Network (N)`), de modo que cartão e aba nunca
  divergem; nenhuma leitura nova (NFR-003).
- **Alternatives considered**: Lista de todos os nomes no cartão (não cabe em `800 × 600`); usar o
  `eth0Unknown` da aba (`Reading the networks…`) — rejeitada pela Clarification, que pede
  `Not available`, como os outros cartões.

## R3. Fourth Tile

- **Decision**: Acrescentar `Connected network` ao `columns{}` de `view.resources`, com o mesmo
  `tile` (legenda em `SizeNameCaptionText`, valor em subtítulo negrito com reticências). O valor é
  escrito em `show`, que já recebe `networkFacts`, em vez de entrar em `detailFields`, cujas funções
  recebem só a instância.
- **Rationale**: `columns` divide a largura em partes iguais e o valor já é truncado com
  reticências, o que atende nomes longos sem alargar o painel.
- **Result**: O risco se confirmou (2026-12-05): quatro cartões exigem 525 px e o painel tem
  433 px em `800 × 600`. O teste de encaixe da época só media altura; passou a medir também a
  largura. `columns` foi substituído, só nos detalhes, por `wrappingColumns` (uma ou duas linhas).
- **Decision (wrapping)**: A escolha entre uma e duas linhas é feita pelo layout externo do painel
  (`tilesFit`), antes de posicionar o conteúdo, porque a altura dos cartões depende dela e pedir a
  reorganização durante o próprio posicionamento sobrepunha as partes.
- **Alternatives considered**: Títulos sem `Allocated` (contraria o FR-036); janela mínima maior.

## R4. Shell, Console, Display and CLI

- **Decision**: Tirar `container.NewGridWithColumns(4, shell, console, display, commands)` do
  `newFrame` das abas e colocá-lo em `view.body`, entre `view.resources` e `view.others`, com o
  mesmo `spacing()` das outras partes.
- **Rationale**: Os botões são os mesmos objetos criados por `actionsPanel`; ordem,
  disponibilidade, motivos e foco pelo teclado não mudam (FR-006). A altura do quadro das abas
  continua a da aba **Overview** (`heightOf`).

## R5. Storage Tab

- **Decision**: `bootDiskText` passa a devolver `Boot | /`, sem depender do tamanho. A 1ª linha é
  `NewGridWithColumns(3, Root disk, Snapshots, Shared folders)` e a 2ª linha é **Additional disks**
  na largura toda.
- **Rationale**: Os pontos de montagem dos adicionais podem ser longos e ganham a largura inteira;
  **Shared folders** já quebra linha (`TextWrapBreak`). O tamanho continua em **Allocated disk**.
- **Alternatives considered**: Manter **Additional disks** em duas colunas (`thirds`) com a 3ª
  vazia — sem ganho.
