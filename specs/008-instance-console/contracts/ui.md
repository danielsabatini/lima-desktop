# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Complementa os contratos da [006](../../006-instance-editing/contracts/ui.md) e da
[007](../../007-instance-shell/contracts/ui.md). Textos da interface em inglês.

## Action Bars and Console Button

Layout aprovado em 2026-11-30:

- **Barra superior de ações** (acima dos cartões de recursos): somente ícones, com
  **Protect / Unprotect**, **Edit** e **Delete** à esquerda (abaixo do nome da instância) e
  **Start**, **Stop**, **Restart** à direita (abaixo do indicador de estado, padronizando com os
  controles à direita na lista). O cadeado de **Protect / Unprotect** mostra o estado atual
  (fechado quando protegida, aberto quando desprotegida). Cores quando ativos (conforme
  [contrato visual](../../002-visual-identity/contracts/visual.md)):
  - **Start**: verde-azulado (`Success`);
  - **Stop**: âmbar (`Warning`);
  - **Restart**: amarelo (`Restart` / `ForegroundOnRestart`);
  - **Delete**: vermelho (`Error`);
  - **Protect / Unprotect** e **Edit**: cor neutra do tema (`Button`).
- **Barra de acesso e CLI** (na base do quadro de detalhes, abaixo de **Directory**): três botões
  de largura igual, com ícone e texto mantidos, na ordem **Shell**, **Console**, **CLI**.
  **Directory** ocupa a largura inteira acima dos botões.
- Disponibilidade de **Console**: controlada por `inventory.CheckAction(..., lima.ActionConsole)`.
  - VM `Stopped`: `"Not available while the instance is Stopped"` (agrupado com as demais ações que
    compartilham o mesmo motivo).
  - Driver diferente de `qemu`: `"Serial console is only available for QEMU instances"`.
  - Instância `qemu` ligada (ou iniciando) sem `serial.sock`:
    `"Serial console is not available for this instance"`.
  - Durante `Start`, `Restart` ou `Stop` ativo com `serial.sock` presente: **Console** fica habilitado.

## CLI Dialog

- `CLI commands for <name>` inclui a seção **Console** com o comando `socat` oficial do Lima e
  botão **Copy** quando a instância for `qemu` com diretório e nome válidos.

## Activity

- Ação: `"Console"`.
- Em andamento: `"Launching console…"`.
- Concluída localmente: `"Terminal launched"` (mesma constante `inventory.TerminalLaunched`).
- Falha no lançamento do terminal: revela a **Activity**, explica o erro e sugere
  `"Copy the command from CLI and run it in your terminal"`.
