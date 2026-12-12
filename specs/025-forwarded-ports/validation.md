# Validation: Forwarded Ports

**Feature**: [spec.md](spec.md)

## Automated Checks

`make verify` aprovado em 2026-12-03, em 223 s, depois dos ajustes finais da aba **Network** e da
tipografia das abas de detalhes (`T009` e `T010`): formatação (`gofmt`), `go vet` (Linux, macOS e
Windows), `golangci-lint` (`0 issues`), testes unitários e de UI (com `-race` em `internal/lima`,
`internal/inventory` e demais pacotes de concorrência), testes de integração no Lima **2.0.0** e
**2.3.0**, `govulncheck` sem vulnerabilidades conhecidas e SonarQube **PASSED** (cobertura do código
novo **92,2%**, duplicação **0,30%**, **0** apontamentos abertos).

- Na primeira análise, o SonarQube apontou complexidade cognitiva acima de 15 em
  `TestPortForwardsLifecycleAndDeduplication` (`internal/inventory/ports_test.go`, 19 > 15). O teste
  foi dividido em `TestPortForwardsOrderingAndDeduplication` e
  `TestPortForwardsStoppingRecoveryAndExiting`, mantendo 100% das asserções, e a análise seguinte foi
  aprovada.
- Testes de contrato em `internal/lima/watch_test.go` cobrem a fixture real anonimizada do Lima 2.3.0
  (`internal/lima/testdata/v2.3.0/watch-ports.jsonl`), remoção de sequências ANSI CSI e caracteres de
  controle, redação da pasta pessoal (`~`) e descarte de protocolos/tipos inválidos.
- Testes concorrentes (`-race`) em `internal/inventory/ports_test.go` cobrem idempotência,
  deduplicação dual-stack IPv4+IPv6, limpeza em `exiting`/`Reset`, recuperação de `failed`, ordenação
  determinística e detecção de exposição fora de loopback.
- Testes de UI em `internal/ui/details_ports_test.go` cobrem atualização ao vivo via `watch`,
  falhas, aviso de exposição LAN em **Instance information**, `Not running`, `None`, fallback
  `Shown from Lima 2.1.0` no Lima 2.0.0 e encaixe com 30 portas em `800 × 600` e `1024 × 768`, nos
  temas claro e escuro.

## Manual Validation

Pendente: conferência pelo responsável na janela real usando o [roteiro](quickstart.md).

> Nota de encerramento de 2026-12-11 ([038](../038-docs-consistency-review/spec.md)): não há evidência
> registrada da conferência na janela real; a pendência continua aberta. O comportamento automatizado
> continua coberto pelos testes listados em [Automated Checks](#automated-checks), inclusive o encaixe
> em `800 × 600` e `1024 × 768` nos temas claro e escuro.
