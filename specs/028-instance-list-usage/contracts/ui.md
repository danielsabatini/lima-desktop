# Contract: Instance List Usage UI

**Feature**: [spec.md](../spec.md)

Textos visíveis em inglês; temas claro e escuro; `800 × 600` e `1024 × 768`.

```text
4 instances · 3 running · 1 stopped            ← sempre, com o inventário carregado
┌──────────────────────────────────────────────────────────┐
│ 🖥 ubuntu-dev                                   ▶ ■ ↻    │
│    Running | Linux | qemu | x86_64                       │
│    4 CPU | 8.0 GiB memory | 60.0 GiB disk                │
│    CPU        24%   Memory      40%   Storage      30%   │
│    ███░░░░░░░░░░    █████░░░░░░░░    ████░░░░░░░░░       │
├──────────────────────────────────────────────────────────┤
│ 🖥 debian-test                                  ▶ ■ ↻    │
│    Stopped | Linux | qemu | x86_64                       │
│    2 CPU | 2.0 GiB memory | 20.0 GiB disk                │
│    CPU          —   Memory        —   Storage        —   │
└──────────────────────────────────────────────────────────┘
```

- A faixa **CPU**, **Memory**, **Storage** aparece em todas as linhas somente com **Host monitoring** habilitado; desabilitado, as linhas voltam à altura atual.
- Percentual inteiro (`24%`) ou `—`; barra fina vazia quando desconhecido.
- Cores: primária abaixo de 80%, alerta a partir de 80%, erro (vermelho) a partir de 90%.
- A contagem usa `running` na cor de sucesso; `stopped` conta as instâncias que não estão em execução; oculta sem instâncias, na tela de setup ou em falha do inventário.
- Seleção, foco, botões rápidos e alertas da linha são preservados.
