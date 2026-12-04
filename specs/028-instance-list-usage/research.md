# Research: Instance List Usage Summary

Verificações em 2026-12-04 no código vigente da `dev` (`internal/inventory/monitoring.go`, `internal/inventory/monitoring_host_processes.go`, `internal/ui/monitoring_loop.go`, `internal/ui/instance_list.go`) e na documentação do `widget.List` do Fyne v2.8.3.

## R1. CPU and Memory per Instance

- **Decision**: Guardar, em `MonitorState.RecordHostProcesses`, o `InstanceHostConsumption` de cada instância em execução que a `024` já calcula para o consumo agregado, e expô-lo por `MonitorState.InstanceUsage`.
- **Rationale**: A atribuição por arquivos PID validados e a proteção contra reutilização de PID já existem e rodam a cada ciclo do host; nenhuma leitura nova é necessária.
- **Alternatives considered**: Métricas do convidado por SSH para todas as VMs (rejeitada na Clarification: custo e só Linux).

## R2. Storage per Instance

- **Decision**: Medir com `Services.AllocatedDirSize` (blocos reais do diretório da instância, `022`) cada instância em execução, no mesmo ciclo do host, e dividir pelo tamanho configurado do disco.
- **Rationale**: Reaproveita a medição já usada para **Host disk used**; o diretório contém o disco raiz, e discos adicionais ficam fora, como na `022`.

## R3. Percentages and Colors

- **Decision**: `CPU = EquivalentCPUs / vCPUs`, `Memory = MemoryBytes / memória configurada`, `Storage = blocos ocupados / disco configurado`, todos limitados a 100%. Níveis: normal `< 80%`, alerta `>= 80%` (`ColorNameWarning`), crítico `>= 90%` (`ColorNameError`).
- **Rationale**: Mesma escala das imagens de referência; cores do tema acompanham claro e escuro.

## R4. Row Height in `widget.List`

- **Decision**: O `instanceList` cria as linhas com a faixa de uso visível ou oculta conforme o monitoramento do host e chama `Refresh` ao mudar, porque o `widget.List` mede a altura das linhas a partir de um item criado por `CreateItem` a cada `Refresh`.
- **Rationale**: Mantém altura uniforme entre linhas e evita espaço vazio com o monitoramento desligado.

## R5. Instance Counts

- **Decision**: Linha acima da lista com `<N> instances · <R> running · <S> stopped`, em que `stopped` conta as instâncias que não estão em execução.
- **Rationale**: Sem estados intermediários na contagem, a soma sempre fecha com o total.
