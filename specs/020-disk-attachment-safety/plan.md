# Implementation Plan: Disk Attachment Safety

**Branch**: `020-disk-attachment-safety` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Regras puras em `inventory` para anexar discos (um disco por instância e limite de nome antes do
Lima 2.3.0) e para o **Clone**, usadas pela interface e pela revalidação do rastreador.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Storage**: nenhum
- **Testing**: `go test -race`, testes de UI, integração existente, `make verify`
- **Target Platform**: Linux AMD64
- **Project Type**: Aplicação desktop

## Constitution Check

| Principle | Obligation | Result | Evidence |
|---|---|---|---|
| I — Security by Design | Falhar de forma segura com dados desconhecidos | Conforme | R1, R2 |
| II — Simplicity | Reaproveitar disponibilidade e revalidação | Conforme | R2, R3 |
| IV — Native Lima Integration | Nenhum comando novo; versão detectada | Conforme | R1 |
| V — Robustness | Revalidação antes de executar | Conforme | R3 |
| VI — Quality | Testes antes do código, `make verify` | Conforme | tasks.md |
| IX — Docs | README, CHANGELOG, nota de aprendizado | Conforme | tasks.md |

## Project Structure

```text
internal/inventory/disks.go         # limite de nome e regra de anexo
internal/inventory/availability.go  # Clone com discos adicionais
internal/inventory/disk_operations.go, operations.go  # revalidação do anexo
internal/ui/edit_dialog.go          # discos indisponíveis e compartilhados
internal/ui/disk_forms.go           # limite de nome em New disk
internal/ui/instance_notes.go, details_view.go, window.go  # avisos
```

## Complexity Tracking

Nenhuma violação.
