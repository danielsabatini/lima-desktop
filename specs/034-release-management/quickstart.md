# Quickstart: Versioning, Packaging and Release Management

## Prerequisites

- Ambiente Linux AMD64 com Go 1.27, dependências de compilação do Fyne e `limactl` instalado.
- Nenhuma credencial de assinatura ou token do GitHub é necessária para validação local.

## Automated

```sh
make verify
```

## Local Build and AppImage Validation

1. Construir o binário local com metadados de teste:
   ```sh
   VERSION=0.1.0 make build
   ./dist/lima-desktop --version
   ```
   Esperado: versão `0.1.0`, commit atual, data/hora UTC e `Platform: linux/amd64`, encerrando sem
   abrir GUI e mesmo com outra instância aberta.

2. Gerar e validar o pacote AppImage localmente:
   ```sh
   VERSION=0.1.0 make package-appimage
   VERSION=0.1.0 make validate-appimage
   ```
   Esperado: `dist/lima-desktop_0.1.0_linux_amd64.AppImage` e `dist/SHA256SUMS.txt` gerados e
   aprovados em integridade, arquitetura, `--version` (via `--appimage-extract-and-run`), ícone e
   metadados `.desktop`.

3. Abrir o AppImage em sessão gráfica (com e sem FUSE):
   - Verificar **Help → About & Docs**: versão `0.1.0`, commit, build UTC e `linux/amd64`, distintos
     da versão do Lima no rodapé da **Activity**.
   - Verificar diagnóstico de ambiente, listagem de VMs, **Shell** e **Console**.
   - Apagar o arquivo `.AppImage` em `dist/` e confirmar que `~/.lima` e eventuais VMs em execução
     permanecem intactos.

4. Validar o extrator de release notes:
   ```sh
   scripts/extract-changelog.sh 0.1.0
   ```
   Esperado: falha explícita quando a versão não está no `CHANGELOG.md`, e notas formatadas quando
   a seção `## [0.1.0]` existe. Referência: [contracts/release.md](contracts/release.md).
