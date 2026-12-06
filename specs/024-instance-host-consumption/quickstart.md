# Quickstart: Instance Host Resource Consumption

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

Guia de validação ponta a ponta para comprovar que a funcionalidade **Instance Host Resource Consumption** (`024`) atende a todos os requisitos, contratos e quality gates do projeto.

## Prerequisites

- Linux AMD64 com Go 1.27 e pré-requisitos do Fyne instalados.
- Lima 2.0.0 ou mais recente (validado até 2.3.0) e ao menos uma instância QEMU em execução para validação manual interativa.

## Automated Verification

Executar todos os quality gates locais:

```sh
make check
```

Executar o pipeline completo incluindo SonarQube (com `SONAR_TOKEN` no ambiente):

```sh
make verify
```

## Manual End-to-End Validation Scenarios

Iniciar a aplicação a partir do código:

```sh
go run ./cmd/lima-desktop
```

### 1. Selected Instance Host CPU and Memory (`SC-001`, `SC-002`)
1. Iniciar uma instância QEMU (Linux ou outro convidado suportado) e selecioná-la na janela.
2. Abrir a aba **Monitoring** e habilitar **Enable instance monitoring**.
3. Na 1ª coleta, confirmar que **Host CPU** aparece como `Not available` (nunca `0%`), enquanto **Host memory** já aparece em unidades IEC (ex.: MiB/GiB) coerente com o PSS dos processos da VM (`ha.pid` + `qemu.pid` + filhos).
4. Aguardar a 2ª coleta: confirmar **Host CPU** exibindo `<pct>% of host · <eq> CPUs`.
5. Comparar os valores com o consumo real do processo QEMU e `virtiofsd`/`hostagent` no host (por exemplo via `cat /proc/$(cat ~/.lima/<nome>/qemu.pid)/smaps_rollup` para `Pss`).
6. Desligar a instância e confirmar que **Host CPU** e **Host memory** deixam de mostrar a última leitura como consumo atual (`Not running`).

### 2. Aggregated Instance Consumption in `Resources` (`SC-003`)
1. Com uma ou mais instâncias em execução, abrir **Resources** na barra superior e habilitar **Enable host monitoring**.
2. Confirmar que **Instances summary** exibe separadamente:
   - **Allocated vCPUs (running)** e **Allocated memory (running)** (totais configurados);
   - **Instances host CPU** e **Instances host memory** (consumo efetivo somado no host) + **Measured instances**.
3. Confirmar que em cenários onde alguma instância em execução não possui leitura completa, o agregado é sinalizado como `Partial`.

### 3. Host Consumption Charts and Layout Fit (`SC-004`, `SC-005`)
1. Na aba **Monitoring**, clicar (e testar `Tab` + `Enter`) em **Host CPU ↗** e **Host memory ↗**.
2. Confirmar abertura do gráfico temporal com unidades adequadas (`% of host` e IEC bytes), atualização ao vivo e fechamento por `Esc` devolvendo o foco ao controle de origem.
3. Redimensionar a janela para `800 × 600` e `1024 × 768` nos temas claro e escuro, confirmando encaixe completo sem cortes nem alteração da altura fixa do quadro de abas.
