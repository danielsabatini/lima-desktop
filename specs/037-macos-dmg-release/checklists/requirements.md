# Specification Quality Checklist: macOS DMG Release

**Purpose**: Validate specification completeness and quality before proceeding to planning

**Created**: 2026-12-10

**Feature**: [spec.md](../spec.md)

## Content Quality

- [ ] No implementation details (languages, frameworks, APIs)
- [x] Focused on user value and business needs
- [x] Written clearly in Brazilian Portuguese with titles and identifiers in English (Principle IX)
- [x] All mandatory sections completed

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous
- [x] Success criteria are measurable
- [ ] Success criteria are technology-agnostic (no implementation details)
- [x] All acceptance scenarios are defined
- [x] Edge cases are identified (Gatekeeper quarantine, unmounting on failure, `dev` version, non-macOS hosts, volume name, partial release, leftover `.dmg`)
- [x] Scope is clearly bounded (Out of Scope section; Apple Silicon only; no notarization)
- [x] Dependencies and assumptions identified

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria
- [x] User scenarios cover primary flows
- [x] Feature meets measurable outcomes defined in Success Criteria
- [ ] No implementation details leak into specification

## Notes

- Os dois itens de "implementation details" ficam desmarcados de propósito: a funcionalidade **é** o
  pipeline de release, então a spec cita `Cosign`, `SHA256SUMS.txt`, `hdiutil`-style montagem e
  `contents: read`, como a spec [034](../../034-release-management/spec.md) já faz. Os requisitos
  descrevem o resultado verificável (o que o usuário confere), e a escolha das ferramentas fica no plano.
- Decisão do responsável em 2026-12-10, registrada em **Clarifications**: sem assinatura Developer ID e
  sem notarização nesta entrega.
- **Aprovado ao seguir para o plano** (Assumptions): SBOM e `.sigstore.json` por plataforma, o que leva a
  release de 5 para 8 arquivos. O responsável já decidiu manter os arquivos atuais da release
  (2026-12-10); esta spec só acrescenta os equivalentes do `.dmg`.
- O passo exato do usuário no Gatekeeper do macOS 27 **não foi verificado** e a spec não o afirma: ele
  é confirmado na validação, com um `.dmg` real baixado pelo navegador.
- Items marked incomplete require spec updates before `/speckit.clarify` or `/speckit.plan`.
- Especificação aprovada pelo responsável em 2026-12-10 (`Status: Approved`), ao pedir que o plano seguisse.
