# Validation: Activity Panel

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

Registro da validação em 2026-11-30, no ambiente de referência (Linux AMD64).

## Methods

| Code | Meaning |
|---|---|
| **Auto** | Teste automatizado ou imagem gerada pela aplicação, com Lima simulado |
| **Manual** | Conferido pelo responsável na janela, com o Lima real |

## Quality Gates

`make verify` aprovado: lint sem issues, testes com `-race`, integração no Lima 2.0.0 e 2.3.0,
`govulncheck` sem vulnerabilidades e quality gate do SonarQube.

## Scenarios

| Scenario | Method | Result |
|---|---|---|
| US1 Operações em andamento | Auto, Manual | Aprovado, após simplificar a situação para uma palavra |
| US2 Resultados e diagnóstico | Auto, Manual | Aprovado |
| US2 Histórico vazio ao reabrir | Auto | Aprovado |
| US3 Abrir, recolher e altura lembrada | Auto, Manual | Aprovado |
| US3 Divisória pelo teclado | Auto, Manual | Aprovado |
| Janela mínima de 800 × 600 | Auto, Manual | Aprovado |

## Success Criteria

| Criterion | Evidence | Result |
|---|---|---|
| SC-001 Detalhes não se movem | Teste de posição antes, durante e depois | Atendido |
| SC-002 Todas as operações visíveis | Teste com várias operações e seleções | Atendido |
| SC-003 Falhas abrem a área e oferecem diagnóstico | Testes da área e dos detalhes | Atendido |
| SC-004 50 itens e ativas preservadas | Testes do histórico com 60 operações | Atendido |
| SC-005 Escolha mantida e histórico vazio | Testes de reabertura e uso manual | Atendido |
| SC-006 Funcionalidades anteriores preservadas | Testes anteriores aprovados, com o andamento no novo lugar | Atendido |
| SC-007 Duas operações visíveis e altura mantida | Testes de altura e uso manual | Atendido |

## Known Limitations

- Para saber o motivo de uma falha ou de um alerta, é preciso abrir "Show details".
- Mudanças feitas pela CLI do Lima não entram no histórico.
- Quando uma listagem demora mais de 10 segundos, a faixa "Outdated" aparece sem mensagem;
  comportamento anterior a esta funcionalidade, observado nas imagens geradas.
