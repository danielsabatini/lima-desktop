# Validation: Clone with Additional Disks

**Feature**: [spec.md](spec.md)

## Automated Checks

`make verify` aprovado em 2026-12-03, incluindo a correção dos pontos de montagem:
formatação, `go vet` (inclusive
macOS e Windows), `golangci-lint` sem apontamentos, testes com `-race`, integração com Lima
2.0.0 e 2.3.0, `govulncheck` sem vulnerabilidades conhecidas e SonarQube **PASSED**.

- A integração com Lima 2.3.0 compara os bytes dos discos QCOW2 e raw, verifica nomes distintos e
  preservação das configurações de montagem, e confirma que alterar a cópia raw não altera a
  original. O teste usa uma instância que não precisa iniciar.
- Os testes de interface verificam o plano de dois discos e o acesso aos botões do diálogo em
  800 × 600 e 1024 × 768, nos temas claro e escuro.
- Os testes do cliente verificam a ordem das etapas e a orientação de recuperação quando uma cópia
  de disco ou o clone falha.

## Guest Validation

O experimento com Lima 2.3.0 e Debian 13 confirmou que a cópia inicia e lê os dados nos caminhos
originais, e que escrever na cópia não muda a origem. O procedimento foi registrado no
[estudo](research.md).

## Manual Validation

O responsável executou o clone pela janela real. No convidado `lima-lab-1-copy`, as saídas de
`df -h` e `lsblk` confirmaram o disco adicional de 20 GiB montado como `/dev/vdb1` no caminho
`/mnt/lima-disk1`, com o nome de montagem do disco original.

O Disk Manager exibia `/mnt/lima-disk1-lab-1-copy`, o caminho padrão informado pelo inventário de
discos. A correção usa a configuração da instância em **Disks**, **Storage** e no plano de
**Clone**, com teste de regressão que reproduz essa divergência.

O teste manual ainda não confirmou a leitura de um arquivo da origem e o efeito de alterar
esse arquivo na cópia, conforme o [roteiro](quickstart.md). Esses comportamentos foram
verificados separadamente no experimento descrito acima.

Com essa ressalva registrada, o responsável pediu a integração da funcionalidade na `dev`.

## Traceability

Ligação de requisitos e critérios sem rastreamento às tarefas e evidências existentes (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

| Item | Evidence |
|---|---|
| [SC-003](spec.md) (mensagem de falha lista tudo o que foi criado) | [tasks.md](tasks.md) T001 (falhas, spec FR-007); **Automated Checks** acima (testes do cliente que verificam a orientação de recuperação quando uma cópia de disco ou o clone falha) |
