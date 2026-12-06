# Validation: Instance Editing

**Feature**: [spec.md](spec.md) | **Scenarios**: [quickstart.md](quickstart.md)

## Automated Evidence

| Scenario | Evidence | Result |
|---|---|---|
| Alterar CPUs, memória e disco | `TestIntegrationEdit` com Lima 2.0.0 e 2.3.0 e `LIMA_HOME` temporário | Aprovado nas duas versões |
| Preservar montagens ao editar só recursos; ativar compartilhamento em leitura e depois desativá-lo | `TestIntegrationEdit` | Aprovado nas duas versões |
| Impedir edição sem mudança, valores inválidos e redução do disco | `TestEditDialogValidatesAndBuildsCommand`, `TestClientEditRefusesUnsafeOrEmptyInput` | Aprovado |
| Revalidar estado, disco e compartilhamentos antes de executar | `TestEditDiscardsStaleChanges` | Aprovado |
| Exibir **Edit** e **CLI** com a mesma largura e manter o aviso abaixo da caixa de seleção | `TestEditCLIButtonMatchesEditSize`, `TestEditDialogFitsWindowSizes` e captura do Fyne com dados simulados | Aprovado em 800 × 600 e 1024 × 768 |

## Quality Gates

`make verify` aprovado: formatação, vet, lint sem apontamentos, testes com `-race`, integração em
Lima 2.0.0 e 2.3.0, `govulncheck` sem vulnerabilidades encontradas e quality gate do SonarQube
aprovado. Os testes da interface alcançaram 96,5% de cobertura de instruções no pacote `internal/ui`.

## Manual Validation

O responsável testou a edição na janela nativa, confirmou que funcionou bem e aprovou a integração
na `dev`. A confirmação não detalhou quais cenários do [quickstart](quickstart.md) foram executados.
