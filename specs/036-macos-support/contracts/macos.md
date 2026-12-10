# Contract: macOS Integration

Interfaces que a entrega expõe ou consome no macOS. Regras de dados em
[data-model.md](../data-model.md); decisões em [research.md](../research.md).

## Processes Started by the Application

| Purpose | Program | Arguments | Never |
|---|---|---|---|
| **Shell** / **Console** | `/usr/bin/open` | `-a`, `Terminal`, `<private>/request-<random>.command` | entrada do usuário em linha de shell |
| Terminal request (modo interno) | executável do Lima Desktop | `--terminal-request`, `<private>/request-<random>.json` | executar vetor não validado |
| **Display** de `qemu` | `/usr/bin/open` | `<private>/display.vncloc` | senha em argumentos ou logs |
| Lima | `limactl` localizado | os mesmos do Linux | shell |

- A flag interna `--terminal-request` é tratada em `cmd/lima-desktop` antes do lock de instância
  única, como `--serial-console` e `--version`, e não abre a interface gráfica.
- O `PATH` dos processos do Lima recebe o diretório do `limactl` encontrado quando ele não está no
  `PATH` herdado.

## Application Bundle

| Item | Value |
|---|---|
| Bundle | `Lima Desktop.app` |
| `CFBundleIdentifier` | `io.github.danielsabatini.lima-desktop` |
| `CFBundleExecutable` | `lima-desktop` |
| `CFBundleShortVersionString` / `CFBundleVersion` | versão SemVer do build (`X.Y.Z`, ou `0.0.0` em builds `dev`) |
| `LSMinimumSystemVersion` | `13.5` |
| Architecture | `arm64` |
| Signature | *ad-hoc* (`codesign --sign -`), verificável com `codesign --verify --deep --strict` |
| Local artifact | `dist/lima-desktop_X.Y.Z_darwin_arm64.app` (não publicado nesta entrega) |

## Make Targets

| Target | Behavior |
|---|---|
| `make check` | Igual ao Linux; no macOS inclui a integração com Lima `2.0.0` e `2.3.0` `Darwin-arm64` |
| `make sonar` | No macOS, o contêiner do scanner usa `http://host.docker.internal:9000` por padrão |
| `make package-macos-app` | Gera o `.app` em `dist/`; falha fora do macOS |
| `make validate-macos-app` | Confere estrutura, arquitetura, assinatura *ad-hoc* e `--version` |
| `make install-icon` / `make uninstall-icon` | Somente Linux; no macOS informam que o ícone vem do `.app` |

## Pipeline

- `release.yml` ganha o job `validate-macos` (runner macOS Apple Silicon, `contents: read`):
  `make check` e `make package-macos-app validate-macos-app`. `publish-release` depende dele e
  continua publicando somente o AppImage.
