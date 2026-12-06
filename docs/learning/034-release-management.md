# Release Management Learning Notes

Conceitos de Go, build e empacotamento usados na funcionalidade
[034-release-management](../../specs/034-release-management/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| Link-time variable injection (`-ldflags -X`) | O linker do Go substitui o valor inicial de variáveis `string` globais (`Version`, `Commit`, `BuildTime`) durante o build sem modificar o código-fonte versionado | `internal/buildinfo/buildinfo.go`, `scripts/build-release.sh` | [`cmd/link`](https://pkg.go.dev/cmd/link) |
| Reproducible build paths (`-trimpath`) | Remove prefixos absolutos do ambiente local de desenvolvimento do binário compilado, preservando caminhos previsíveis entre estações e CI | `scripts/build-release.sh` | [`cmd/go`](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies) |
| Build tags for OS-specific tests (`_linux_test.go`) | O sufixo `_linux_test.go` restringe os testes dos scripts POSIX e AppImage à plataforma Linux, mantendo `go vet` multiplataforma limpo | `internal/platform/release_scripts_linux_test.go` | [Build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| Early CLI flag handling before runtime locks | Tratar `--version` antes de `acquireInstance()`, abertura de log e inicialização do Fyne permite consultar a versão em CI headless ou com outra instância aberta | `cmd/lima-desktop/main.go` (`handleVersionFlag`) | [`os.Args`](https://pkg.go.dev/os#pkg-variables) |
