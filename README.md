# Lima Desktop

Aplicação desktop open source para administração de máquinas virtuais gerenciadas pelo
[Lima](https://lima-vm.io/).

## Status

Versão `v0.2.0` disponível para **Linux AMD64 (AppImage)** no **GitHub Releases**.

**macOS em Apple Silicon** tem a mesma versão e roda a partir do código-fonte e de um `.app` gerado
localmente (`make package-macos-app`), com o mesmo conjunto de funcionalidades do Linux, usando somente
recursos nativos do macOS e do Lima. O `.app` ainda não é publicado nem notarizado; o estado da
validação está em [`specs/036-macos-support`](specs/036-macos-support/). Windows será habilitado após
validação em especificação própria.

## Highlights

- Diagnóstico do ambiente Lima sem instalar nada nem alterar o sistema.
- Lista de instâncias em tempo real (incluindo alterações pela CLI) com resumo opcional de uso no
  computador.
- Gestão completa do ciclo de vida: iniciar, desligar, reiniciar, criar, editar, clonar e
  gerenciar snapshots.
- Administração de discos (`limactl disk`) e redes `user-v2` (`limactl network`), além de
  monitoramento do computador e de instâncias Linux sem agentes nas VMs.
- Acesso direto via **Shell**, **Console** serial (QEMU), **Display** (VNC) e comandos **CLI**
  equivalentes prontos para copiar.
- Preservação total de `~/.lima`: fechar, atualizar ou remover a aplicação nunca interrompe VMs em
  execução nem apaga instâncias, discos ou configurações.

Detalhes de todas as telas, atalhos e limitações conhecidas estão no
[User Guide](docs/user-guide.md).

## Requirements

| Requirement | Version |
|---|---|
| Linux AMD64 | Plataforma de referência (`glibc >= 2.35`, Wayland ou X11) |
| macOS (Apple Silicon) | `>= 13.5`, validado no macOS 27; sem release publicada, ver [Running on macOS](#running-on-macos) |
| [Lima](https://lima-vm.io/docs/installation/) | `>= 2.0.0` (validado até `2.3.0`); criar instâncias exige `>= 2.0.1`, porque o pacote oficial `2.0.0` vem incompleto |
| [QEMU](https://www.qemu.org/download/) | `>= 6.2.0` (recomendado) |

No macOS, o QEMU **não** é necessário: o driver padrão do Lima (`vz`) faz parte do sistema. Windows é
considerado na arquitetura e será habilitado após validação própria.

## Installation and Usage

### AppImage (Linux AMD64)

Baixe o arquivo `lima-desktop_<X.Y.Z>_linux_amd64.AppImage` na página de **Releases** do GitHub
(substituindo `<X.Y.Z>` pela versão publicada, por exemplo `0.2.0`), torne-o executável e execute
sem privilégios de administrador:

```sh
chmod +x lima-desktop_<X.Y.Z>_linux_amd64.AppImage
./lima-desktop_<X.Y.Z>_linux_amd64.AppImage
```

Em ambientes sem FUSE disponível:

```sh
./lima-desktop_<X.Y.Z>_linux_amd64.AppImage --appimage-extract-and-run
```

Para consultar a versão pela linha de comando sem abrir a interface gráfica:

```sh
./lima-desktop_<X.Y.Z>_linux_amd64.AppImage --version
```

Instruções para verificar checksum SHA-256, assinatura digital (Cosign) e proveniência (SLSA) estão
em [Release Management and Packaging](docs/release.md).

### Running From Source

Para executar ou gerar um build local a partir do código-fonte (requer Go 1.27 e dependências do
Fyne listadas em [`CONTRIBUTING.md`](CONTRIBUTING.md)):

```sh
go run ./cmd/lima-desktop
```

### Running on macOS

Em um Mac com Apple Silicon e o [Lima](https://lima-vm.io/docs/installation/) instalado
(`brew install lima`), execute a partir do código-fonte (requer Go 1.27 e as Command Line Tools do
Xcode, conforme [`CONTRIBUTING.md`](CONTRIBUTING.md)):

```sh
go run ./cmd/lima-desktop
```

Para gerar o aplicativo local, com nome, ícone e versão (assinatura *ad-hoc*, sem notarização):

```sh
VERSION=0.2.0 make package-macos-app validate-macos-app
open dist/lima-desktop_0.2.0_darwin_arm64.app
```

Para gerar uma imagem `.dmg` local em Apple Silicon, veja [macOS Application Bundle and DMG](docs/release.md#macos-application-bundle-and-dmg).

O aplicativo aberto pelo Finder encontra o `limactl` nos diretórios dos métodos oficiais de
instalação (Homebrew, MacPorts e Nix), sem depender do `PATH` do shell. As diferenças em relação ao
Linux estão em [Known Limitations](docs/user-guide.md#known-limitations).

## Documentation

Cada tema possui uma única fonte da verdade no repositório:

| Document | Content |
|---|---|
| [User Guide](docs/user-guide.md) | Funcionalidades, atalhos de teclado, ícone no Wayland e limitações conhecidas |
| [Release Management and Packaging](docs/release.md) | Versionamento, build local, empacotamento AppImage, verificação de artefatos e releases |
| [Contributing](CONTRIBUTING.md) | Pré-requisitos de desenvolvimento, workflow SDD/Spec Kit, branches e quality gates |
| [Security Policy](SECURITY.md) | Versões suportadas e canal privado para relato de vulnerabilidades |
| [Architecture](docs/architecture.md) | Pacotes, fluxo de dados, concorrência e dependências permitidas |
| [Diagrams](docs/diagrams/) | Diagramas Mermaid (`.mmd`) de arquitetura, ciclo de vida, branches e release |
| [Constitution](.specify/memory/constitution.md) | Princípios normativos do projeto |
| [Specifications](specs/) | Especificações, planos e histórico de decisões por entrega |
| [Changelog](CHANGELOG.md) | Histórico de alterações visíveis ao usuário |

## License

Distribuído sob a [Apache License 2.0](LICENSE).
