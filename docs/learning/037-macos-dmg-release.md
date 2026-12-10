# Learning Notes: macOS DMG Release

## Packaging and Cleanup

`scripts/package-macos-dmg.sh` cria a imagem em um diretório temporário no mesmo sistema de
arquivos do destino. A troca do arquivo final ocorre depois que a imagem terminou de ser gravada.
Em `scripts/validate-macos-dmg.sh`, a `trap` de saída tenta desmontar a imagem após sucesso ou
erro. A validação só retorna sucesso depois da desmontagem.

## Testing External Commands in Go

Os testes em `internal/platform/release_scripts_darwin_test.go` geram um executável Mach-O
mínimo para validar uma assinatura real. Os de Linux em
`internal/platform/release_scripts_linux_test.go` passam um `gh` simulado pelo `PATH` do processo
de teste para testar falhas de publicação com [`os/exec`](https://pkg.go.dev/os/exec) e
diretórios isolados de [`testing.T.TempDir`](https://pkg.go.dev/testing#T.TempDir).

## Release Boundaries

O manifesto combina os SHA-256 calculados onde cada arquivo foi gerado. O pipeline recalcula a
lista exata antes de assinar; isso detecta arquivos ausentes, extras no manifesto e hashes
divergentes. O GitHub CLI [envia os assets em chamadas separadas](https://cli.github.com/manual/gh_release_create#immutable-releases);
por isso `scripts/publish-release.sh` verifica o rascunho antes de torná-lo público.
