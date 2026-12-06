# Contract: Desktop Integration

**Feature**: [../spec.md](../spec.md) (FR-015 a FR-015b) | **Research**: [../research.md](../research.md)

Integração opcional, somente Linux, executada pelo usuário.

## Commands

| Command | Effect |
|---|---|
| `make install-icon` | Grava os dois arquivos abaixo e imprime os caminhos |
| `make uninstall-icon` | Apaga somente os arquivos gravados por este projeto e imprime os caminhos |

## Files

`DATA` é `$XDG_DATA_HOME`, quando absoluto; senão, `$HOME/.local/share`.

| File | Content |
|---|---|
| `DATA/applications/lima-desktop.desktop` | Atalho com `NoDisplay=true` |
| `DATA/icons/hicolor/scalable/apps/lima-desktop.svg` | Cópia de [icon.svg](icon.svg) |

```ini
[Desktop Entry]
Type=Application
Name=Lima Desktop
Exec=lima-desktop
Icon=lima-desktop
NoDisplay=true
X-Lima-Desktop-Managed=true
```

O identificador da aplicação é `lima-desktop`, igual ao nome do arquivo do atalho.

## Rules

- Sem privilégios de administrador; nada fora de `DATA`.
- A instalação não sobrescreve um arquivo existente que não tenha sido gravado por este projeto: o
  atalho é reconhecido por `X-Lima-Desktop-Managed=true`, e o ícone, por um comentário no SVG.
- A remoção ignora arquivos ausentes e preserva os que não reconhece.
- Quando o diretório do ícone ainda não existia, a instalação avisa: "If the task bar shows a
  generic icon, log out and back in."
- Qualquer falha encerra o comando com código diferente de zero e mensagem em inglês.
- `HOME` ausente e sem `XDG_DATA_HOME` absoluto é uma falha.
