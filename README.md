# Lima Desktop

Aplicação desktop open source para administração de máquinas virtuais gerenciadas pelo
[Lima](https://lima-vm.io/).

## Status

Em desenvolvimento inicial, sem versão publicada. Já é possível diagnosticar o ambiente Lima,
visualizar as instâncias, seus detalhes e sistema operacional e iniciar, desligar, reiniciar e
excluir instâncias. A lista é atualizada automaticamente. A exclusão é confirmada pela digitação do
nome e nunca é forçada.

## Project Rules

| Document | Content |
|---|---|
| [`.specify/memory/constitution.md`](.specify/memory/constitution.md) | Princípios obrigatórios de segurança, arquitetura, qualidade, documentação e governança |
| `docs/architecture.md` | Estrutura vigente do repositório, responsabilidades e dependências entre pacotes; ainda não criado; faz parte da primeira funcionalidade |
| [`specs/`](specs/) | Especificações, planos e tarefas por funcionalidade |

## Development

Os pré-requisitos e o guia de preparação estão em
[`specs/001-instance-manager/quickstart.md`](specs/001-instance-manager/quickstart.md).

## License

Distribuído sob a [Apache License 2.0](LICENSE).
