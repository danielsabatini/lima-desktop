# Quickstart: Instance Creation

**Feature**: [spec.md](spec.md)

```sh
make verify
go run ./cmd/lima-desktop
```

Use nomes começando por `new-` nas instâncias da validação e exclua-as ao final. Não altere outras.

## Validation Scenarios

### US1: Create an Instance from a Template

1. Acione **New instance**. Esperado: modelos carregados, `default` selecionado, **Create**
   desabilitado.
2. Digite o nome de uma instância existente. Esperado: o motivo, com **Create** desabilitado.
3. Escolha `alpine`, nome `new-1`, desmarque **Start after creating** e confirme. Esperado: "Create"
   na **Activity**; ao final "Created" e `new-1` na lista, desligada.
4. `limactl list new-1 --format '{{.Config.Mounts}}'`. Esperado: nenhuma pasta.

### US2: Choose Resources

1. Crie `new-2` com 2 CPUs, 2 GiB e 20 GiB. Esperado: esses valores nos detalhes.
2. Informe CPUs acima do computador. Esperado: o limite, com **Create** desabilitado.
3. Informe um disco maior que o espaço livre. Esperado: aviso, com **Create** habilitado; cancele.

### US3: Share the Home Folder and Start

1. Crie `new-3` com o compartilhamento marcado e **Start after creating**. Esperado: "Created" e
   depois "Start" na **Activity**.
2. `limactl shell new-3 ls "$HOME"` mostra os arquivos, e
   `limactl shell new-3 touch "$HOME/new-3-test"` falha.

### US5: See What Is Happening

1. Crie `new-3` com um modelo ainda não usado, como `rocky`, com **Start after creating**, e abra a
   **Activity**. Esperado: o download como etapa, com o tempo correndo; depois, no **Start**, o boot
   e as fases numeradas.
2. Ao concluir, esperado: etapas recolhidas, exibidas por **Show steps**.
3. Crie `new-4` com o mesmo modelo. Esperado: "Using the system image already downloaded".
4. Recolha a área durante uma operação. Esperado: o resumo com a etapa atual.

### US6: Protect Against Deletion

1. Crie `new-6` com **Protect the instance against deletion** marcado. Esperado: **Protect** na
   **Activity** depois de **Create**, e **Delete** indisponível com o motivo.
2. Acione **Unprotect**. Esperado: confirmação; depois dela, **Delete** disponível.
3. Acione **Protect** e depois **Unprotect** em uma máquina de teste ligada. Esperado: os dois
   funcionam sem desligá-la.
4. Reduza a janela ao mínimo. Esperado: somente o cadeado, ao lado de **Delete**.
5. Desproteja e exclua as máquinas `new-`.

### Instance Information

1. Alterne entre uma máquina protegida e uma sem proteção. Esperado: as mensagens mudam na área
   **Instance information** e nada acima dela se move.
2. Inicie uma máquina. Esperado: a área mostra apenas os motivos das ações; o andamento fica na
   **Activity**.

### US4: Explain Outdated Information

Coberto por teste automatizado.
