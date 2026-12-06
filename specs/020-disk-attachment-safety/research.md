# Research: Disk Attachment Safety

**Feature**: [spec.md](spec.md)

## R1. Long Disk Names Before Lima 2.3.0

- **Finding**: Em `05-lima-disks.sh`, as versões 2.0.0, 2.0.3, 2.1.0, 2.1.2, 2.2.0 e 2.2.1 formatam o
  disco quando `/dev/disk/by-label/lima-<nome>` não existe; a 2.3.0 consulta o sistema de arquivos
  da partição. O ext4 corta o rótulo em 16 caracteres. Reprodução em 2026-12-03 com Debian 13: no
  2.0.0, o arquivo gravado em `longdiskname1` sumiu no segundo boot e o de `short1` permaneceu; no
  2.3.0, os dois permaneceram.
- **Decision**: antes do 2.3.0, ou com versão desconhecida, limitar a 11 caracteres a criação e o
  anexo.
- **Alternatives considered**: criar o disco com `format: false` (rejeitado: o disco novo não teria
  sistema de arquivos); avisar sem bloquear (rejeitado: perda de dados silenciosa).

## R2. Clone Copies References

- **Finding**: `limactl clone` no 2.0.0 e no 2.3.0 copia `additionalDisks` e não copia os discos.
- **Decision**: bloquear **Clone** pela regra de disponibilidade, que o rastreador também usa na
  revalidação.

## R3. Concurrent Attach

- **Decision**: a revalidação do **Edit** usa uma nova listagem de instâncias e também recusa um
  disco que outra operação em andamento está anexando. A linha de comando continua podendo
  compartilhar; a aplicação então avisa.
