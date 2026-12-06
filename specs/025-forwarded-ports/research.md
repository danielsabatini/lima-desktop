# Research: Forwarded Ports

**Feature**: [spec.md](spec.md)

Verificações realizadas em 2026-12-03 no código-fonte oficial do Lima (**2.1.0**, **2.2.0** e
**2.3.0**) e em saídas reais de `limactl watch --json --history` nas instâncias `lab-0` (Alpine),
`lab-1` (Debian) e `lab-2` (Fedora).

## R1. Event Source and Version Support (`limactl watch --json --history`)

- **Finding**: Em `pkg/hostagent/events/events.go`, o campo `Status.PortForward` foi introduzido
  junto com o `limactl watch` no **Lima 2.1.0** e manteve exatamente a mesma estrutura no **2.2.0** e
  no **2.3.0**:
  ```json
  {
    "instance": "lab-1",
    "event": {
      "time": "2026-12-03T17:55:40.497856988-03:00",
      "status": {
        "running": true,
        "sshLocalPort": 43477,
        "portForward": {
          "type": "forwarding",
          "protocol": "tcp",
          "guestAddr": "0.0.0.0:8080",
          "hostAddr": "127.0.0.1:8080"
        }
      }
    }
  }
  ```
  Os valores de `type` são `forwarding`, `not-forwarding`, `stopping` e `failed` (este último com
  `error`). No **Lima 2.0.0**, `limactl watch` não existe.
- **Decision**: Reutilizar o `limactl watch --json --history` que `Window.startWatch` já mantém em
  execução desde o Lima 2.1.0 (`lima.WatchMinimumVersion`), sem lançar novo subprocesso nem ler
  `ha.stdout.log` diretamente (Princípio IV). Para Lima < 2.1.0, exibir `Shown from Lima 2.1.0`.
- **Alternatives considered**: Ler `$LIMA_HOME/<instância>/ha.stdout.log` diretamente (rejeitado:
  arquivo interno sem contrato de estabilidade, contra o Princípio IV); inspecionar sockets do host
  via `ss`/`/proc/net` (rejeitado: OS-específico e não associa porta à instância com segurança).

## R2. Replay, Idempotency and Dual-Stack (`0.0.0.0` + `[::]`) Deduplication

- **Finding (replay)**: Em `pkg/hostagent/hostagent.go`, `emitEvent` limpa `RequirementProgress` após
  emitir, mas **não limpa** `PortForward` de `a.currentStatus`. Observado na saída real da `lab-1`:
  o último evento `forwarding` de `[::]:5353` foi reemitido no evento seguinte junto com
  `requirementProgress` (`done: true`).
- **Finding (dual-stack)**: Serviços que escutam em IPv4 e IPv6 no convidado geram dois eventos
  distintos com o mesmo `hostAddr` (observado em `lab-1` e `lab-2`):
  - `{"type":"forwarding","protocol":"udp","guestAddr":"0.0.0.0:5353","hostAddr":"127.0.0.1:5353"}`
  - `{"type":"forwarding","protocol":"udp","guestAddr":"[::]:5353","hostAddr":"127.0.0.1:5353"}`
- **Decision**:
  - Armazenar o estado interno por chave `(protocol, guestAddr)` para que reemissões sejam
    idempotentes e para que `stopping` de `0.0.0.0:5353` não remova `[::]:5353` enquanto ela ainda
    estiver ativa.
  - Na projeção para exibição (`PortForwards.List`), extrair a porta do convidado (ex.: `5353` de
    `0.0.0.0:5353` e `[::]:5353`) e consolidar entradas ativas com o mesmo
    `(protocol, guestTarget, hostAddr)` em uma única linha, ordenadas por protocolo (`tcp`, `udp`,
    `unix`), número da porta e endereço.
  - Ignorar `not-forwarding` (portas recusadas pelas regras do Lima, como `:22`, `127.0.0.53:53` e
    `:68`).

## R3. Lifecycle Reset on `exiting`, Instance Stop and Watch Restart

- **Finding**: Ao desligar uma instância, o `hostagent` emite `status.exiting: true` e encerra. Em
  uma parada forçada, `exiting` pode não chegar, mas a listagem seguinte mostra a instância fora de
  `Running`. Quando a janela reinicia o `watch` (renomear, clonar ou trocar ambiente), `stopWatch`
  cancela o processo anterior e inicia um novo com `--history`.
- **Decision**:
  - `PortForwards.Apply` limpa todas as portas da instância ao receber `event.Exiting == true` e
    também quando inicia um novo boot após `exiting`.
  - Na UI, portas só são exibidas quando `instance.State == lima.StateRunning` (caso contrário mostra
    `Not running`).
  - `stopWatch()` chama `w.ports.Reset()` junto de `w.phases.Reset()`.

## R4. Untrusted Guest Input and Exposure Warning (Security — Principle I)

- **Finding**: O próprio teste upstream do Lima (`pkg/hostagent/portforward_test.go`) documenta que um
  convidado comprometido pode tentar injetar sequências de escape ANSI em `guestAddr`. Além disso,
  regras `hostSocket` podem conter o caminho da pasta pessoal do usuário em `hostAddr`.
- **Decision**:
  - Em `internal/lima/watch.go`, aceitar apenas `protocol` em `{"tcp", "udp", "unix"}` e `type` em
    `{"forwarding", "stopping", "failed", "not-forwarding"}`; descartar eventos com `guestAddr` vazio
    (ou `hostAddr` vazio em `forwarding`).
  - Sanitizar `guestAddr`, `hostAddr` e `error` com `cleanText(..., redactor)` (remove caracteres de
    controle/ANSI, limita tamanho e redige a pasta pessoal como `~`).
  - Detectar exposição fora de loopback usando `net.SplitHostPort` + `netip.ParseAddr` (biblioteca
    padrão do Go): se o IP de `hostAddr` for válido e `!addr.IsLoopback()` (ex.: `0.0.0.0` ou `[::]`),
    sinalizar para **Instance information** alertar o usuário.

## R5. Live UI Refresh Without Polling Overhead

- **Finding**: Hoje `Window.startWatch` entrega eventos apenas para `w.phases.Apply(event)`, e a
  interface só lê `phases` no próximo ciclo de polling (2 s). Para portas encaminhadas, atualizar a
  seleção imediatamente quando chegar um `portForward` relevante evita atraso perceptível ao subir ou
  parar um servidor local, sem disparar novos comandos ao Lima.
- **Decision**: Quando `apply(event)` receber um evento que altera `w.ports` (`event.PortForward !=
  nil || event.Exiting`), agendar via `w.dispatch.onUI` uma atualização leve da aba **Network** e de
  **Instance information** somente se `event.Instance == w.listing.selected`. Como `setText` só redesenha
  quando o texto muda, eventos repetidos ou irrelevantes não causam custo nem perdem seleção de texto.
