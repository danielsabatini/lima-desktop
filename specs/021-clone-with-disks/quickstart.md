# Quickstart: Clone with Additional Disks

**Feature**: [spec.md](spec.md)

Em um `LIMA_HOME` de laboratório com Lima 2.3.0 e uma VM descartável:

1. Anexe dois discos, um com ponto de montagem personalizado. Grave um arquivo diferente em cada
   disco e desligue a instância.
2. Abra **Clone** e confira os nomes `<disco>-<nova instância>` e os comandos em **CLI**. Confirme
   o clone e acompanhe na **Activity** uma etapa por disco e uma etapa para clonar a instância.
3. Inicie a cópia. Confira os arquivos nos mesmos caminhos do convidado e altere um deles.
4. Inicie a original e confirme que o arquivo permaneceu inalterado. Em **Disks**, confira que a
   original e a cópia referenciam discos distintos.
5. Confira se o diálogo e a **Activity** continuam utilizáveis em 800 × 600 e 1024 × 768 nos temas
   claro e escuro.
