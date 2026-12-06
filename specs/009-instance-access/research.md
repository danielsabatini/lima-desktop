# Research: Instance Access Details

**Feature**: [spec.md](spec.md)

Verificações em 2026-11-30 com Lima 2.0.0 e 2.3.0 em `LIMA_HOME` temporário e inspeção somente
leitura de `lab-1` em execução.

## R1. Access Fields in `limactl list --json`

- **Finding**: Nas duas versões (2.0.0 e 2.3.0), `limactl list --json` expõe no nível raiz
  `hostname`, `sshAddress`, `sshLocalPort` (`0` ou `null` quando `Stopped`, porta efêmera quando
  `Running`) e `sshConfigFile`, além de `config.user.name` e `config.ssh.loadDotSSHPubKeys`.
- **Decision**: Decodificar apenas esses campos estruturados em `lima.Access` dentro de
  `lima.Instance`, preservando a exclusão de `IdentityFile`, scripts de provisionamento e
  parâmetros arbitrários (001, FR-037).
- **Security**: O caminho `sshConfigFile` não contém segredos (aponta para o `ssh.config` da
  instância) e, ao montar o comando `ssh -F`, passa por validação (caminho absoluto sem caracteres
  de controle) e `shellQuote`. O `hostname` é validado para aceitar apenas caracteres seguros de
  nome de host/instância (`ValidateName`), evitando qualquer injeção ao colar no terminal.

## R2. Displaying SSH Access Without Guessing Guest Passwords

- **Finding**: O Lima não observa `/etc/shadow` nem senhas definidas pelo usuário dentro da VM.
  A chave SSH padrão é gerenciada em `$LIMA_HOME/_config/user`; quando `loadDotSSHPubKeys` é
  verdadeiro, o Lima também carrega as chaves públicas de `~/.ssh/*.pub`.
- **Decision**: Exibir `Guest user` (`Access.User`, ou `"Not available"`) e `SSH access`:
  - `Lima key` (ou `Lima + ~/.ssh keys` quando `LoadDotSSHPubKeys` for verdadeiro);
  - acrescentar `(<SSHAddress>:<SSHLocalPort>)` apenas quando `State == Running`,
    `SSHAddress != ""` e `SSHLocalPort > 0`.
  - Em **Instance information**, incluir a nota factual para instâncias QEMU explicando que o Lima
    usa chave SSH por padrão e que logar pelo console serial exige definir uma senha antes pelo
    **Shell**.
- **Alternatives considered**:
  - Escolher chave SSH própria na criação: rejeitada nesta etapa pelo responsável por simplicidade
    e segurança (mantém isolamento da chave gerenciada pelo Lima).
  - Sondar senha dentro da VM via SSH: rejeitada por privacidade, custo e complexidade.

## R3. Fitting the Details Panel in 800 × 600

- **Decision**: Adicionar uma linha de duas colunas (`Guest user` | `SSH access`) no quadro de
  detalhes (`detailsView.others`) acima de `Directory` e verificar por protótipo e teste
  automatizado (`TestDetailsFitTheSmallestWindow`) que todo o conteúdo acima de
  **Instance information** cabe sem rolagem em 800 × 600.
