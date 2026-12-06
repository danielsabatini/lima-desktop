# Network Management Learning Notes

Conceitos de Go e Fyne usados na funcionalidade
[018-network-management](../../specs/018-network-management/spec.md), com localização no código e
documentação oficial.

| Concept | Explanation | Where | Reference |
|---|---|---|---|
| IP prefixes in the standard library | `netip.ParsePrefix` guarda o endereço e o tamanho do prefixo; `Overlaps` detecta sub-redes que se cruzam, mesmo com tamanhos diferentes | `ParseSubnetCIDR` (`internal/lima/network.go`), `CheckNetworkSubnet` (`internal/inventory/networks.go`) | [net/netip](https://pkg.go.dev/net/netip) |
| Network address and neighbours | `Masked()` dá o endereço da rede e `Next()` o seguinte: o gateway do `user-v2` é o 2º endereço | `ParseSubnetCIDR`, `UserV2Gateway` | [netip.Addr.Next](https://pkg.go.dev/net/netip#Addr.Next) |
| Typed constants | `NetworkMode` é um tipo próprio; `Privileged` e `IsBuiltInNetwork` decidem pelo valor, e a criação sempre escreve `user-v2` | `internal/lima/network.go` | [Constants](https://go.dev/blog/constants) |
| Reconciling two outputs | O Lima 2.0.0 omite o nome no JSON; os nomes vêm da tabela somente se todas as outras colunas conferirem | `nameNetworks` | [strings.Fields](https://pkg.go.dev/strings#Fields) |
| From a boolean to a type | Com um terceiro alvo, "não é disco" deixou de significar "é instância"; o rastreador passou a comparar `TargetType` | `Operation.Type`, `canStart` (`internal/inventory/operations.go`) | [Switch](https://go.dev/ref/spec#Switch_statements) |
| Reservation across operations | Um **Edit** que conecta uma rede impede a exclusão dela até terminar | `networkConflict`, `ActiveNetwork` | [sync.Mutex](https://pkg.go.dev/sync#Mutex) |
| Generation counter | Uma leitura que chega depois de substituída é ignorada | `networkState` (`internal/ui/network_status.go`) | [Share memory by communicating](https://go.dev/blog/codelab-share) |
| Arrays sized by a constant | `tabCount`, último valor do `iota`, dimensiona os arrays das abas | `detailTabs` (`internal/ui/details_tabs.go`) | [Iota](https://go.dev/ref/spec#Iota) |
