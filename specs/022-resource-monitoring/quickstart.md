# Quickstart: Resource Monitoring

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

Guia de validação ponta a ponta para comprovar que a funcionalidade **Resource Monitoring** (`022`) atende a todos os requisitos, contratos e quality gates do projeto.

## Prerequisites

- Linux AMD64 com Go 1.27 e pré-requisitos do Fyne instalados (ver `specs/001-instance-manager/quickstart.md`).
- Lima 2.0.0 ou mais recente (validado até 2.3.0) e ao menos uma instância Linux para validação manual interativa.

## Automated Verification

Executar os quality gates completos do repositório:

```sh
make check
```

O comando verifica:
- formatação (`gofmt`) e análise estática (`go vet` nativo e multiplataforma para `GOOS=darwin` e `GOOS=windows`);
- `golangci-lint` (incluindo `gosec`);
- testes unitários e de contrato com `-race` em `internal/platform`, `internal/lima` e `internal/inventory`, além dos testes de concorrência e de UI em `internal/ui` (incluindo `800 × 600` e `1024 × 768`, temas claro e escuro);
- testes de integração contra Lima **2.0.0** e **2.3.0**;
- `govulncheck`.

Para validar o quality gate completo com SonarQube (requer `SONAR_TOKEN`):

```sh
make verify
```

## Manual End-to-End Validation Scenarios

Iniciar a aplicação a partir do código:

```sh
go run ./cmd/lima-desktop
```

### 1. Default Disabled State and Settings Synchronization (`SC-001`, `SC-006`)
1. Abrir a aplicação com preferências limpas.
2. Abrir **Settings** (engrenagem) e confirmar que **Troubleshoot** continua selecionado inicialmente; clicar em **Monitoring** na lista de seções e confirmar que **Host monitoring** e **Instance monitoring** estão desmarcados.
3. Fechar **Settings** com `Esc`, selecionar uma instância Linux em execução e abrir a aba **Monitoring**: confirmar estado `Disabled` e ausência de coleta ativa.
4. Abrir **Resources** na barra superior (ao lado de **Disks** e **Networks**): confirmar que o monitoramento do host aparece `Disabled`, enquanto o resumo consolidado das instâncias já é exibido.
5. Abrir **Help** (`?`) e confirmar que o ícone **Resources** aparece na legenda da barra superior.

### 2. Host Resources and Overcommit Overview (`SC-005`)
1. No diálogo **Resources**, marcar **Enable host monitoring**.
2. Na primeira coleta, confirmar que CPUs lógicas, memória e armazenamento do `LIMA_HOME` aparecem em unidades IEC, enquanto **Host CPU** aparece como `Not available` até o ciclo seguinte (~5 s).
3. Após ~5 s, confirmar atualização de **Host CPU** (`%`) e **Last updated**, e comparar memória/disco com `free -h` e `df -h "$LIMA_HOME"` no terminal.
4. Confirmar que **Instances summary** distingue claramente `Allocated vCPUs (running)` e `Allocated memory (running)` da capacidade do host, inclusive com aviso de *overcommit* se a soma exceder o host.
5. Pressionar `Esc` e confirmar que o foco volta ao botão **Resources**; abrir **Settings → Monitoring** e confirmar que **Host monitoring** está marcado.

### 3. Selected Linux Instance Monitoring (`SC-002`, `SC-003`, `SC-004`)
1. Selecionar uma instância Linux `Running` e abrir a aba **Monitoring**.
2. Marcar **Enable instance monitoring** na própria aba.
3. Conferir que na 1ª amostra **Guest CPU** aparece como `Not available` (nunca `0%`), enquanto memória, swap, disco raiz, kernel, uptime e **Host disk used** são exibidos.
4. Após ~5 s, conferir **Guest CPU** (`%` + vCPUs) separado de **Load average**, e comparar memória/disco/uptime com os valores dentro da VM via `limactl shell <nome>`.
5. Confirmar que **Host disk used** corresponde ao espaço real em disco do diretório da instância (comparar com `du -sh ~/.lima/<nome>`), distinto de `Allocated disk`.
6. Trocar para uma instância `Stopped` (ou Windows/FreeBSD se houver) e confirmar que a aba **Monitoring** permanece selecionada, nenhuma coleta do guest ocorre, a VM desligada não inicia e o estado aparece claramente (`Not running` / `Linux guests only`).

### 4. Lifecycle, Persistence and Clean Shutdown (`SC-006`, `SC-007`, `SC-008`, `SC-009`)
1. Com **Instance monitoring** habilitado em uma instância Linux `Running`, reiniciar a instância e confirmar que **Guest CPU** volta a `Not available` na primeira leitura pós-reboot antes de recalcular normalmente.
2. Desligar a instância e confirmar que a última amostra do guest deixa de aparecer como uso atual (`Not running`).
3. Fechar e reabrir o Lima Desktop: confirmar que as escolhas em **Settings → Monitoring** foram preservadas e que as VMs em execução continuaram rodando normalmente sem nenhum processo órfão do Lima Desktop.
4. Redimensionar a janela para `800 × 600` e `1024 × 768` nos temas claro e escuro, confirmando que a barra superior, as 4 abas (`Overview`, `Storage`, `Network`, `Monitoring`), **Resources** e **Settings** cabem sem cortar controles.
