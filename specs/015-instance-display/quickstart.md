# Quickstart: Instance Graphical Display

**Feature**: [spec.md](spec.md)

Use a `debian-13-gui` (kernel genérico e Plasma) e uma VM sem ambiente gráfico (`lab-*`).

1. Com a `debian-13-gui` ligada sem VNC, confira **Display** desabilitado com o motivo de ligar a
   tela no **Edit**.
2. Desligue, abra **Edit**, marque **Graphical display (VNC)**: o comando mostra `--set`. Salve e
   acompanhe a **Activity**.
3. Inicie e clique **Display**: o `remote-viewer` abre sem pedir senha. Feche-o: a VM continua.
4. Confira as notas de resolução e, numa `lab-*` com VNC e kernel `cloud`, o aviso de driver.
5. Em **CLI**, confira o comando sem a senha. No log, confira que a senha não aparece.
6. Desmarque a opção no **Edit**: **Display** volta a explicar o motivo.
