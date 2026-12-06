# Quickstart: Dialog System (Flat Editorial)

## Prerequisites

- Lima instalado, com ao menos uma instância parada e uma em execução.

## Automated

Durante o desenvolvimento:

```sh
go test ./internal/ui -count=1
```

Ao final de todas as mudanças (conforme combinado com o responsável):

```sh
make verify
```

## Manual

1. Selecionar uma instância ligada e clicar em **Stop**: conferir selo âmbar, cabeçalho com `×`,
   faixa suave com comando e **Copy**, e rodapé tingido com **Cancel** e **Stop** (âmbar) à
   direita. Fechar com `×` e confirmar retorno de foco.
2. Selecionar uma instância parada e clicar em **Delete**: conferir selo vermelho, campo de nome,
   botão **Delete** vermelho desabilitado até o nome exato ser digitado.
3. Abrir **Settings**:
   - Conferir barra lateral esquerda tingida de cima a baixo (**Settings**, **Troubleshoot**,
     **Monitoring**).
   - Em **Troubleshoot**, conferir que o caminho do arquivo de log aparece inteiro sem barra de
     rolagem horizontal, com **Copy** ao lado e **Open logs folder** / **Check environment again**
     alinhados à direita.
   - Alternar para **Monitoring** com o mouse e com `Tab`/setas, conferir as linhas e o campo de
     intervalo. Fechar com `Esc` e confirmar foco de volta no botão **Settings**.
4. Abrir **Help**, **CLI** de uma instância e **Show details** na **Activity**: conferir a mesma
   moldura, rolagem e rodapé com **Close** à direita.
5. Repetir nos temas **Claro** e **Escuro** e nos tamanhos `800 × 600` e `1024 × 768`, inclusive
   alternando o tema com um diálogo aberto. Referência: [contracts/ui.md](contracts/ui.md).
