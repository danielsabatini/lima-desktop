# Research: Clone with Additional Disks

**Feature**: [spec.md](spec.md)

## R1. Copying a Disk

- **Finding**: O Lima não tem comando para copiar um disco. `limactl disk import <novo> <arquivo>`
  cria um disco copiando o arquivo. Em 2026-12-03, no Lima 2.3.0 com Debian 13, os discos importados
  de `$LIMA_HOME/_disks/<disco>/datadisk` mantiveram os dados, e alterar a cópia não mudou a original.
- **Decision**: copiar com `disk import -- <cópia> <LIMA_HOME>/_disks/<disco>/datadisk`.
- **Justification (Principle IV)**: o caminho `_disks/<disco>/datadisk` é interno ao Lima. Não há
  alternativa oficial, e é o mesmo arquivo que `limactl disk list` aponta pelo diretório. A leitura
  dos dados é feita pelo `limactl`. A aplicação confere que a origem é um arquivo regular de um disco
  e lê apenas o cabeçalho para rejeitar QCOW2 com backing file ou arquivo de dados externo:
  `disk import` copia os bytes e preservaria essas dependências. O teste de integração detecta
  mudanças no leiaute.
- **Note**: o rótulo "Exception (Principle IV)" foi trocado por "Justification (Principle IV)": o
  Princípio IV admite arquivo interno do Lima com justificativa documentada, e a constituição não
  admite exceção a princípio NON-NEGOTIABLE; o conteúdo da justificativa não mudou
  (nota de 2026-12-11, [038](../038-docs-consistency-review/spec.md)).

## R2. Replacing the References in the Copy

- **Finding**: `limactl clone --set` aplica expressões `yq` à configuração da cópia. Com
  `(.additionalDisks[] | select(.name == "data")) |= (.name = "data-copy" | .mountPoint = "/mnt/lima-data")`
  a cópia subiu com o disco novo montado no caminho antigo, e as demais opções foram preservadas.
- **Decision**: duas expressões por disco: a primeira converte a forma curta (`- "data"`) em objeto,
  a segunda troca o nome e define o caminho padrão quando não houver um personalizado. O caminho
  personalizado é mantido no YAML pelo próprio Lima; apenas nomes validados entram na expressão.

## R3. Names of the Copies

- **Decision**: `<disco>-<nova instância>`; ocupado → sufixo `-2`, `-3`…; acima de 76 caracteres, a
  parte do disco é encurtada, sem terminar em `.`, `-` ou `_`.

## R4. Failures

- **Decision**: nada é apagado automaticamente. A mensagem lista os discos já copiados; se a cópia
  incompleta da instância existir, a orientação da 012 é acrescentada.
