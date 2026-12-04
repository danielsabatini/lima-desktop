# Implementation Plan: Instance List Usage Summary

**Branch**: `028-instance-list-usage` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Reaproveitar o consumo no host por instância da `024` e a medição do diretório da `022` para calcular, a cada ciclo do host, os percentuais de CPU, memória e armazenamento de cada instância em execução, e exibi-los na lista com barras coloridas por nível, além da contagem de instâncias acima da lista.

## Technical Context

- **Language/Version**: Go 1.27
- **Primary Dependencies**: Fyne v2.8.3 e biblioteca padrão — sem dependências novas
- **Storage**: somente em memória
- **Testing**: cálculo e estado em `internal/inventory`; níveis de cor, faixa da lista, contagem e encaixe em `internal/ui`; `make verify`
- **Target Platform**: Linux AMD64 validado; nas plataformas sem atribuição de processos, CPU e memória ficam `—`
- **Project Type**: Aplicação desktop
- **Constraints**: sem SSH, sem privilégios, sem novo temporizador

## Constitution Check

| Principle | Obligation | Before Research | After Design | Evidence |
|---|---|---|---|---|
| I — Security by Design | Nenhuma fonte nova; leituras já validadas da `022`/`024` | Conforme | Conforme | [research.md](research.md) (R1, R2) |
| II — Simplicity & Additive Evolution | Reusa atribuição de processos, `AllocatedDirSize`, `usageBar`; zero dependências | Conforme | Conforme | [research.md](research.md) |
| III — Idiomatic Go | Função pura `ComputeInstanceUsage`; estado protegido pelo mutex existente | Conforme | Conforme | [data-model.md](data-model.md) |
| IV — Native Lima Integration | Configuração das instâncias vinda de `limactl list --json` | Conforme | Conforme | — |
| V — Operational Robustness & Resilience | Valores desconhecidos como `—`; base descartada ao desabilitar; limite de 100% | Conforme | Conforme | [spec.md](spec.md) (Edge Cases) |
| VI — Quality & Testability | Testes antes do código; `-race`; cobertura >= 80% no código novo; SonarQube `PASSED` | Conforme | Conforme | [tasks.md](tasks.md) |
| VII — UX & Portability | `800 × 600` e `1024 × 768` claro/escuro; cores do tema; seleção e foco preservados | Conforme | Conforme | [contracts/ui.md](contracts/ui.md) |
| VIII — Spec-Driven Development | Spec `028` aprovada em 2026-12-04 | Conforme | Conforme | [spec.md](spec.md) |
| IX — Language & Documentation | UI em inglês; artefatos em pt-BR; `README.md`, `CHANGELOG.md` e `docs/learning/028-instance-list-usage.md` | Conforme | Conforme | Project Structure |

## Project Structure

```text
internal/inventory/
├── monitoring_instance_usage.go       # InstanceUsage, ComputeInstanceUsage
├── monitoring_instance_usage_test.go
└── monitoring.go                      # mapas por instância, RecordInstanceDiskUsage, InstanceUsage
internal/ui/
├── monitoring_card.go                 # usageLevel, níveis do usageBar, miniUsage
├── instance_list.go                   # faixa de uso por linha e contagem
├── monitoring_loop.go                 # medição dos diretórios e atualização da lista
├── window.go                          # rowState com uso; contagem acima da lista
└── *_test.go
```

## Complexity Tracking

Nenhuma violação da constituição.
