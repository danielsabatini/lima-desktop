# Quickstart: Disk Management

**Feature**: [spec.md](spec.md)

Use uma VM descartável de laboratório e um disco de teste (ex.: `lab-disk`).

1. **Top bar e abertura**: com o Lima pronto, confira o ícone **Disks** antes de **Refresh**. Clique
   para abrir o modal **Disks** e verifique carregamento, lista vazia (ou existente), **Refresh** e
   fechamento por `Esc` (foco volta ao botão **Disks**).
2. **Criar disco**: clique em **New disk**, tente nomes inválidos (`-bad`, `a/b`) e tamanho `0` →
   confira validação inline e **Create** desabilitado. Preencha `lab-disk` e `1` GiB, confira o
   comando copiável (`limactl disk create lab-disk --size 1GiB`) e clique em **Create**. O modal
   fecha e a **Activity** mostra `Type: Disk`, `Name: lab-disk`, `Action: Create`, `Status: Created`.
3. **Anexar em instância desligada**: selecione uma VM `Stopped`, abra **Edit**, marque `lab-disk`
   em **Additional disks**, confira o comando `--set` copiável e salve. Confira a **Activity**
   (`Type: Instance`, `Action: Edit`, `Status: Edited`) e o disco listado em **Instance information**.
4. **Bloqueio de exclusão por referência**: abra **Disks**, selecione `lab-disk` e confira que
   `Configured on` lista a VM desligada e **Delete** está desabilitado com orientação para desanexar
   em **Edit**.
5. **Redimensionar**: com o disco destravado, clique em **Resize**, tente `1` GiB (recusado) e mude
   para `2` GiB. Confirme na **Activity** (`Type: Disk`, `Action: Resize`, `Status: Resized`) e ao
   reabrir **Disks** que `Virtual size` passou a `2.0 GiB`.
6. **Trava ativa vs trava órfã (`Unlock`)**:
   - Inicie a VM com `lab-disk` anexado → no **Disk Manager**, confira que `Locked by` indica a VM
     `Running` e que **Resize**, **Unlock** e **Delete** estão desabilitados com explicação.
   - Desligue a VM; (em ambiente de teste isolado) simule uma trava órfã (`in_use_by` apontando para
     a VM desligada) → confira que **Unlock** fica habilitado, peça confirmação com `Cancel` padrão e
     destrave acompanhando na **Activity** (`Type: Disk`, `Action: Unlock`, `Status: Unlocked`).
7. **Desanexar e excluir**: em **Edit** da VM desligada, desmarque `lab-disk` e salve. Reabra
   **Disks**, clique em **Delete**, tente nome errado (botão bloqueado), digite `lab-disk` e confirme.
   Verifique a remoção na **Activity** e na lista de discos.
8. **Help e dimensões**: abra **Help** e confira a legenda atualizada; valide em `800 × 600` e
   `1024 × 768`, nos temas claro e escuro.
