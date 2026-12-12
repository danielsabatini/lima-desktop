# Implementation Plan: Instance Graphical Display

**Branch**: `015-instance-display` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

## Summary

Opção **Graphical display (VNC)** no **Edit** (`limactl edit --set '.video.display="vnc"'`), botão
**Display** que abre o `remote-viewer` autenticado por um arquivo de conexão privado, habilitação por
pré-requisitos (ligada, VNC configurado, sessão ativa, visualizador instalado) e avisos de convidado
sem driver de vídeo e de resolução.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas); `remote-viewer` no computador
- **Testing**: `go test -race`, testes de UI em 800 × 600 e 1024 × 768, integração no Lima 2.0.0 e
  2.3.0, validação na `debian-13-gui`, `make verify`
- **Target Platform**: Linux AMD64

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Somente `127.0.0.1`; senha fora de argumentos, logs e interface; arquivo 0600 em diretório 0700 apagado | Conforme | Conforme | R3, R4 |
| II — Simplicity | Um modo (VNC), um visualizador; reaproveita **Edit**, consulta ao convidado e padrão do **Console** | Conforme | Conforme | R1 |
| III — Idiomatic Go | Funções pequenas por camada | Conforme | Conforme | — |
| IV — Native Lima Integration | `limactl edit --set`, listagem; arquivos da sessão VNC justificados | Conforme | Conforme | R2, R3; justificativa documentada da leitura de `vncdisplay` e `vncpassword` em [research.md](research.md) (R3) |
| V — Robustness | Revalidar antes, confirmar pela listagem; leitura validada dos arquivos | Conforme | Conforme | R2, R3 |
| VI — Quality | Testes antes, integração 2.0.0/2.3.0, `make verify` | Conforme | Conforme | tasks.md |
| VII — UX & Portability | Protótipo; 800 × 600 e 1024 × 768; código de plataforma isolado | Conforme | Conforme | — |
| VIII — SDD | Fluxo completo | Conforme | Conforme | — |
| IX — Docs | Nota de aprendizado, README, CHANGELOG | Conforme | Conforme | — |

## Project Structure

```text
internal/lima/list.go               # Instance.Display, Instance.DisplayActive
internal/lima/edit.go               # EditRequest.Display → --set=.video.display
internal/lima/display.go            # DisplaySession (leitura validada), DisplayCommand, GuestGraphics
internal/lima/display_test.go
internal/lima/display_integration_test.go
internal/platform/viewer.go         # FindViewer, OpenViewer (arquivo .vv privado)
internal/platform/viewer_test.go
internal/inventory/availability.go  # ActionDisplay e motivos
internal/inventory/editing.go       # BuildEditRequest/ConfirmEdit com Display
internal/inventory/guests.go        # driver de vídeo do convidado
internal/ui/app.go                  # Services.OpenDisplay, HasViewer
internal/ui/actions.go              # botão Display
internal/ui/edit_dialog.go          # opção Graphical display (VNC)
internal/ui/instance_notes.go       # avisos
internal/ui/window.go               # openDisplay
cmd/lima-desktop/main.go
```

## Complexity Tracking

Nenhuma violação da constituição. O Princípio IV admite arquivos internos do Lima com justificativa
documentada, e a da sessão VNC está em [research.md](research.md) (R3). A classificação original
do Before Research foi substituída por "Conforme", e a linha abaixo fica apenas como registro
informativo da justificativa (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| Ler `vncdisplay` e `vncpassword` (arquivos do Lima, Princípio IV) | Única fonte da sessão VNC (R3) | Pedir a senha ao usuário adiciona atrito; não há comando do Lima |
