# Research: Instance Rename

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-01 com os binários oficiais do Lima **2.0.0** e **2.3.0** em
`LIMA_HOME` temporário.

## R1. `limactl rename` Behaviour and Edit Flags

- **Finding**: Nas duas versões (2.0.0 e 2.3.0):
  - `limactl rename -- <old> <new>` renomeia uma instância desligada preservando recursos e
    montagens.
  - `limactl rename [--cpus=<n>] [--memory=<n>] [--disk=<n>] [--mount-none | --mount-only=<home>] -- <old> <new>`
    aplica a renomeação e todas as alterações de edição em uma única chamada atômica.
  - Recusa o mesmo nome (`new instance name ... must be different`), recusa nome existente e
    recusa instâncias ligadas.
  - **Descoberta de segurança**: nas duas versões, renomear uma instância com `protected: true`
    retorna código 0 mas **remove silenciosamente a proteção** (`protected: false`).
- **Decision**:
  - Estender `lima.EditRequest` com `NewName string` (vazio = `limactl edit`; preenchido e
    diferente de `Name` = `limactl rename`), reutilizando a mesma validação de recursos/montagens
    e montagem de flags da spec 006.
  - Bloquear a alteração de nome enquanto `instance.Protected == true` (tanto no diálogo quanto na
    revalidação antes da execução em `inventory.CheckAction` para `ActionRename`), exigindo
    **Unprotect** antes para nunca perder proteção silenciosamente (Pilar 1 — Segurança).

## R2. Confirming a Rename Across Two Names

- **Finding**: `inventory.Tracker.confirm` hoje olha apenas `request.Name` (o nome antigo). Em um
  `Rename`, o sucesso observado na nova listagem significa:
  1. `<old>` **não aparece mais** na listagem; e
  2. `<new>` **aparece** na listagem (e, se recursos ou compartilhamento também mudaram, apresenta
     os valores editados esperados!).
- **Decision**:
  - Adicionar `TargetName string` opcional em `inventory.Request` (e `Operation.TargetName`) para
    identificar o novo nome quando `Action == ActionRename`.
  - Na revalidação pré-execução (`execute`), conferir no snapshot recém-observado que `TargetName`
    **ainda não existe** na lista de instâncias (além das checagens de `CheckAction(..., ActionRename)`
    e `RecheckEdit`).
  - Na confirmação pós-execução (`confirm`), passar o conjunto completo de instâncias (ou verificar
    `!oldFound && newFound && confirmNew(newInstance, true)`): só marcar `StateSucceeded` quando
    `<old>` sumiu e `<new>` surgiu com os valores esperados!
  - Na UI (`window.go`), ao concluir `ActionRename` com `StateSucceeded`: se `<old>` estava
    selecionada, selecionar automaticamente `<new>`, e esquecer estado transitório de `<old>`
    (evitando aviso falso de `"Instance <old> no longer exists"`!).
