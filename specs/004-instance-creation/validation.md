# Validation: Instance Creation

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

Registro da validação em 2026-11-30, no ambiente de referência (Linux AMD64, Lima 2.3.0).

## Methods

| Code | Meaning |
|---|---|
| **Auto** | Teste automatizado ou imagem gerada pela aplicação, com Lima simulado |
| **Integration** | Teste com o `limactl` real 2.0.0 e 2.3.0, em diretórios temporários |
| **Manual** | Conferido pelo responsável na janela, com o Lima real |

## Quality Gates

`make verify` aprovado: lint sem issues, testes com `-race`, integração no Lima 2.0.0 e 2.3.0,
`govulncheck` sem vulnerabilidades e quality gate do SonarQube. O teste de ciclo de vida, que liga
uma máquina e confere as etapas do início e do reinício, passou nas duas versões; ele é opcional
(`LIMA_DESKTOP_IT_LIFECYCLE=1`) e foi executado antes da inclusão da proteção.

## Adjustments After the First Approval

Em 2026-11-30, após a primeira integração, o responsável pediu e aprovou: o cadeado mostrando o
estado da instância; os motivos e problemas movidos para a área "Instance information", distinta da
"Activity"; e avisos sobre pastas alcançadas, recursos, recuperação e convidados Windows e FreeBSD,
sem repetir informações de outras telas. `make verify` aprovado sobre o código final.

## Observed Durations

Medidas pelo log da aplicação no host de referência: exclusão em 1 s; desligamento de Linux entre 2
e 5 s; criação com imagem em cache em 1 s; com download, de 20 s a 64 s em imagens de Linux de 0,3 a
1,2 GiB.

## Scenarios

O responsável acompanhou a criação, o início, a exclusão e a área de atividade com o Lima real,
pediu ajustes durante a validação e aprovou o conjunto em 2026-11-30.

| Scenario | Method | Result |
|---|---|---|
| US1 Criar a partir de um modelo | Auto, Integration, Manual | Aprovado |
| US2 Recursos e limites | Auto, Integration, Manual | Aprovado |
| US3 Compartilhar a pasta pessoal e ligar | Auto, Integration, Manual | Aprovado |
| US4 Aviso de lista desatualizada | Auto | Aprovado |
| US5 Etapas das operações | Auto, Integration, Manual | Aprovado, após passar a uma linha por etapa e três linhas visíveis |
| US6 Proteção contra exclusão | Auto, Integration, Manual | Aprovado |
| Cadeado conforme o estado e motivo com a solução | Auto, Manual | Aprovado em ajuste posterior |
| Área "Instance information" | Auto, Integration, Manual | Aprovado em ajuste posterior |
| Janela de 800 × 600 e 1024 × 768 | Auto | Aprovado |

## Success Criteria

| Criterion | Evidence | Result |
|---|---|---|
| SC-001 Criar informando apenas o nome | Uso manual; a janela abre com os demais campos preenchidos | Atendido |
| SC-002 Sem acesso a pastas com os padrões | Integração com um modelo que compartilha uma pasta com escrita | Atendido |
| SC-003 Dados informados iguais aos escolhidos | Integração | Atendido |
| SC-004 Entradas inválidas não criam | Testes do comando, dos limites e da janela | Atendido |
| SC-005 Falhas com diagnóstico | Testes da atividade | Atendido |
| SC-006 Duas versões do Lima | Integração; no 2.0.0, a partir de um modelo local | Atendido |
| SC-007 Funcionalidades anteriores preservadas | Testes anteriores aprovados | Atendido |
| SC-008 Download visível como etapa | Integração com um servidor local | Atendido |
| SC-009 Protegida não é excluída | Integração | Atendido |

## Known Limitations

- O pacote oficial do Lima 2.0.0 não permite criar a partir dos modelos oficiais.
- Os modelos de FreeBSD não foram testados.
- O suporte a Windows é experimental no Lima. Uma instância de Windows Server foi criada pela
  aplicação em 10 min 38 s, quase todo o tempo em downloads (ISO de 7,6 GiB e drivers); o início não
  terminou em mais de 11 minutos, e o desligamento foi forçado pelo Lima após 3 minutos, porque o
  Windows não respondeu. O Windows não está validado.
- O desligamento não mostra etapas, e uma operação iniciada antes de a aplicação ser reaberta não é
  acompanhada: outra pode ser pedida sobre a mesma instância.
- As etapas dependem do texto das mensagens do Lima; versões entre 2.0.0 e 2.3.0 não foram
  verificadas, e não há porcentagem dos downloads.
- Sem tooltips: na janela mínima, o botão de proteção mostra somente o cadeado.
- A área "Instance information" pode exigir rolagem quando o conteúdo não couber.
- O local das instâncias, o formato do disco e a exclusão preservando o disco não podem ser
  escolhidos.
