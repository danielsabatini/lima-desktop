# Specification Quality Checklist: macOS DMG Release

**Purpose**: Verificar a completude e a qualidade da especificação antes do planejamento.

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

- Os itens sobre detalhes de implementação e critérios independentes de tecnologia têm exceções
  explícitas: a entrega amplia um contrato de release existente ([034](../../034-release-management/spec.md))
  que exige `Cosign`, `SHA256SUMS.txt`, atestação GitHub e gates de qualidade específicos. A ferramenta
  de montagem e a divisão dos jobs ficam no plano.
- Decisão do responsável em 2026-12-10, registrada em **Clarifications**: sem assinatura Developer ID e
  sem notarização nesta entrega.
- O plano usa o conjunto de 8 assets de **Clarifications**: preserva os 5 arquivos atuais e
  acrescenta o `.dmg`, sua assinatura Cosign e seu SBOM.
- O passo exato do usuário no Gatekeeper do macOS 27 **não foi verificado** e a spec não o afirma: ele
  deve ser confirmado antes da primeira publicação com `.dmg`, com um download pelo navegador.
- Especificação aprovada pelo responsável em 2026-12-10 (`Status: Approved`), ao pedir que o plano seguisse.
