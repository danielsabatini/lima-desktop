# Architecture

Estrutura vigente do repositório, responsabilidades dos pacotes e dependências permitidas entre
eles. As decisões e justificativas ficam nas especificações em [`specs/`](../specs/); a
[constituição](../.specify/memory/constitution.md) define as regras.

## Overview

O Lima Desktop é um monólito modular em Go, com interface Fyne. Ele não mantém servidor, banco de
dados nem daemon, e não guarda estado sobre as máquinas virtuais: o Lima é a única fonte da
verdade, consultada pela CLI oficial `limactl`.

## Repository Layout

| Path | Content |
|---|---|
| `cmd/lima-desktop/` | Ponto de entrada: monta as dependências e inicia a aplicação |
| `internal/` | Pacotes privados da aplicação |
| `docs/` | Arquitetura e notas de aprendizado |
| `specs/` | Especificações, planos e tarefas por funcionalidade |
| `scripts/` | Scripts versionados: download do Lima para testes e integração opcional do ícone |
| `bin/` | Binários baixados para testes; fora do controle de versão |
| `.specify/` | Arquivos do Spec Kit, inclusive a constituição |
| `Makefile` | Quality gates |
| `.golangci.yml`, `sonar-project.properties` | Configuração da análise de código |

## Packages

| Package | Responsibility |
|---|---|
| `cmd/lima-desktop` | Liga os pacotes; sem regra de negócio |
| `internal/lima` | Único ponto de contato com o `limactl`: execução sem shell, informações, listagem, discos (`limactl disk`) e discos adicionais das instâncias, redes (`limactl network`) e redes das instâncias, modelos e requisitos de imagem local, criação, edição, ações, etapas das operações, observação de eventos (`watch`), sistema, métricas e contadores de I/O/por-vCPU somente leitura do convidado, validação de nomes, versões, diagnóstico e redação |
| `internal/environment` | Descoberta do ambiente, pré-requisitos e orientação de instalação; somente leitura |
| `internal/inventory` | Estado observado em memória, atualização automática, operações, limites de criação, edição e clonagem, regras de snapshots, de discos, de redes e da tela gráfica, operações sobre instâncias, discos e redes separadas por tipo de alvo, disponibilidade das ações, fases observadas, portas encaminhadas, estado de monitoramento, taxas de atividade, consumo no host atribuível por instância e agregado com classificação de precisão, histórico limitado em memória e resumo consolidado de recursos, reconhecimento de operações e redescoberta |
| `internal/platform` | Diferenças entre sistemas operacionais: diretórios, permissões, grupo de processos, terminal externo, console serial (`serial.sock` e TTY), binário do driver, memória, CPU, espaço livre e uso do sistema de arquivos do host, tamanho de diretórios e espaço real em blocos, leitura validada de arquivos PID do Lima e métricas de árvore de processos no host (PSS/RSS), inspeção de arquivos locais e visualizador da tela gráfica |
| `internal/applog` | Log local com rotação e redação |
| `internal/singleinstance` | Canal local que mantém uma única cópia da aplicação por usuário |
| `internal/ui` | Interface gráfica: janela, visões, diálogos, atalhos, tema e ícone (`assets/`) |

## Allowed Dependencies

A seta significa "pode importar".

```text
cmd/lima-desktop → ui, inventory, environment, lima, applog, singleinstance, platform
ui               → inventory, environment, lima
inventory        → lima, environment
environment      → lima, platform
lima             → platform
applog           → platform
singleinstance   → platform
platform         → `golang.org/x/sys/unix` (no Linux; demais SOs somente biblioteca padrão)
```

- Somente `cmd/lima-desktop` importa `ui`.
- Somente `ui` e `cmd/lima-desktop` importam o Fyne.
- `ui` usa de `lima` apenas tipos e funções sem entrada ou saída; os comandos chegam a ela como
  funções montadas em `cmd/lima-desktop`.
- Somente `lima` executa o `limactl`. `environment` também executa o QEMU, apenas para ler a versão.

## External Dependencies

| Module | Used by | Purpose |
|---|---|---|
| `fyne.io/fyne/v2` | `ui`, `cmd/lima-desktop` | Interface gráfica |
| `golang.org/x/mod` | `lima` | Comparação de versões (`semver`) |
| `golang.org/x/sys` | `platform` | Configuração de TTY em modo raw (`termios`) no Linux para o console serial |

## Data Flow

1. `environment` descobre o Lima e o driver de virtualização.
2. `inventory` lista as instâncias a cada 2 segundos por meio de `lima` e guarda a observação mais
   recente.
3. `ui` desenha o estado observado e, separadamente, o progresso das operações solicitadas.
4. Uma ação do usuário é revalidada em `inventory`, executada por `lima` e só é considerada
   concluída quando uma nova listagem confirma o resultado.

## Concurrency

- Os widgets são alterados somente na goroutine da interface (`fyne.Do`).
- Comandos de leitura (incluindo `limactl watch`) são cancelados quando a janela fecha, e a aplicação espera por eles. Os
  modelos do Lima são consultados 8 por vez.
- Criações e operações de ciclo de vida não são canceladas nem esperadas: o `limactl` roda em um grupo de
  processos próprio e continua após o encerramento da aplicação.

## Quality Gates

| Command | Content |
|---|---|
| `make check` | `gofmt`, `go vet` (inclusive para macOS e Windows nos pacotes sem Fyne), `golangci-lint`, testes com `-race` (no pacote `ui`, só os que usam goroutines reais), integração no Lima 2.0.0 e 2.3.0 e `govulncheck` |
| `make sonar` | Análise no SonarQube do projeto e quality gate |
| `make verify` | `check` seguido de `sonar` |
