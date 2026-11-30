# Research: Activity Panel

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

## R1. Where the history lives

- **Decision**: O rastreador de operações (`internal/inventory`) passa a guardar, além da última
  operação de cada instância, uma lista das 50 mais recentes, em memória, com um número sequencial.
- **Rationale**: O rastreador já recebe todas as mudanças de estado; a lista é testável sem interface
  (princípios II e VI). Nada é gravado (FR-012).
- **Alternatives considered**: histórico na interface (duplicaria o estado e dependeria da ordem das
  notificações); arquivo (não pedido).

## R2. Updating the rows

- **Decision**: Uma linha por item, criada uma vez e atualizada no lugar, em uma caixa vertical com
  rolagem.
- **Rationale**: Preserva o foco e a rolagem nas atualizações de cada segundo; 50 linhas não exigem
  lista virtualizada. A lista do toolkit exige altura fixa por item, e as mensagens quebram linha.

## R3. Resizable height

- **Decision**: Uma divisória própria, arrastável e focável, e um layout que dá à área a altura
  escolhida, limitada pelo espaço da janela.
- **Rationale**: A divisória do toolkit guarda uma proporção, não uma altura, e não responde ao
  teclado (FR-018a; princípio VII).
- **Alternatives considered**: `container.NewVSplit`.

## R4. Broken while starting

- **Finding**: O Lima 2.0.0 e o 2.3.0 informam `Broken` quando o processo `hostagent` existe mas o
  socket dele ainda não responde (`pkg/store/instance.go`, função de inspeção), situação possível no
  começo de um início. Observado no uso real, seguido de sucesso.
  <https://github.com/lima-vm/lima/blob/v2.3.0/pkg/store/instance.go>
- **Decision**: A aplicação não interpreta nem esconde o estado (princípio IV): ele aparece na lista
  e nos detalhes, e o item da atividade continua como início em andamento, sem alerta, por decisão do
  responsável (FR-005).

## R5. Preferences

- **Decision**: As mesmas preferências do toolkit usadas pela funcionalidade 002.
- **Security**: valores lidos são entrada externa; altura não finita ou fora do limite é ajustada.
