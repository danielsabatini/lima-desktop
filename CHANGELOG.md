# Changelog

Todas as mudanças visíveis ao usuário são registradas neste arquivo.

O formato segue [Keep a Changelog 1.1](https://keepachangelog.com/en/1.1.0/), e o projeto adota
[Semantic Versioning 2.0](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-05

### Added

- Diagnóstico do ambiente Lima (versão, sistema, arquitetura, driver de virtualização e diretório de
  dados) com orientação de instalação oficial quando falta um pré-requisito e redescoberta ao vivo.
- Lista de instâncias atualizada automaticamente (refletindo mudanças feitas pela CLI do Lima), com
  contagem acima da lista (`N instances | R running | S stopped`), resumo opcional de uso de CPU,
  memória e disco no computador por VM em execução (barras amarelas a partir de 80% e vermelhas a
  partir de 90%) e botões compactos de ciclo de vida por linha.
- Painel de detalhes da instância com cartões de **Allocated CPUs**, **Allocated memory**,
  **Allocated disk** e **Connected network** (em 2×2 em janelas estreitas), barra de acesso
  (**Shell**, **Console**, **Display** e **CLI**), abas **Overview**, **Storage** (disco raiz
  `Boot | /`, snapshots, pastas compartilhadas e discos adicionais) e **Network** (interfaces,
  `eth0`, IP ao vivo, gateway, SSH, *hostname* e **Forwarded ports** no Lima 2.1.0+) e painel
  **Instance information**.
- Ciclo de vida completo de instâncias: iniciar, desligar (inclusive durante inicialização no Lima
  2.1.0+), reiniciar, proteger/desproteger contra exclusão e excluir com confirmação pelo nome
  (sem forçar).
- Criação de instâncias (**New instance**) com submenus laterais (`General`, `Options`,
  `CLI command`), padrões iniciais seguros (`1` vCPU, `2 GiB` de memória e `10 GiB` de disco, sem
  compartilhar pastas do computador por padrão) e seletor **Installation image** para modelos que
  exigem imagem local.
- Edição de instâncias desligadas (**Edit**) com submenus laterais (`General`, `Storage`,
  `Networks`, `CLI command`) para renomear (`limactl rename`), ajustar recursos, ligar/desligar
  tela gráfica VNC, compartilhar pasta pessoal (preservando montagens externas), anexar/desanexar
  discos e escolher redes.
- Clonagem de instâncias desligadas (**Clone**), incluindo cópia independente de discos adicionais
  no Lima 2.3.0+ e opção **Reset guest identity on first start** em convidados Linux.
- Gerenciamento de **Snapshots** de instâncias desligadas (listar, criar, aplicar e excluir com
  confirmação).
- Gerenciadores dedicados de **Disks** (`limactl disk`: listar, criar, redimensionar, destravar
  travas órfãs e excluir) e **Networks** (`limactl network`: listar, criar e excluir redes
  `user-v2` sem root).
- Monitoramento local somente leitura sem agentes nas VMs: **Resources** (**Host overview** com
  CPU, memória, armazenamento do Lima e taxas de I/O físico no Linux) e **Instance monitoring**
  (CPU, memória, disco raiz, taxas de I/O e uptime em convidados Linux), controlados em
  **Settings → Monitoring** com intervalo configurável (`2`–`60 s`).
- Acesso externo integrado: **Shell** (terminal do host), **Console** serial QEMU (`serial.sock`
  com saída em `Ctrl+]`), **Display** VNC autenticado via `remote-viewer` sem expor senha, e
  diálogos **CLI** com comandos equivalentes prontos para copiar.
- Painel **Activity** recolhível e ajustável no rodapé com histórico das 50 operações mais recentes,
  etapas em tempo real com duração, reconhecimento de operações iniciadas fora da aplicação (Lima
  2.1.0+), selos suaves tingidos por estado e detalhes de diagnóstico redigidos.
- Identidade visual própria com temas claro, escuro e do sistema (contraste WCAG AA), sistema
  unificado de diálogos modais (Flat Editorial), **Settings** (`Troubleshoot` e `Monitoring`),
  **Help** (`Action icons`, `Keyboard shortcuts`, **About Lima Desktop** e documentação), controle
  de instância única por usuário e preservação de VMs em execução ao fechar a aplicação.
- Metadados de versão (`Version`, `Commit`, `BuildTime`, `OS/Arch`) embutidos no build, consultáveis
  via `--version` na CLI e em **Help → About & Docs**.
- Empacotamento e validação para **Linux AMD64 AppImage** (`make build`, `make package-appimage`,
  `make validate-appimage`), pipeline automatizado de release por tag `vX.Y.Z` no GitHub Actions
  com SHA-256, SBOM SPDX, assinatura *keyless* Cosign e atestação de proveniência SLSA, além de
  documentação completa (`README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/user-guide.md`,
  `docs/release.md` e diagramas em `docs/diagrams/`).
