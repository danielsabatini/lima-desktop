# Quickstart: macOS Support

Roteiro de validação em um Mac Apple Silicon. Contratos em [contracts/](contracts/); regras em
[data-model.md](data-model.md).

## Prerequisites

- Pré-requisitos do macOS no [`CONTRIBUTING.md`](../../CONTRIBUTING.md): Xcode Command Line Tools,
  Go 1.27, `golangci-lint` 2.15.0, `govulncheck` 1.10.0, Lima e Docker com SonarQube local.
- Para os cenários `qemu`: QEMU instalado pelo contribuidor. A aplicação não o exige.
- Validação manual em um `LIMA_HOME` dedicado, para não tocar nas instâncias pessoais:

```sh
export LIMA_HOME="$PWD/.workspace/lima-home"
```

## 1. Quality Gates (FR-014, FR-015, SC-005)

```sh
make verify
```

Esperado: todos os gates aprovados, integração com Lima `2.0.0` e `2.3.0` `Darwin-arm64`,
SonarQube `PASSED`. Repetir `make check` no Linux AMD64 e conferir aprovação (FR-018).

## 2. Application Bundle (FR-016)

```sh
VERSION=0.0.0 make package-macos-app validate-macos-app
open "dist/lima-desktop_0.0.0_darwin_arm64.app"
```

Esperado: nome e ícone no Dock; **Help → About & Docs** mostra versão e `darwin/arm64`.

## 3. Finder Launch (FR-003)

Abrir o `.app` pelo Finder (sem terminal). Esperado: o diagnóstico encontra o Lima instalado pelo
Homebrew; a lista carrega.

## 4. Lifecycle with `vz` (US1, SC-001, SC-002, SC-006)

Criar uma instância com os padrões de **New instance**, iniciar, desligar, editar, clonar, criar e
aplicar snapshot, criar disco e rede, excluir. Esperado: cada operação confirmada por
`limactl list`; memória sugerida limitada pela memória do Mac. Com uma instância ligada, fechar a
aplicação: a VM continua em `limactl list` como `Running`.

## 5. Access (US2)

| Step | Expected |
|---|---|
| **Shell** em instância ligada | Terminal abre logado; nenhum arquivo `request-*` resta no diretório privado |
| **Edit** → tela gráfica em `vz` desligada, iniciar | Janela nativa do Lima abre; **Display** informa a janela |
| Fechar a janela nativa | Registrar o efeito na VM e conferir que a aplicação mostra o estado observado |
| **Console** em `vz` | Indisponível com o motivo |
| **Console** em `qemu` com `serial.sock` | Console no Terminal; `Ctrl+]` sai sem desligar a VM |
| **Display** em `qemu` com VNC | Compartilhamento de Tela conecta sem pedir senha, ou **Display** indisponível com o motivo (R8) |

## 6. Monitoring (US3, SC-003, SC-004)

Habilitar o monitoramento em **Settings → Monitoring**. Esperado: CPU e memória de **Resources** a no
máximo 10 pontos percentuais do Monitor de Atividade; taxas de disco e rede variam ao copiar um
arquivo grande; o resumo de uso aparece na lista para instâncias ligadas; nenhuma métrica mostra
zero quando não é medida.

## 7. Shortcuts (FR-013)

`Command+R` atualiza a lista; **Help → Keyboard shortcuts** mostra `Command+R`.
