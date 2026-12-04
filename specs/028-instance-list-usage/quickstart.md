# Quickstart: Instance List Usage Summary

## 1. Automated

```bash
make verify
```

## 2. Manual (Linux, QEMU)

1. Com instâncias em execução e paradas, conferir acima da lista `<N> instances · <R> running · <S> stopped`.
2. Abrir **Resources** e marcar **Enable host monitoring**; fechar.
3. Conferir que cada linha ganha **CPU**, **Memory** e **Storage**; na primeira coleta, **CPU** mostra `—`.
4. Na coleta seguinte, conferir os percentuais; gerar carga numa VM (`limactl shell <vm> -- sh -c 'yes > /dev/null'`) e conferir a barra de CPU amarela/vermelha.
5. Conferir `—` nas VMs paradas.
6. Desmarcar **Enable host monitoring** e conferir que as linhas voltam à altura anterior.
7. Repetir em `800 × 600` e `1024 × 768`, nos temas claro e escuro.
