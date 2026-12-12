# Feature Specification: Main Window Layout

**Feature Branch**: `032-main-window-layout`

**Created**: 2026-12-05

**Status**: Approved (2026-12-05)

**Input**: Ajustes visuais e de layout da janela principal, apontados pelo responsável em capturas
da aplicação: (1) remover o `No activity yet` da lista da **Activity**, que já aparece na barra do
painel; (2) separar a contagem acima da lista com ` | `, como as linhas das instâncias; (3) incluir
nos detalhes um 4º cartão com a rede conectada; (4) tirar **Shell**, **Console**, **Display** e
**CLI** de dentro do quadro das abas e colocá-los logo abaixo dos cartões; (5) mostrar o disco
raiz e os discos adicionais no mesmo formato `<disk name> | <mount point>`; (6) colocar
**Shared folders** ao lado de **Snapshots** na aba **Storage**.

## Clarifications

### Session 2026-12-05

- Q: Com a **Activity** expandida e vazia, os títulos das colunas continuam visíveis? → A: Sim; só
  a mensagem `No activity yet` sai da lista, e continua na barra do painel.
- Q: O que mostra o cartão da rede conectada? → A: Título **Connected network**; valor = nome da
  rede da conexão do Lima (`eth0`), `Default user-mode` ou o nome da rede `user-v2`; com redes
  adicionais, acrescenta ` +N` (ex.: `Default user-mode +1`). Os detalhes continuam na aba
  **Network**.
- Q: `Default user-mode +1` não cabe no cartão (193 px de texto para 101 px em `800 × 600`).
  Como resolver? → A: No cartão, a rede padrão aparece como `Default` (ex.: `Default +1`); a aba
  **Network** continua com `Default user-mode`. Substitui, no cartão, o texto da resposta
  anterior.
- Q: Em `800 × 600` os quatro cartões em linha exigem 525 px e o painel tem 433 px. Como resolver?
  → A: Cartões em uma linha quando couberem e em 2×2 quando o painel for estreito.
- Q: Com os cartões em 2×2, em `800 × 600` com a **Activity** aberta os detalhes rolam 82 px, acima
  dos 32 px da [019](../019-instance-tabs/spec.md) (FR-008). Como seguir? → A: Aceitar a rolagem,
  até 90 px, somente nesse caso. Esta decisão relaxa, para ele, o FR-008 da `019`.
- Q: (revisão na aplicação) Os vãos entre os blocos dos detalhes são diferentes. → A: Deixar os
  espaçamentos iguais.
- Q: (revisão na aplicação) Cartões e botões do mesmo tamanho e com o mesmo espaçamento: qual vão,
  e a altura também? → A: Mesma largura, com o vão de 8 px dos cartões; as alturas não mudam.
- Q: (revisão na aplicação) Todos os espaçamentos com 8 px: até onde? → A: Nos blocos da janela
  principal (painel de detalhes, coluna da lista e os dois lados do divisor). O interior de
  botões, listas e textos e os diálogos não mudam.
- Q: (revisão na aplicação) Tamanhos dos textos dos cartões (hoje 11 e 18)? → A: 10 e 16.
- Q: Qual a posição de **Shell**, **Console**, **Display** e **CLI**? → A: Cabeçalho → ícones de
  ação → cartões → **Shell**, **Console**, **Display** e **CLI** → abas → **Instance
  information**.
- Q: Como mostrar o disco raiz, de que o Lima não informa nome nem ponto de montagem? → A:
  `Boot | /`. O tamanho sai da aba **Storage**, porque já aparece em **Allocated disk**.
- Q: Como fica a aba **Storage**? → A: 1ª linha: **Root disk**, **Snapshots** e **Shared
  folders**; 2ª linha: **Additional disks**.

## Background

A janela principal é composta pela barra superior, pela lista de instâncias, pelo painel de
detalhes e pela **Activity** no rodapé. As funcionalidades `001` a `031` acrescentaram informação
a essas áreas em entregas separadas, e a revisão visual do responsável encontrou repetição
(`No activity yet` duas vezes), separadores diferentes para o mesmo tipo de informação (`·` na
contagem, ` | ` nas linhas), formatos diferentes para discos equivalentes (tamanho no disco raiz,
ponto de montagem nos adicionais) e ações de acesso à instância escondidas dentro do quadro das
abas. O princípio VII da constituição exige padrões visuais consistentes entre informações e
operações equivalentes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read the Instance Summary at a Glance (Priority: P1)

Ao selecionar uma instância, o usuário vê, logo abaixo do cabeçalho, os quatro cartões (CPUs,
memória, disco e rede conectada) e, em seguida, os botões **Shell**, **Console**, **Display** e
**CLI**, sem precisar procurar dentro das abas.

