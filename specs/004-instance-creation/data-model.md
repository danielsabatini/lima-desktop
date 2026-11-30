# Data Model: Instance Creation

**Feature**: [spec.md](spec.md)

Complementa o [modelo da funcionalidade 001](../001-instance-manager/data-model.md). Tudo em memória.

## CreateRequest

| Field | Description | Rule |
|---|---|---|
| `Name` | Nome da instância | Regra de nomes da 001; não usado por outra instância ou operação ativa |
| `Template` | Nome do modelo, sem `template:` | Um dos modelos listados; letras, números, `.`, `_`, `-` e `/` entre partes; não inicia por `_` ou `-` |
| `CPUs` | Número de CPUs | Inteiro de 1 ao total do computador |
| `MemoryGiB` | Memória em GiB | Inteiro de 1 ao total do computador |
| `DiskGiB` | Disco em GiB | Inteiro de 5 a 100000 |
| `ShareHome` | Pasta pessoal compartilhada, ou vazio | Caminho absoluto sem `,`, `:`, `"` nem quebra de linha |

Um limite desconhecido do computador não é imposto.

## HostResources

| Field | Description |
|---|---|
| `CPUs` | CPUs do computador; zero se desconhecido |
| `MemoryGiB` | Memória total em GiB inteiros; zero se desconhecida |
| `FreeDiskGiB` | Espaço livre no diretório do Lima; negativo se desconhecido |

## Defaults

| Field | Value |
|---|---|
| `CPUs` | Menor entre 4 e o computador |
| `MemoryGiB` | Menor entre 4 e metade do computador, no mínimo 1 |
| `DiskGiB` | 100 |
| `ShareHome` | Vazio |
| Ligar após criar | Marcado |

## Step

| Field | Description | Rule |
|---|---|---|
| `Key` | Identifica a etapa | Uma mensagem com a mesma chave atualiza a etapa atual |
| `Text` | Texto exibido | Redigido, sem caracteres de controle, até 120 caracteres |
| `StartedAt` | Início | |
| `FinishedAt` | Fim | Vazio na etapa atual; preenchido pela etapa seguinte ou pelo fim da operação |

Uma operação guarda até 50 etapas.

## Operation

A criação é uma `Operation` com a ação `Create`.

| Rule | Description |
|---|---|
| Antes de executar | Nova listagem; se o nome existir, não executa (`Discarded`) |
| Sucesso | Código zero e instância listada |
| Falha com a instância listada | Sugere excluí-la; se não estiver `Stopped`, informa o comando da CLI. Não vale quando o nome já existia |
| Aviso de demora | Após 10 minutos |
| Ligar após criar | Nova operação `Start`, somente após `Succeeded` e com a aplicação aberta |
| Proteger após criar | Operação `Protect` após `Succeeded`, antes do início; o início não depende do resultado dela |
| `Protect` e `Unprotect` | Permitidas nos estados `Stopped`, `Running` e `Broken`; sucesso quando a listagem mostra o novo valor de `protected` |

## Mount

| Field | Description | Rule |
|---|---|---|
| `Location` | Pasta do computador que a instância alcança | Redigida; a pasta pessoal é "~" |
| `Writable` | Se a instância pode alterá-la | Falso quando o Lima não informa |

`Instance.MountsKnown` distingue "nenhuma pasta" de uma configuração não informada.
