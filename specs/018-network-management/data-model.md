# Data Model: Network Management

**Feature**: [spec.md](spec.md)

Estende `Instance`, `EditRequest`, `TargetType`, `Request` e `Operation` em memória. O Lima permanece
como única fonte da verdade (SSOT).

## Network & NetworkMode (new, `internal/lima`)

Representa uma rede gerenciada pelo Lima (`limactl network list --json`, reconciliada com
`limactl network list` quando `name` vier omitido no Lima 2.0.0).

```go
type NetworkMode string

const (
    NetworkModeUserV2  NetworkMode = "user-v2"
    NetworkModeShared  NetworkMode = "shared"
    NetworkModeHost    NetworkMode = "host"
    NetworkModeBridged NetworkMode = "bridged"
)
```

| Field | Type | Description | Rule |
|---|---|---|---|
| `Name` | `string` | Identificador da rede | Obrigatório; validar com `ValidateName` antes de qualquer comando |
| `Mode` | `NetworkMode` | Modo da rede (`user-v2`, `shared`, `host`, `bridged`, ou valor bruto informado) | — |
| `Gateway` | `string` | Endereço IPv4 do gateway (ex.: `192.168.104.1`), ou `""` para `bridged` | — |
| `Netmask` | `string` | Máscara IPv4 em notação decimal (ex.: `255.255.255.0`), ou `""` | — |
| `DHCPEnd` | `string` | Último IPv4 da faixa DHCP (ex.: `192.168.105.254`), ou `""` | — |
| `Interface` | `string` | Interface/bridge do host no modo `bridged` (ex.: `br0`, `en0`), ou `""` | — |

Métodos auxiliares puros em `lima.Network`:

- `BuiltIn() bool`: `true` para `user-v2`, `shared`, `host` e `bridged`.
- `Privileged() bool`: `true` quando `Mode` é `shared`, `host` ou `bridged`.
- `Prefix() (netip.Prefix, bool)`: converte `Gateway` + `Netmask` no prefixo CIDR (`netip.Prefix`, ex.:
  `192.168.104.1/24`) usando `net/netip`.
- `CIDR() string`: retorna `"<Gateway>/<bits>"` quando `Prefix()` é válido, ou `Gateway` caso contrário.

## InstanceNetwork (new, `internal/lima`)

Representa uma entrada decodificada de `config.networks` em `limactl list --json`.

| Field | Type | Description | Rule |
|---|---|---|---|
| `Lima` | `string` | Nome da rede `limactl network` conectada (`lima: <name>`), ou `""` | Presente nas redes gerenciadas pelo Lima |
| `Socket` | `string` | Caminho de socket `socket_vmnet` não gerenciado, se configurado, ou `""` | Redigido com `lima.Redactor` (`~`) |
| `VZNAT` | `bool` | `true` quando a entrada usa `vzNAT: true` | — |
| `VNL` | `string` | Virtual Network Locator legado, se configurado, ou `""` | Redigido com `lima.Redactor` (`~`) |
| `Interface` | `string` | Nome da interface dentro do convidado (ex.: `lima0`), ou `""` | — |
| `MACAddress` | `string` | Endereço MAC atribuído pelo Lima ou configurado no YAML | — |

Extensão em `lima.Instance`:

| Field | Type | Description |
|---|---|---|
| `Networks` | `[]InstanceNetwork` | Redes adicionais configuradas na instância (`config.networks`) |
| `NetworksKnown` | `bool` | `true` quando `config` foi reportado (mesma regra de `MountsKnown` e `AdditionalDisksKnown`) |

## NetworkRequest (new, `internal/lima`)

```go
type NetworkRequest struct {
    Name    string
    Action  Action // ActionCreate (somente user-v2) ou ActionDelete
    Subnet string  // sub-rede IPv4 (ex.: "10.0.0.0/24"); vazio em ActionDelete
}
```

Regras de validação em `NetworkRequest.args()`:

- `Action` MUST ser `ActionCreate` ou `ActionDelete`.
- `Name` MUST satisfazer `lima.ValidateName(Name) == nil`.
- Em `ActionCreate`, `Subnet` MUST satisfazer `ParseSubnetCIDR(Subnet)` (IPv4, endereço da rede,
  prefixo `/8` a `/30`); o comando leva `--mode=user-v2 --gateway=<Subnet>` (research R11, R13).
- `UserV2Gateway(subnet)` é o 2º endereço da sub-rede, o gateway e DNS que o Lima usa.
- Em `ActionDelete`: `Subnet` MUST ser vazio, e `Name` MUST NOT ser uma das redes padrão do Lima
  (research R9).

## EditRequest (extension, `internal/lima`)

