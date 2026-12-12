# Validation: Instance Manager

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

Registro da validação em 2026-11-30, no ambiente de referência (Linux AMD64, Lima 2.3.0, sessão
Wayland). Os testes de integração usam também o Lima 2.0.0.

## Methods

| Code | Meaning |
|---|---|
| **Auto** | Teste automatizado, com Lima simulado ou interface sem janela |
| **Lima** | Verificação com o Lima real, sem a janela da aplicação |
| **Manual** | Executado pelo responsável na janela, com o Lima real |

## Quality Gates

| Check | Result |
|---|---|
| `make verify` | Aprovado: lint sem issues, `govulncheck` sem vulnerabilidades, quality gate "Sonar way" aprovado |
| Coverage | 92,1% no código novo; 90,2% no total |
| SonarQube | 0 issues, 0 security hotspots, 0% de duplicação |
| Integration, Lima 2.0.0 e 2.3.0 | Aprovados, inclusive o ciclo de vida com uma instância descartável |
| Fixtures | Revisadas: sem usuário, máquina, chaves ou endereços reais; segredos são marcadores fictícios |

## Scenarios

| Scenario | Method | Result |
|---|---|---|
| US1.1 Inventário igual ao do Lima | Manual | Aprovado |
| US1.2 `limactl` fora do `PATH` | Lima | Aprovado: `SetupRequired`, orientação oficial e "Check again" |
| US1.3 `LIMA_HOME` vazio | Lima | Aprovado: estado `Empty` |
| US2.1 Start | Manual, Lima | Aprovado |
| US2.2 Cancelar o Stop | Manual | Aprovado |
| US2.3 Confirmar o Stop | Manual, Lima | Aprovado |
| US2.4 Segunda ação durante uma operação | Manual | Aprovado |
| US2.5 Copiar o comando da CLI | Manual | Aprovado |
| US3.1 Detalhes | Manual | Aprovado |
| US3.2 Instância protegida | Manual, Lima | Aprovado |
| US3.3 Exclusão com o nome | Manual, Lima | Aprovado |
| US4.1 Mudança externa | Manual, Lima | Aprovado |
| US4.2 Fechar com instância em execução | Manual | Aprovado |
| US4.3 Fechar durante uma operação | Manual | Aprovado |
| US4.4 Segunda cópia | Manual | Aprovado: a segunda cópia encerra e a primeira janela mostra o aviso |
| Troubleshoot: abrir a pasta do log | Manual | Aprovado |
| Security: conteúdo do log | Lima | Aprovado: nenhuma ocorrência de provisionamento, parâmetros, segredos, chaves ou caminho pessoal |
| Security: permissões | Lima | Diretórios `0700` e log `0600`; socket ajustado para `0600` durante a validação, com teste |
| Teclado na janela (FR-054) | Manual | Aprovado |

## Success Criteria

| Criterion | Evidence | Result |
|---|---|---|
| SC-001 Diagnóstico do ambiente | Testes de `internal/environment`; no host: compatível, ausente, caminho inválido, versão antiga (executável simulado) e QEMU ausente | Atendido |
| SC-002 Inventários de 0, 1 e 20 | Integração nas duas versões, comparando nome, estado e recursos; exibição por testes de interface | Atendido |
| SC-003 Estado confirmado pelo Lima | Testes de `internal/inventory`, ciclo de vida real e uso manual | Atendido |
| SC-004 Interface responsiva | Teste de interface com operações retidas: seleção, atualização e outra operação | Atendido |
| SC-005 Exclusão e cancelamentos | Testes do diálogo de exclusão e das confirmações | Atendido |
| SC-006 Mudança externa em até 5 s | Integração: no máximo 1,9 s até o inventário | Atendido |
| SC-007 Reabertura | Testes do processo separado e verificação manual | Atendido |
| SC-008 Mensagens de falha | Testes das mensagens e das ações sugeridas | Atendido |
| SC-009 Indisponível nunca é zero | Testes de formatação e de decodificação | Atendido |
| SC-010 Sem dados sensíveis | Testes de redação com fixtures e inspeção do log real | Atendido |
| SC-011 Sistema convidado em até 15 s | Integração: 2,2 s em Alpine; Debian e Fedora vistos no uso manual, sem medição | Atendido |

## Defects Found During Validation

| Defect | Resolution |
|---|---|
| Socket de instância única com escrita para o grupo (protegido pelo diretório) | Permissão `0600`, com teste |
| Fechar a janela durante uma listagem registrava "listing failed" | Corrigido, com teste |

## Definition of Done

| Item | Result |
|---|---|
| Objetivo, escopo e critérios de aceitação | Atendidos: cenários e critérios acima |
| Quality gates | Aprovados com `make verify` |
| Contratos e comportamentos existentes | Não se aplica: primeira funcionalidade |
| Requisitos de segurança | Atendidos |
| Documentação e `CHANGELOG.md` | Atualizados |
| Apto ao uso | Sim, em Linux AMD64, executado a partir do código |

## Open Items

- A integração contínua (`.github/workflows/ci.yml`) nunca foi executada: o repositório ainda não
  tem servidor remoto.
  - Nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md): o arquivo foi removido sem
    spec pelo commit `22df13e` ("ci: remove GitHub Actions workflow", 2026-11-30). Os gates
    vigentes são o `make verify` local (`CONTRIBUTING.md` e `Makefile`) antes de cada integração e
    o job de validação do `.github/workflows/release.yml`
    ([034](../034-release-management/spec.md)), que executa `make check` nas tags.
- No host de referência, a biblioteca da NVIDIA para Wayland não inicializa, e a janela é desenhada
  por software. É um problema dos pacotes do sistema, reproduzido fora da aplicação.
  `FYNE_PLATFORM=x11` contorna o problema. Em 2026-11-30, o responsável decidiu manter como está.
- O problema de teclado com o método de entrada do sistema (`fcitx5`), antes adiado, foi encerrado em
  2026-11-30: o responsável o considerou não relevante.