**Why this priority**: É a área mais usada da janela; reúne o que identifica a instância e as
ações de acesso a ela.

**Independent Test**: Selecionar instâncias com e sem redes adicionais, ligadas e desligadas, e
conferir o 4º cartão e a posição dos botões em `800 × 600` e `1024 × 768`.

**Acceptance Scenarios**:

1. **Given** uma instância só com a conexão do Lima na rede padrão, **When** o usuário a
   seleciona, **Then** vê **Connected network** com `Default`.
2. **Given** uma instância cuja conexão do Lima usa uma rede `user-v2` chamada `lab`, **When** o
   usuário a seleciona, **Then** vê `lab`.
3. **Given** uma instância com uma rede adicional, **When** o usuário a seleciona, **Then** vê o
   nome da rede da conexão do Lima seguido de ` +1`.
4. **Given** uma instância selecionada, **When** o usuário olha o painel, **Then** a ordem é
   cabeçalho, ícones de ação, cartões, **Shell**/**Console**/**Display**/**CLI**, abas e
   **Instance information**, e os botões ficam fora do quadro das abas.
5. **Given** qualquer aba selecionada, **When** o usuário troca de aba, **Then** os botões
   **Shell**, **Console**, **Display** e **CLI** continuam no mesmo lugar e com a mesma
   disponibilidade.

---

### User Story 2 - Read Storage in One Format (Priority: P2)

Na aba **Storage**, o usuário lê o disco raiz e os discos adicionais no mesmo formato
`<disk name> | <mount point>`, e vê **Snapshots** e **Shared folders** na mesma linha do disco raiz.

**Why this priority**: Torna os discos comparáveis e aproveita o espaço da aba.

**Independent Test**: Abrir a aba **Storage** de uma instância com discos adicionais, snapshots e
pastas compartilhadas e conferir textos e posições.

**Acceptance Scenarios**:

1. **Given** qualquer instância, **When** o usuário abre **Storage**, **Then** **Root disk**
   mostra `Boot | /`, sem o tamanho.
2. **Given** uma instância com discos adicionais, **When** o usuário abre **Storage**, **Then**
   cada disco aparece como `<disk name> | <mount point>`, como hoje.
3. **Given** a aba **Storage**, **When** é exibida, **Then** a 1ª linha mostra **Root disk**,
   **Snapshots** e **Shared folders**, e a 2ª linha mostra **Additional disks**.

---

### User Story 3 - Scan the List and the Activity Without Repetition (Priority: P3)

O usuário lê a contagem acima da lista no mesmo padrão das linhas e não vê a mesma mensagem duas
vezes na **Activity** vazia.

**Why this priority**: Ajustes de consistência, de menor impacto.

**Independent Test**: Com quatro instâncias, uma ligada, conferir a contagem; expandir a
**Activity** sem operações e conferir a mensagem só na barra.

**Acceptance Scenarios**:

1. **Given** quatro instâncias, uma em execução, **When** o usuário olha a lista, **Then** vê
   `4 instances | 1 running | 3 stopped`, com `running` em verde.
2. **Given** a **Activity** expandida sem operações, **When** o usuário a olha, **Then** vê
   `No activity yet` só na barra do painel e os títulos das colunas sem linhas abaixo.
3. **Given** a **Activity** com operações, **When** o usuário a olha, **Then** ela fica como
   hoje.

### Edge Cases

- Redes da instância desconhecidas (configuração ilegível): **Connected network** mostra
  `Not available`, como os outros cartões quando o valor não é conhecido.
- Rede da conexão do Lima ainda em leitura: **Connected network** mostra `Not available` até o
  nome ser conhecido, sem inventar um valor.
- Nome de rede longo: o cartão não alarga a janela nem sobrepõe os vizinhos.
- Painel estreitado pelo divisor da lista: os cartões passam para 2×2 e voltam à linha ao alargar.
- Instância sem discos adicionais ou sem pastas compartilhadas: os textos atuais (`None`, ou o
  aviso de desconhecido) são mantidos.
- Janela em `800 × 600` e `1024 × 768`, temas claro e escuro: cartões, botões e colunas sem
  sobreposição nem corte.
- Nenhuma instância selecionada: o painel continua mostrando `Select an instance to see its
  details`.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Com a **Activity** expandida e sem operações, a lista do painel MUST NOT mostrar
  `No activity yet`; a mensagem MUST continuar na barra do painel e os títulos das colunas MUST
  continuar visíveis.
- **FR-002**: A contagem acima da lista MUST ser `<N> instances | <R> running | <S> stopped`, com o
  mesmo separador das linhas das instâncias e com `running` em verde.
  - Nota de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): substitui o FR-008 da
    [028](../028-instance-list-usage/spec.md), que usava o separador `·`.
- **FR-003**: O painel de detalhes MUST mostrar um 4º cartão, **Connected network**, ao lado de
  **Allocated CPUs**, **Allocated memory** e **Allocated disk**.
- **FR-004**: O valor de **Connected network** MUST ser o nome da rede da conexão do Lima (`eth0`):
  `Default` para a rede padrão (user-mode) ou o nome da rede `user-v2`; com redes além da conexão do
  Lima, MUST acrescentar ` +N`, sendo `N` o número dessas redes.
- **FR-005**: Quando a rede da conexão do Lima não for conhecida, **Connected network** MUST
  mostrar `Not available`.
- **FR-006**: Os botões **Shell**, **Console**, **Display** e **CLI** MUST ficar logo abaixo dos
  cartões e acima das abas, fora do quadro das abas, com a mesma ordem, disponibilidade, motivos de
  indisponibilidade e acesso pelo teclado de hoje.
- **FR-007**: Na aba **Storage**, **Root disk** MUST mostrar `Boot | /`.
- **FR-008**: Na aba **Storage**, a 1ª linha MUST conter **Root disk**, **Snapshots** e **Shared
  folders**, nessa ordem, e a 2ª linha MUST conter **Additional disks**.
- **FR-009**: Os textos de discos adicionais, snapshots e pastas compartilhadas e a contagem de
  discos no título da aba MUST permanecer como hoje.

- **FR-010**: Os quatro cartões MUST ficar em uma linha quando couberem na largura do painel e em
  duas linhas de dois quando não couberem, sem cortar títulos nem valores curtos.
- **FR-011**: Com a **Activity** recolhida, tudo acima de **Instance information** MUST caber sem
  rolagem em `800 × 600` e `1024 × 768`. Em `800 × 600` com a **Activity** aberta, o painel MAY
  rolar até 90 px, sem nada ficar inacessível.

- **FR-012**: O espaço vertical entre os cartões, os botões, o quadro das abas e **Instance
  information** MUST ser o mesmo.

- **FR-013**: **Shell**, **Console**, **Display** e **CLI** MUST ter a mesma largura e o mesmo vão
  dos cartões, alinhados em colunas com eles; com os cartões em 2×2, cada cartão MUST ocupar a
  largura de dois botões.

- **FR-014**: Os blocos da janela principal MUST ficar a 8 px uns dos outros e das margens do seu
  lado do divisor: o painel de detalhes e a coluna da lista (**New instance**, contagem e lista).
- **FR-015**: Nos quatro cartões, o título MUST ter tamanho 10 e o valor MUST ter tamanho 16, em
  negrito.

### Non-Functional Requirements

- **NFR-001 (Consistency)**: Informações equivalentes MUST usar o mesmo separador (` | `) e o mesmo
  formato.
- **NFR-002 (Layout)**: Em `800 × 600` e `1024 × 768`, nos temas claro e escuro, nenhum texto ou
  botão da janela principal MUST ser cortado ou sobreposto.
- **NFR-003 (Cost)**: O cartão **Connected network** MUST usar só o que a aplicação já lê do Lima,
  sem nova consulta.

### Key Entities

- **Connected network**: nome da rede da conexão do Lima e número de redes adicionais de uma
  instância, ou desconhecido.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A janela principal não mostra nenhuma mensagem repetida na **Activity** vazia.
- **SC-002**: 100% das informações equivalentes da janela principal (contagem, linhas, discos)
  usam o separador ` | `.
- **SC-003**: Com uma instância selecionada, o usuário identifica CPUs, memória, disco e rede
  conectada sem trocar de aba, e alcança **Shell**, **Console**, **Display** e **CLI** com qualquer
  aba aberta.
- **SC-004**: `make verify` aprovado, com SonarQube `PASSED`, e janela principal sem corte nem
  sobreposição em `800 × 600` e `1024 × 768`, nos temas claro e escuro.

## Assumptions

- O Lima não informa nome nem ponto de montagem do disco raiz; `Boot` e `/` identificam o disco de
  inicialização montado na raiz do convidado.
- A rede da conexão do Lima e as redes adicionais são as que a aba **Network** já mostra.

## Out of Scope

- Barra superior, ícones de ação, linhas da lista e aba **Network**, além do que está acima.
- Diálogos (**New instance**, **Edit**, **Clone**, **Snapshots**, **Disks**, **Networks** e
  demais), tratados em especificações próprias.
- Mudanças de cores, tema ou ícones.
