# Validation: Long Operations

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

Registro da validação em 2026-11-30, no ambiente de referência (Linux AMD64, Lima 2.3.0).

## Methods

| Code | Meaning |
|---|---|
| **Auto** | Teste automatizado com Lima simulado |
| **Integration** | Teste com o `limactl` real 2.0.0 e 2.3.0, em diretórios temporários |
| **Manual** | Conferido pelo responsável na janela, com o Lima real (`lab-1`) |

## Quality Gates

`make verify` aprovado: lint sem issues, testes com `-race`, integração no Lima 2.0.0 e 2.3.0,
`govulncheck` sem vulnerabilidades e quality gate do SonarQube. `TestIntegrationLifecycle` com
reconhecimento via `watch` (2.3.0) e etapas reais de `Stop` (2.0.0 e 2.3.0) também aprovado.

## Scenarios

| Scenario | Method | Result |
|---|---|---|
| US1 Início e desligamento pelo terminal e ao reabrir | Auto, Integration, Manual | Aprovado |
| US1 Aviso na barra superior para Lima anterior ao 2.1.0 | Auto | Aprovado |
| US2 Etapas do Stop e desligamento forçado | Auto, Integration, Manual | Aprovado |
| US3 Stop durante um início e resultado Interrupted | Auto, Manual | Aprovado |

## Success Criteria

| Criterion | Evidence | Result |
|---|---|---|
| SC-001 Operação externa na Activity em até 5 s | `TestIntegrationLifecycle` e uso manual | Atendido |
| SC-002 Apenas Stop disponível durante início reconhecido | `TestRecognizedStartAppearsAndFinishes`, `TestStopIsAllowedWhileStarting` | Atendido |
| SC-003 Desligamento forçado como etapa e alerta nas duas versões | `TestProgressOfAShutdown`, `TestForcedShutdownEndsAsForced`, `TestForcedShutdownShowsWarning` | Atendido |
| SC-004 Funcionalidades anteriores preservadas | Todos os testes anteriores aprovados em `make verify` | Atendido |

## Known Limitations

- No Lima 2.0.0, operações iniciadas fora da janela não são reconhecidas (avisado na barra
  superior); o comportamento do 2.1.0 e 2.2.0 quanto aos eventos do `watch` foi verificado em
  máquina temporária, mas sem fases numeradas de boot.
- O desligamento forçado real leva 3 minutos e foi validado manualmente e por testes unitários; na
  integração automatizada foram verificadas as etapas do desligamento normal.
