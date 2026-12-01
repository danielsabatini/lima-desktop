# Contract: User Interface

**Feature**: [../spec.md](../spec.md)

Textos da interface em inglês. Sem tooltips.

## Details Action Bar

| Element | State | Behaviour |
|---|---|---|
| Botão de ícone **Clone** (duas folhas sobrepostas), entre **Edit** e **Delete** | Habilitado pela regra de `ActionClone` | Abre o diálogo **Clone instance**; quando indisponível, o motivo aparece em **Instance information** junto com os das demais ações |

## Clone Instance Dialog

Título: `Clone instance <origem>`.

| Element | Text / State | Behaviour |
|---|---|---|
| Campo `Name` | Sugestão de `SuggestCloneName` | Validado em tempo real com as mensagens de `CheckName` (ou `"Name cannot be empty."`); Enter não confirma |
| Nota | `"The copy includes the whole disk, with its snapshots."` | Sempre visível |
| Nota de proteção | `"The copy is not protected against deletion."` | Sempre visível; em origem protegida aparece em destaque de aviso |
| Aviso de espaço | `"The copy may need about <n> GiB, more than the free space (<m> GiB)."` | Somente quando as duas medições forem conhecidas e o tamanho exceder o espaço livre; não bloqueia |
| Caixa `Start after cloning` | Desmarcada | Quando marcada, encadeia `Start` da cópia após `Cloned` |
| Comando equivalente | `limactl clone <origem> <cópia>` com botão de copiar | Mostrado somente com nome válido; caso contrário, `"Fix the values above to see the command."` |
| Botões | `Cancel` e `Clone` | `Clone` habilitado só com nome válido; `Esc` cancela |

## Activity and Selection

- Ação `"Clone"`, em andamento `"Cloning…"`, concluída `"Cloned"`; a linha mostra a origem.
- Após `Cloned`, a janela seleciona a cópia quando a origem estava selecionada (ou nada estava).
- Com **Start after cloning**, segue uma linha `Start` da cópia; em falha do `Clone`, nenhum `Start`.
- O diálogo **CLI commands** não lista `clone`, que depende do nome escolhido no diálogo.

## Help

A linha das ações de gerenciamento passa a incluir **Clone** (duas folhas).

## Identity Reset (revision)

No diálogo **Clone instance**, entre as notas e **Start after cloning**:

| Element | Text / State | Behaviour |
|---|---|---|
| Caixa `Reset guest identity on first start` | Desmarcada; desabilitada se o convidado não for Linux | Altera o comando equivalente |
| Explicação | `"New machine ID and SSH host keys. Users, files and credentials are still copied."` | Sempre visível quando a caixa está habilitada |
| Motivo | `"Only the identity of Linux guests can be reset."` | Substitui a explicação quando a caixa está desabilitada |
| Comando equivalente | Inclui `--set` e a remoção do `ssh.known_hosts` | Rola dentro do diálogo; copiado por inteiro |