| Field | Type | Description | Rule |
|---|---|---|---|
| `AttachNetworks` | `[]string` | Redes `lima:<name>` a adicionar em `.networks` | Cada nome MUST satisfazer `lima.ValidateName`, sem duplicatas nem interseção com `DetachNetworks` |
| `DetachNetworks` | `[]string` | Redes `lima:<name>` a remover de `.networks` | Cada nome MUST satisfazer `lima.ValidateName`, sem duplicatas |

`EditRequest.validate()` passa a considerar alterações em `AttachNetworks` ou `DetachNetworks` como
mudança válida mesmo quando os demais campos não mudam.

## TargetType, Request & Operation (extension, `internal/inventory`)

```go
const (
    TargetInstance TargetType = "Instance"
    TargetDisk     TargetType = "Disk"
    TargetNetwork  TargetType = "Network"
)
```

| Field | Type | Description | Rule |
|---|---|---|---|
| `Request.Target` | `TargetType` | `TargetInstance`, `TargetDisk` ou `TargetNetwork` | Isola concorrência por `(TargetType, Name)` |
| `Request.Networks` | `NetworkListFunc` | `func(context.Context) ([]lima.Network, error)` | Obrigatório para operações de rede e para `RequireNetworks` em `Edit` |
| `Request.Network` | `lima.NetworkRequest` | Dados solicitados na criação de rede | Usado na revalidação de sobreposição de sub-rede e na confirmação |
| `Request.RequireNetworks` | `[]string` | Redes que `Edit` está conectando | Revalidadas antes do `Edit` e reservadas contra `Delete` concorrente |
| `Operation.AttachingNetworks` | `[]string` | Redes que uma edição ativa está conectando | Impede `Delete` da rede enquanto a edição corre |

### Pure Rules (`internal/inventory/networks.go`)

1. **DefaultUserModeSubnet**: `192.168.5.0/24` (sub-rede reservada pela rede *user-mode* padrão do
   Lima).
2. **NetworkInstances(networkName, instances)**: retorna os nomes ordenados das instâncias que possuem
   `Lima == networkName` em `instance.Networks`.
3. **CheckNetworkName(typed, existing)**: valida `ValidateName(name)` e verifica se já existe rede com
   o mesmo nome em `existing`.
4. **CheckNetworkSubnet(cidr, existing)**: valida a sub-rede com `lima.ParseSubnetCIDR` (indicando o
   endereço da rede quando outro endereço é digitado) e verifica se
   `prefix.Masked()` se sobrepõe (`Overlaps`) a `DefaultUserModeSubnet` ou ao prefixo de qualquer rede
   em `existing`, retornando mensagem explícita com o nome da rede conflitante.
6. **NetworkAttachBlock(network, hostOS, limaVersion)**: em host `linux` com Lima anterior à `2.3.0`
   (ou versão desconhecida), explica que uma rede `shared`, `host` ou `bridged` conectada pela CLI não
   funciona com esse Lima; usada somente nas notas de **Instance information**.
7. **PrimaryNetwork(instance, modes)**: nome da primeira rede `user-v2` de `instance.Networks`, que o
   Lima usa como `eth0`, ou `""` para a rede *user-mode* padrão; `known == false` enquanto o modo de
   uma rede anterior for desconhecido.
8. **PrimaryChangeProblem(instance, modes, primary, additional)**: recusa trocar a conexão do Lima
   enquanto outra `user-v2` continua selecionada entre as adicionais.
9. **CheckNetworkAction(env, network, view, action)**:
   - Pré-condições comuns: `env.Readiness == environment.Ready`, `lima.ValidateName(network.Name) == nil`,
     `!view.NetworkActive`.
   - `ActionDelete`:
     - bloqueado se `network.BuiltIn()` (`"Default Lima networks cannot be deleted"`);
     - bloqueado se `!view.InstancesKnown` ou se alguma instância tiver `!instance.NetworksKnown`;
     - bloqueado se `len(NetworkInstances(network.Name, view.Instances)) > 0`
       (`"The network is connected to <instances>. Disconnect it in Edit first"`).
10. **Revalidation & Confirmation (`Tracker`)**:
   - `Create`: revalida nova `NetworkListFunc`, verificando nome livre e ausência de sobreposição de
     sub-rede; confirma rede presente com `observed.Mode == "user-v2"`.
   - `Delete`: revalida nova `NetworkListFunc` **e** nova `ListFunc` (instâncias), exigindo rede
     presente, não padrão, `NetworksKnown` em todas as instâncias, nenhuma instância conectada e
     nenhuma edição ativa conectando a rede; confirma rede ausente.
   - Falha de qualquer listagem na revalidação descarta a operação (`StateDiscarded`).
   - Falha na confirmação após a janela de 10 s encerra como `StateUnconfirmed`.
