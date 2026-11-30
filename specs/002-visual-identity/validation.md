# Validation: Visual Identity

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

Registro da validação em 2026-11-30, no ambiente de referência (Linux AMD64, KDE em sessão
Wayland).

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
| US1 Legibilidade e foco | Manual | Aprovado, após ajustar os botões indisponíveis, as bordas do tema claro e a marca de foco da lista |
| US1 Diálogos na janela mínima | Auto | Aprovado |
| US2 Paleta nos dois temas | Manual | Aprovado |
| US4 Detalhes sem rolagem | Auto, Manual | Aprovado; a janela mínima, em cada estado, foi verificada por teste |
| US4 CLI commands | Auto | Aprovado |
| US5 Escolha do tema e reabertura | Manual | Aprovado |
| US3.1 Ícone no estado vazio | Auto | Aprovado |
| US3.2 Ícone da janela após `make install-icon` | Manual | Aprovado na barra de título e, após reiniciar a sessão, na barra de tarefas |
| US3.2 Nenhum item novo no menu | Auto | O atalho tem `NoDisplay=true` e é válido; sem conferência visual do menu |
| US3.3 `make uninstall-icon` | Auto | Aprovado em diretório temporário |

## Success Criteria

| Criterion | Evidence | Result |
|---|---|---|
| SC-001 Contrastes | Teste de todos os pares do contrato nas duas variantes | Atendido |
| SC-002 Indisponíveis e foco identificáveis | Conferência do responsável | Atendido |
| SC-003 Cinco instâncias visíveis | Teste em 1024 × 640 | Atendido |
| SC-004 Sem cortes em 800 × 500 | Testes das telas e dos diálogos | Atendido |
| SC-005 Funcionalidade 001 preservada | Testes da funcionalidade anterior aprovados; o controle de comandos foi substituído conforme FR-020 | Atendido |
| SC-006 Paleta e ícone aprovados | Paleta A e ícone b | Atendido |
| SC-007 Painel sem rolagem | Teste em cada estado na janela mínima | Atendido |
| SC-008 Tema mantido | Teste e conferência do responsável | Atendido |

## Known Limitations

- Na primeira instalação do ícone, a barra de tarefas pode exigir reiniciar a sessão; o comando
  avisa.

- Com problemas reportados pelo Lima, o painel de detalhes pode rolar (FR-019).
- Na janela mínima, durante uma operação, o resumo do ambiente é truncado na barra superior.
- O foco em botões coloridos muda pouco a cor; o responsável aprovou.

## Observations

- O Lima pode reportar `Broken` por instantes enquanto uma instância liga; a aplicação mostra o que o
  Lima informa. Visto no uso real, com o início concluído com sucesso em 30 segundos.
