# Quickstart: Settings Dialog

**Feature**: [spec.md](spec.md)

1. Abra a aplicação (`go run ./cmd/lima-desktop`) e confira a barra superior:
   `[ ◐ ☀ ☾ ] | [ ↻ ⚙ ? ]`, sem chave inglesa.
2. Clique na engrenagem: abre **Settings** com **Troubleshoot** selecionado na lista à esquerda e o
   conteúdo à direita (log, última falha, avisos e **Check environment again**). Confira em
   **800 × 600** e **1024 × 768**, nos temas claro e escuro.
3. Provoque uma falha numa instância de teste e confira a falha na seção **Troubleshoot**.
4. Use **Open logs folder** e **Check environment again**: a pasta abre; a área fecha e o ambiente é
   verificado de novo.
5. Abra **Settings** de novo, pressione `Tab` até a lista e `Esc`: a área fecha e o foco volta à
   engrenagem.
6. Abra **Help** e confira a linha da barra superior com **Settings (gear)**.
