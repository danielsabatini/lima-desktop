# Lima Desktop

Aplicação desktop open source para administração de máquinas virtuais gerenciadas pelo
[Lima](https://lima-vm.io/).

## Status

Versão inicial `v0.1.0` disponível para **Linux AMD64 (AppImage)** no **GitHub Releases**.
macOS e Windows serão habilitados após validação em especificações próprias.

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
| Linux AMD64 | Única plataforma validada nesta fase (`glibc >= 2.35`, Wayland ou X11) |
| [Lima](https://lima-vm.io/docs/installation/) | `>= 2.0.0` (validado até `2.3.0`); criar instâncias exige `>= 2.0.1`, porque o pacote oficial `2.0.0` vem incompleto |
| [QEMU](https://www.qemu.org/download/) | `>= 6.2.0` (recomendado) |

macOS e Windows são considerados na arquitetura e serão habilitados após validação própria.

## Installation and Usage

### AppImage (Linux AMD64)

Baixe o arquivo `lima-desktop_<X.Y.Z>_linux_amd64.AppImage` na página de **Releases** do GitHub
(substituindo `<X.Y.Z>` pela versão publicada, por exemplo `0.1.0`), torne-o executável e execute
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
