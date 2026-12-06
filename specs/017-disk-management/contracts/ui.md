# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos da interface em inglês. Sem tooltips. Compatível com `800 × 600` e `1024 × 768`, nos temas
claro e escuro.

## Top Bar

- Novo botão somente ícone **Disks** (SVG original de um disco rígido) à direita, em grupo próprio
  imediatamente antes de **Refresh**, entre duas divisórias:
  `[System][Light][Dark] | [Disks] | [Refresh] [Settings] [Help]`.
- Habilitado somente quando `env.Readiness == environment.Ready`; desabilitado no carregamento e na
  tela de setup.
- Acionar com o modal **Disks** já aberto não abre segunda cópia.

## Disk Manager Modal (`Disks`)

- Diálogo modal sobre a janela principal (`680 × 500`, cabendo em `800 × 600` e `1024 × 768`).
- Título: `Disks`.
- Rodapé do modal: botão `Close` (`Esc` fecha e devolve o foco ao botão **Disks**).
- **Painel esquerdo (~220 px)**:
  - Ações no topo: botão primário `New disk` e botão compacto `Refresh` (ícone de atualização).
  - Lista de discos (ou `Reading disks…`, `No disks yet.`, ou erro redigido com `Try again`).
  - Cada linha mostra nome e resumo curto (tamanho legível, formato e indicador de estado: `In use`,
    `Locked (orphan)` ou `Unlocked`).
- **Painel direito** (alterna entre três modos):
  1. **Details** (padrão quando há disco selecionado; sem seleção mostra `"Select a disk to see its details"`):
     - Cabeçalho: nome do disco em negrito + estado (`Unlocked`, `In use` ou `Locked (orphan)`).
     - Barra de ações: `Resize`, `Unlock`, `Delete` (importância de perigo) e `CLI` (exibe comandos
       equivalentes copiáveis do disco selecionado).
     - Grade de detalhes: `Virtual size`, `Format`, `Mount point`, `Locked by` (com estado da
       instância quando travado), `Configured on` (instâncias que o referenciam em `additionalDisks`,
       ou `None`), `Directory` (redigido com `~`).
     - Quadro `Disk information`: explica motivos das ações indisponíveis e notas úteis (ex.: disco
       cresce sob demanda; `Delete` bloqueado enquanto referenciado por instâncias desligadas).
  2. **CreateForm** (acionado por `New disk`):
     - Título `New disk`, campo `Name`, campo `Size (GiB)` (padrão `10`, mínimo `1`), mensagens de
       validação inline, aviso de espaço livre quando aplicável, comando equivalente copiável,
       botões `Cancel` (volta aos detalhes) e `Create` (primário; Enter no campo não submete).
  3. **ResizeForm** (acionado por `Resize` no disco selecionado):
     - Título `Resize disk <name>`, tamanho atual, campo `New size (GiB)` (mínimo estritamente maior
       em GiB), nota `"Resizing grows the virtual disk only. Expand the filesystem inside the guest if needed."`,
       aviso de espaço livre quando aplicável, comando equivalente copiável, botões `Cancel` e
       `Resize` (primário; Enter no campo não submete).

## Confirmations (Single Overlay Above Disks Modal)

| Action | Title | Content | Buttons |
|---|---|---|---|
| Delete | `Delete disk <name>?` | Aviso de perda permanente de dados, campo para digitar exatamente `<name>` (Enter não confirma), comando `limactl disk delete <name>` copiável | `Cancel` (foco inicial), `Delete` (perigo, habilitado somente com nome exato) |
| Unlock | `Unlock disk <name>?` | Aviso de recuperação de emergência para trava órfã após parada forçada, comando `limactl disk unlock <name>` copiável | `Cancel` (foco inicial), `Unlock` (perigo) |

Ao confirmar qualquer ação (`Create`, `Resize`, `Delete`, `Unlock`), a confirmação (se houver) e o
modal **Disks** fecham para acompanhamento na **Activity**.

## Instance Edit Dialog (`Additional disks`)

- Nova seção `Additional disks` abaixo de `Graphical display (VNC)` em **Edit** (instância `Stopped`):
  - Estado de carregamento: `Reading disks…`.
  - Estado de falha: aviso redigido indicando que os discos não puderam ser lidos e que os anexos
    atuais serão preservados sem alterações.
  - Estado carregado:
    - Caixas de seleção para cada disco existente no Lima (e, ao final, quaisquer discos ainda
      referenciados no YAML que não existam mais, marcados como `<name> (missing)` para permitir
      desanexar).
    - Sem discos no Lima nem no YAML: `"No Lima disks yet. Create one in Disks first."`.
    - Nota informativa: `"New empty disks are formatted as ext4 and mounted at /mnt/lima-<name> by default."`.
  - Alterar seleções atualiza imediatamente o comando equivalente copiável e habilita `Save`.

## Instance Details / Notes

- Quando a instância possui `AdditionalDisks`, **Instance information** (`Good to know`) lista os
  discos configurados e seus pontos de montagem (ex.: `"Additional disks: data1 (/mnt/lima-data1), logs (/mnt/lima-logs)."`).

## Activity Panel

- Cabeçalhos: `Time | Type | Name | Action | Status | Duration` (+ coluna do botão de detalhes/etapas).
- Larguras fixas: `70 (Time), 68 (Type), 110 (Name), 110 (Action), Status (flex, mín. 200), 65 (Duration), 115 (Botão)`.
- `Type`: `Instance` ou `Disk`.
- `Action` e `Status` para discos:

| Action | In progress | Succeeded |
|---|---|---|
| `Create` | `Creating…` | `Created` |
| `Resize` | `Resizing…` | `Resized` |
| `Delete` | `Deleting…` | `Deleted` |
| `Unlock` | `Unlocking…` | `Unlocked` |

- Resumo recolhido (`activitySummary`): para operações de disco, prefixa `"Disk "` (ex.:
  `"Disk data1 Created"` ou `"Disk data1: …"`) para não confundir com instâncias de mesmo nome.

## Help Dialog

- A linha da barra superior passa a listar:
  `Top bar: System / Light / Dark theme  |  Disks (hard disk)  |  Refresh, Settings (gear) with Troubleshoot, Help (?)`.
