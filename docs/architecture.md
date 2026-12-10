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
| `docs/` | Arquitetura, guia de uso, guia de release, capturas de tela (`docs/images/`), diagramas (`docs/diagrams/`) e notas de aprendizado |
| `CONTRIBUTING.md` | Guia de contribuição, pré-requisitos, branches e quality gates |
| `SECURITY.md` | Política de segurança e canal privado de relato de vulnerabilidades |
| `specs/` | Especificações, planos e tarefas por funcionalidade |
| `scripts/` | Scripts versionados: download do Lima para testes, build/empacotamento/validação/publicação de release (AppImage, `.app` e `.dmg` do macOS) e integração do ícone |
| `bin/` | Binários e ferramentas baixadas para testes/empacotamento; fora do controle de versão |
| `dist/` | Artefatos locais de build e empacotamento; fora do controle de versão |
| `.github/workflows/` | Pipelines automatizados de release (GitHub Actions) |
| `.specify/` | Arquivos do Spec Kit, inclusive a constituição |
| `Makefile` | Build local, empacotamento e quality gates |
| `.golangci.yml`, `sonar-project.properties` | Configuração da análise de código |

## Packages

| Package | Responsibility |
|---|---|
| `cmd/lima-desktop` | Liga os pacotes; sem regra de negócio |
| `internal/lima` | Único ponto de contato com o `limactl`: execução sem shell, informações, listagem, discos (`limactl disk`) e discos adicionais das instâncias, redes (`limactl network`) e redes das instâncias, modelos e requisitos de imagem local, criação, edição, ações, etapas das operações, observação de eventos (`watch`), sistema, métricas e contadores de I/O somente leitura do convidado, validação de nomes, versões, diagnóstico e redação |
| `internal/environment` | Descoberta do ambiente, pré-requisitos e orientação de instalação; somente leitura |
| `internal/inventory` | Estado observado em memória, atualização automática, operações, limites de criação, edição e clonagem, regras de snapshots, de discos, de redes e da tela gráfica, operações sobre instâncias, discos e redes separadas por tipo de alvo, disponibilidade das ações, fases observadas, portas encaminhadas, estado de monitoramento, taxas de atividade, uso de CPU/memória/disco por instância no host, reconhecimento de operações e redescoberta |
| `internal/platform` | Diferenças entre sistemas operacionais: diretórios, permissões, grupo de processos, terminal externo, console serial (`serial.sock` e TTY), binário do driver, memória, CPU, espaço livre e uso do sistema de arquivos do host, tamanho de diretórios e espaço real em blocos, leitura validada de arquivos PID do Lima e métricas de árvore de processos no host (PSS/RSS), inspeção de arquivos locais e visualizador da tela gráfica. No macOS: busca do `limactl` nos diretórios dos métodos oficiais de instalação (o Finder não herda o `PATH`), abertura do Terminal por requisição privada sem shell, Compartilhamento de Tela por arquivo `.vncloc` privado e métricas do computador e dos processos com Mach, IOKit, a tabela de rotas e `libproc` (cgo, só frameworks do sistema) |
| `internal/applog` | Log local com rotação e redação |
| `internal/singleinstance` | Canal local que mantém uma única cópia da aplicação por usuário |
| `internal/buildinfo` | Metadados de versão, commit, data UTC do build e plataforma de destino |
| `internal/ui` | Interface gráfica: janela, visões, diálogos, atalhos, tema e ícone (`assets/`) |

## Allowed Dependencies

A seta significa "pode importar" (fonte em [`diagrams/architecture.mmd`](diagrams/architecture.mmd)):

```mermaid
flowchart TB
    Main["cmd/lima-desktop<br/>(wiring, --version, --serial-console)"]
    UI["internal/ui<br/>(Fyne GUI, dialogs, theme)"]
    Inv["internal/inventory<br/>(state, availability, monitoring)"]
    Env["internal/environment<br/>(discovery, prerequisites)"]
    Lima["internal/lima<br/>(limactl CLI &amp; contracts)"]
    Plat["internal/platform<br/>(OS isolation, metrics, terminal)"]
    Log["internal/applog<br/>(rotating redacted log)"]
    Single["internal/singleinstance<br/>(per-user local lock)"]
    Build["internal/buildinfo<br/>(version metadata)"]

    HostLima[("Host limactl &amp; ~/.lima<br/>(SSOT)")]

    Main --> UI
    Main --> Inv
    Main --> Env
    Main --> Lima
    Main --> Plat
    Main --> Log
    Main --> Single
    Main --> Build

    UI --> Inv
    UI --> Env
    UI --> Lima
    UI --> Build

    Inv --> Lima
    Inv --> Env
    Env --> Lima
    Env --> Plat
    Lima --> Plat
    Log --> Plat
    Single --> Plat

    Lima -->|exec without shell| HostLima
```

- Somente `cmd/lima-desktop` importa `ui`.
- Somente `ui` e `cmd/lima-desktop` importam o Fyne.
- `ui` usa de `lima` apenas tipos e funções sem entrada ou saída; os comandos chegam a ela como
  funções montadas em `cmd/lima-desktop`.
- Somente `lima` executa o `limactl`. `environment` também executa o QEMU, apenas para ler a versão.
  `platform` abre o terminal e o visualizador da tela gráfica (no macOS, por `/usr/bin/open`), sempre com
  argumentos separados e sem shell.
- `platform` importa `golang.org/x/sys/unix` somente no Linux e no macOS; nos demais sistemas
  operacionais usa apenas a biblioteca padrão. No macOS, as métricas usam cgo com frameworks do sistema
  (sem módulo novo); um build sem cgo deixa essas métricas desconhecidas. `buildinfo` usa apenas a
  biblioteca padrão.

## External Dependencies

| Module | Used by | Purpose |
|---|---|---|
| `fyne.io/fyne/v2` | `ui`, `cmd/lima-desktop` | Interface gráfica |
| `golang.org/x/mod` | `lima` | Comparação de versões (`semver`) |
| `golang.org/x/sys` | `platform` | Configuração de TTY em modo raw (`termios`) no Linux e no macOS para o console serial, e `sysctl` no macOS (tabela de processos e identificador do boot) |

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

Os comandos obrigatórios de verificação (`make check`, `make sonar`, `make verify`) e o fluxo de
integração estão documentados em [`CONTRIBUTING.md`](../CONTRIBUTING.md#quality-gates-before-merging).
