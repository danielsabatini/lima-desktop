# Quickstart: Visual Identity

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

Pré-requisitos: os da [funcionalidade 001](../001-instance-manager/quickstart.md).

## Checks

```sh
make verify
go run ./cmd/lima-desktop
```

## Validation Scenarios

### US1: Readable Interface

1. Selecione uma instância em execução. Esperado: Start desabilitado, legível e diferente das ações
   disponíveis.
2. Use somente Tab, setas e Espaço. Esperado: o controle com foco, inclusive a lista, é identificável.
3. Reduza a janela ao mínimo e abra cada diálogo. Esperado: nada cortado nem sobreposto.

### US2: Own Color Palette

1. Abra a aplicação com o sistema em tema claro e depois em tema escuro. Esperado: a paleta aprovada
   em cada variante.

### US3: Application Icon

1. Com `LIMA_HOME` apontando para um diretório vazio, abra a aplicação. Esperado: ícone no estado
   vazio.
2. Execute `make install-icon` e abra a aplicação. Esperado: ícone na janela e na barra de tarefas, e
   nenhum item novo no menu.
3. Execute `make uninstall-icon`. Esperado: os dois arquivos removidos.
