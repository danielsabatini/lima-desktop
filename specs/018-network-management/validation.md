# Validation: Network Management

**Feature**: [spec.md](spec.md)

## Automated Checks

`make verify` aprovado em 2026-12-03, em 208 s, depois da última mudança (campos rotulados em 3 colunas
nas abas **Network** e **Storage**, T034): formatação, `go vet` (inclusive macOS e Windows),
`golangci-lint` sem apontamentos, testes (com `-race`, exceto os de interface sem goroutines reais,
research R14), integração com Lima 2.0.0 e 2.3.0, `govulncheck` sem vulnerabilidades conhecidas e
SonarQube **PASSED** (cobertura do código novo 92,2%, duplicação 0,3%, 0 apontamentos abertos).

- O lint apontou, na última mudança, um falso positivo do `gosec` (G101, "pw" no nome
  `ipWhileRunning`) e um parâmetro sem uso; o nome e a assinatura foram corrigidos.
- Na primeira análise, o quality gate reprovou por três apontamentos de complexidade cognitiva
  (`EditRequest.flags`, `TestClientListNetworksContract` e `Window.showOperation`). As funções foram
  divididas, sem mudança de comportamento, e a análise seguinte foi aprovada.
- Antes da decisão R14, `internal/ui` levava 633 s com `-race` e estourava o limite padrão de 10
  minutos do `go test`; agora leva cerca de 80 s.
- A integração cria e exclui redes `user-v2`, lista uma rede `bridged` criada pela CLI, confere os
  nomes também no Lima 2.0.0 (que os omite no JSON), conecta e desconecta redes de uma instância
  desligada preservando as opções de outra entrada e comprova que excluir uma rede em uso faz o Lima
  deixar de informar a configuração da instância.

## Lima Experiments

Feitos com o Lima 2.3.0 em `LIMA_HOME` isolado, sem tocar nas instâncias do responsável:

- Duas redes `user-v2` na mesma instância: o QEMU recusa iniciar (research R12).
- `--gateway=192.168.42.1/24` e `--gateway=10.0.0.0/24`: em ambos os casos o gateway e o DNS da
  instância são o 2º endereço da sub-rede, e o 1º vai para a instância (research R13).

## Manual Validation

O responsável validou na janela real, com a instância `lab-1`:

- A `bridged` conectada impedia a instância de ligar, por falta de preparação com root no computador.
  A análise levou à revisão de escopo para somente `user-v2` (research R11), e a rede foi
  desconectada pelo **Edit**.
- Com a rede `vnet1` (`10.0.0.0/24`) criada pela aplicação como **Lima connection (eth0)**, a
  instância ligou com `eth0` `10.0.0.1/24`, gateway e DNS `10.0.0.2`, `lima-lab-1.internal`
  resolvido, acesso à internet e o disco adicional montado, sem erros no log do agente.
- Um servidor HTTP na porta 8080 da instância foi encaminhado pelo Lima para `127.0.0.1:8080` do
  computador, como esperado; o encaminhamento de portas é tratado na especificação 025.

- A leitura dos IPs pelo convidado (`ip -4 addr`) foi conferida nas instâncias ligadas `lab-1`
  (Debian 13, `10.0.0.1/24`) e `lab-0` (Alpine 3.24, `192.168.5.15/24`).

## Not Verified

- Comunicação entre duas instâncias na mesma rede `user-v2`: só a `lab-1` foi ligada na `vnet1`.
