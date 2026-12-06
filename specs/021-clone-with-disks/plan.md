# Implementation Plan: Clone with Additional Disks

**Branch**: `021-clone-with-disks` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

## Summary

Copiar os discos adicionais com `limactl disk import` antes de `limactl clone`, trocando na cópia as
referências pelos discos novos, com revalidação, etapas na **Activity** e mensagens de recuperação.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 (sem dependências novas)
- **Testing**: `go test -race`, integração no Lima 2.3.0 (cópia) e 2.0.0 (bloqueio), `make verify`
- **Target Platform**: Linux AMD64

## Constitution Check

| Principle | Obligation | Result | Evidence |
|---|---|---|---|
| I — Security by Design | Valores validados antes de entrar nas expressões `yq`; argumentos separados | Conforme | R2 |
| II — Simplicity | Reaproveita `Client.Clone` e o rastreador | Conforme | — |
| IV — Native Lima Integration | Arquivo interno do disco lido pelo `limactl` | Exceção justificada | R1; Complexity Tracking |
| V — Robustness | Revalidação, confirmação e falhas parciais explicadas | Conforme | R4 |
| VI — Quality | Testes antes, integração, `make verify` | Conforme | tasks.md |

## Project Structure

```text
internal/lima/clone.go, clone_disks.go     # cópias, expressões e comando equivalente
internal/inventory/cloning.go              # nomes, revalidação e confirmação
internal/inventory/availability.go         # Clone liberado no Lima 2.3.0
internal/ui/clone_dialog.go                # discos no diálogo e espaço
```

## Complexity Tracking

| Item | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| Caminho interno `_disks/<disco>/datadisk` (Princípio IV) | O Lima não copia discos, e a cópia é o pedido do responsável | Copiar sem o Lima reimplementaria o Lima; bloquear o clone deixaria a cópia diferente da original |
