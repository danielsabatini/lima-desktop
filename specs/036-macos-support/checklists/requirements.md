# Specification Quality Checklist: macOS Support

**Purpose**: Validate specification completeness and quality before proceeding to planning

**Created**: 2026-12-10

**Feature**: [spec.md](../spec.md)

## Content Quality

- [x] No implementation details (languages, frameworks, APIs)
- [x] Focused on user value and business needs
- [x] Written clearly in Brazilian Portuguese with titles and identifiers in English (Principle IX)
- [x] All mandatory sections completed

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous
- [x] Success criteria are measurable
- [x] Success criteria are technology-agnostic (no implementation details)
- [x] All acceptance scenarios are defined
- [x] Edge cases are identified (Lima outside the Finder `PATH`, mixed drivers, missing QEMU, stale PID files, shortcuts, last window, Lima 2.0.0, closing the native `vz` window)
- [x] Scope is clearly bounded (Apple Silicon only; Windows and Linux ARM64 out of scope)
- [x] Dependencies and assumptions identified

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria
- [x] User scenarios cover primary flows
- [x] Feature meets measurable outcomes defined in Success Criteria
- [x] No implementation details leak into specification

## Notes

- As decisões de escopo (macOS como plataforma principal; somente recursos nativos, sem emulação;
  Console e Display por driver; recursos exclusivos do macOS fora desta entrega; somente Apple
  Silicon; publicação oficial fora desta entrega) foram tomadas com o responsável em 2026-12-10 e
  registradas em **Clarifications**.
- O comportamento da janela gráfica nativa do `vz` ao ser fechada e a forma segura de abrir o
  visualizador VNC nativo são questões técnicas, a confirmar no `research.md`; os requisitos já
  definem o resultado esperado em cada caso.
- A spec cita nomes de drivers (`vz`, `qemu`, `krunkit`), `limactl` e `LIMACTL` porque são
  conceitos do domínio do Lima visíveis ao usuário, como nas specs anteriores.
- Items marked incomplete require spec updates before `/speckit.clarify` or `/speckit.plan`.
- Especificação aprovada pelo responsável em 2026-12-10 (`Status: Approved`).
