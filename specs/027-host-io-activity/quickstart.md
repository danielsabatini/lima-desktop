# Quickstart: Host I/O Activity and Simple Monitoring Screens

## 1. Automated

```bash
make verify
```

## 2. Manual (Linux)

1. Abrir o Lima Desktop, clicar em **Resources** e marcar **Enable host monitoring**.
2. Na primeira coleta, confirmar `Not available` em **Disk read**, **Disk write**, **Network RX** e **Network TX**.
3. Gerar escrita em disco (`dd if=/dev/zero of=/tmp/io.test bs=1M count=512 oflag=direct`) e tráfego de rede (download de um arquivo grande); na coleta seguinte, confirmar taxas coerentes.
4. Clicar nos títulos dos cartões (host e aba **Monitoring**) e confirmar que nenhum gráfico abre.
5. Abrir **Settings → Monitoring** e confirmar que só **Collection interval** aparece, sem **History retention**.
6. Desmarcar e marcar **Enable host monitoring** e confirmar `Not available` na primeira coleta seguinte.
7. Selecionar uma instância, clicar no ícone de monitoramento (pulso) da barra de ações, marcar **Enable instance monitoring** e conferir o cartão (nome, sistema, driver, vCPUs, estado, barras, taxas e uptime); confirmar que os detalhes têm só **Overview**, **Storage** e **Network**.
8. Repetir em `800 × 600` e `1024 × 768`, nos temas claro e escuro.
9. Remover `/tmp/io.test`.
