# Quickstart: Instance Clone

**Feature**: [spec.md](spec.md)

Use uma VM de laboratório desligada (por exemplo, `lab-0`); nunca `smarkee-dev-1`. Ao final, exclua
as cópias criadas.

1. Com a origem **Running**, confira que o ícone **Clone** está desabilitado e que **Instance
   information** explica o motivo.
2. Desligue a origem e clique **Clone**. Confira o título `Clone instance <origem>`, o nome sugerido
   `<origem>-copy`, as notas sobre disco/snapshots e proteção, a caixa **Start after cloning**
   desmarcada e o comando `limactl clone <origem> <origem>-copy`.
3. Digite um nome inválido (`bad name`), o próprio nome da origem e o de outra instância; confira a
   mensagem abaixo de **Name** e **Clone** desabilitado. Pressione Enter: nada acontece.
4. Volte ao nome sugerido e clique **Clone**. Acompanhe `Clone / Cloning… / Cloned` na **Activity**;
   confira que a cópia aparece na lista, fica selecionada, tem os mesmos CPUs, memória e disco e
   está **Not protected**, e que a origem continua igual.
5. Repita a partir de uma origem **Protected**: o diálogo destaca que a cópia nasce desprotegida; a
   origem continua protegida.
6. Clone outra vez com **Start after cloning** marcado: confira `Cloned` seguido de `Start` /
   `Started` da cópia, sem nenhuma operação `Stop` presa na **Activity**.
7. Confira em `~/.local/state/lima-desktop/lima-desktop.log` as linhas `action=Clone` com
   `target=<cópia>`.
8. Exclua as cópias criadas.
