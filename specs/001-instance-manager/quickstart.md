# Quickstart: Instance Manager

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

Guia de preparação e validação da funcionalidade no ambiente de referência (Linux AMD64).

## Prerequisites

Ferramentas de desenvolvimento (fontes oficiais em [research.md](research.md), R1 e R19):

| Tool | Version | Source |
|---|---|---|
| Go | 1.27 | <https://go.dev/dl/> (o pacote `golang` das distribuições pode ser mais antigo) |
| Compilador C e headers gráficos | — | Documentação "Getting Started" do Fyne |
| golangci-lint | atual | <https://golangci-lint.run/> |
| govulncheck | atual | `go install golang.org/x/vuln/cmd/govulncheck@latest` |
| Docker | atual | Para executar a imagem oficial `sonarsource/sonar-scanner-cli` |
| SonarQube | Community Build 26.11 | Instância self-hosted do projeto |
| Lima | ≥ 2.0.0 | <https://lima-vm.io/docs/installation/> |
| QEMU | ≥ 6.2.0 (recomendado) | <https://www.qemu.org/download/> |

Headers gráficos no Debian/Ubuntu, conforme a documentação oficial do Fyne (instalação global,
exige `sudo`):

```sh
sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
```

## Build and Quality Gates

```sh
make check   # gofmt, go vet, golangci-lint, testes unitários e de integração, govulncheck
go run ./cmd/lima-desktop
```

Análise no SonarQube do projeto (servidor self-hosted em execução). Preparação única, feita por um
administrador da instância:

1. Criar o projeto com a chave `lima-desktop`.
2. Atribuir ao projeto o quality profile de Go "Sonar way comprehensive" e manter o quality gate
   "Sonar way" ([research.md](research.md), R19).
3. Gerar um **Project Analysis Token** para o projeto `lima-desktop` e mantê-lo apenas no ambiente.

```sh
export SONAR_HOST_URL=http://localhost:9000
export SONAR_TOKEN=<project analysis token>   # nunca versionar
make sonar                                    # falha se o quality gate for reprovado
```

Testes de integração com o Lima real, sempre na versão mínima (2.0.0) e na mais recente validada
(2.3.0), com `LIMA_HOME` temporário. Já fazem parte do `make check`; na primeira execução, os
binários oficiais são baixados para `bin/lima/` (exige QEMU instalado):

```sh
make test-integration
LIMA_DESKTOP_IT_LIFECYCLE=1 make test-integration   # baixa uma imagem
```

## Validation Scenarios

Cada cenário corresponde a uma user story da [spec.md](spec.md). Os comandos de preparação usam a
CLI do Lima fora da aplicação.

### US1: Environment Discovery and Instance Inventory

1. Com o Lima instalado e ao menos uma instância existente, abra a aplicação. Esperado: versão do
   Lima, sistema e arquitetura do host, diretório de dados do Lima e a lista de instâncias iguais
   às de `limactl list`.
2. Execute a aplicação com um `PATH` sem o `limactl` (por exemplo,
   `env PATH=/usr/bin:/bin go run ./cmd/lima-desktop`, se o Lima estiver em `/usr/local/bin`).
   Esperado: estado `SetupRequired`, com orientação oficial e "Check again".
3. Com `LIMA_HOME` apontando para um diretório vazio, abra a aplicação. Esperado: estado `Empty`.

### US2: Instance Lifecycle Management

1. Selecione uma instância `Stopped` e acione Start. Esperado: "Starting…" com o tempo decorrido e,
   ao final, `Running` igual ao reportado por `limactl list`.
2. Acione Stop e cancele o diálogo. Esperado: nada muda.
3. Acione Stop e confirme. Esperado: `Stopped` somente após a confirmação do Lima.
4. Durante uma operação, tente outra ação na mesma instância. Esperado: ações desabilitadas, com o
   motivo.
5. Acione "Show CLI command" em Stop, copie o comando e execute-o no terminal. Esperado: o comando é
   `limactl stop <name>` e a aplicação reflete o novo estado como alteração externa.

### US3: Instance Details and Safe Deletion

1. Selecione uma instância. Esperado: detalhes com recursos rotulados "Allocated".
2. Execute `limactl protect <name>` e tente excluir pela aplicação. Esperado: exclusão desabilitada,
   com o motivo "Instance is protected against deletion".
3. Execute `limactl unprotect <name>`, acione Delete e digite um nome diferente. Esperado:
   confirmação desabilitada. Digite o nome correto e confirme. Esperado: a instância sai da lista
   somente quando o Lima deixa de reportá-la.

### US4: External Changes and Failure Recovery

1. Com a aplicação aberta, execute `limactl stop <name>` no terminal. Esperado: novo estado em até
   5 segundos, sem atualização manual (SC-006).
2. Com uma instância `Running`, feche a aplicação. Esperado: `limactl list` continua mostrando
   `Running` (SC-007).
3. Inicie uma instância e feche a aplicação durante a operação. Esperado: aviso de operação em
   andamento; após confirmar, a aplicação fecha e, ao reabrir, mostra o estado atual do Lima.
4. Abra a aplicação uma segunda vez. Esperado: nenhuma nova janela; a existente pede foco e exibe
   "Lima Desktop is already running".

### Troubleshoot

1. Abra a área Troubleshoot e acione "Open logs folder". Esperado: o gerenciador de arquivos abre a
   pasta do log; o caminho exibido é o mesmo.

## Security Checks

- O arquivo de log (local informado na interface) não contém provisionamento, parâmetros de
  template, variáveis de ambiente, chaves nem o caminho da chave de identidade (SC-010).
- `ls -l` do diretório de log e do diretório do socket mostra permissões restritas ao usuário.
