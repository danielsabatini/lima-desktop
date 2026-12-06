# Quickstart: Monitoring Activity, History Charts and Collection Settings

**Feature**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

Guia de validação ponta a ponta para comprovar que a funcionalidade **Monitoring Activity, History Charts and Collection Settings** (`023`) atende a todos os requisitos, contratos e quality gates do projeto.

## Prerequisites

- Linux AMD64 com Go 1.27 e pré-requisitos do Fyne instalados.
- Lima 2.0.0 ou mais recente (validado até 2.3.0) e ao menos uma instância Linux em execução para testes manuais interativos.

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

### 1. Guest Storage I/O and Network I/O (`SC-001`, `SC-002`)
1. Selecionar uma instância Linux em execução, abrir a aba **Monitoring** e habilitar **Enable instance monitoring**.
2. Na 1ª amostra, confirmar que **Storage I/O** e **Network I/O** exibem `Not available`, enquanto **Network total** já exibe o volume acumulado em IEC bytes com `(since boot)`.
3. Aguardar a 2ª amostra e gerar carga simples dentro da VM (ex.: `dd` para disco e download/transferência para rede): confirmar taxas de disco em `B/s`–`GiB/s` e taxas de rede em `bps`–`Gbps`.
4. Confirmar que tráfego em loopback (`lo`) não altera as taxas de **Network I/O**.

### 2. Click-to-Chart History Modals & Per-vCPU Breakdown (`SC-003`, `SC-004`)
1. Na aba **Monitoring**, clicar em **Guest CPU ↗** (e testar também navegação por `Tab` + `Enter`/`Space`): confirmar abertura do gráfico de CPU (0%–100%) com timestamps reais, atualização ao vivo, resumo `Current`/`Min`/`Max` e seção **Per-vCPU** exibindo cada núcleo da VM.
2. Pressionar `Esc` e confirmar fechamento e retorno do foco ao controle **Guest CPU ↗**.
3. Abrir os gráficos de **Guest memory ↗**, **Storage I/O ↗** (distinguindo `Read` sólido e `Write` tracejado) e **Network I/O ↗** (distinguindo `RX` sólido e `TX` tracejado).
4. Abrir **Resources** na barra superior, habilitar **Host monitoring**, aguardar 2+ amostras e clicar em **Host CPU ↗** e **Host memory ↗**: confirmar que o diálogo de gráfico abre sobre **Resources**, atualiza ao vivo e que `Esc` fecha apenas o gráfico mantendo **Resources** aberto com o foco de volta no botão de origem.
5. Desligar a instância monitorada e confirmar que a aba **Monitoring** volta para `Not running`, mas clicar em **Guest CPU ↗** ainda exibe o histórico recente coletado antes do desligamento (identificado como histórico encerrado) até expirar pela janela de retenção.

### 3. Configurable Interval and Retention (`SC-005`, `SC-006`)
1. Abrir **Settings → Monitoring** (confirmando **Troubleshoot** ainda selecionado inicialmente ao abrir **Settings**).
2. Confirmar padrões `5` segundos e `15` minutos; tentar salvar valores inválidos (`0`, `1`, `61`, `abc`, `4`, `61` min) e confirmar recusa inline mantendo a configuração anterior ativa.
3. Alterar para `2` segundos e `5` minutos e clicar em **Apply**: confirmar atualização mais rápida no gráfico aberto e descarte de amostras anteriores a 5 minutos.
4. Fechar e reabrir a aplicação: confirmar que o intervalo (`2 s`) e a retenção (`5 min`) foram preservados, enquanto o histórico reinicia vazio (sem persistência entre execuções).
5. Redimensionar a janela para `800 × 600` e `1024 × 768` nos temas claro e escuro, confirmando encaixe completo da aba **Monitoring** (altura fixa da `019`), **Resources**, diálogo de gráfico e **Settings → Monitoring**.
