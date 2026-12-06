# Contract: Single Instance Channel

**Feature**: [../spec.md](../spec.md) (FR-057) | **Research**: [../research.md](../research.md) (R13)

Canal local entre uma nova cópia da aplicação e a cópia já em execução do mesmo usuário.

## Transport

- Socket de domínio Unix, criado somente enquanto a aplicação está aberta.
- Diretório privado ao usuário, com permissão `0700`, e socket com permissão `0600`; caminho
  isolado em `internal/platform`:
  - Linux: `$XDG_RUNTIME_DIR/lima-desktop/instance.sock` (fallback: diretório temporário por
    usuário).
  - macOS: `<os.TempDir()>/lima-desktop/instance.sock`.
  - Windows: `<os.UserCacheDir()>\lima-desktop\instance.sock`.
- Nenhuma porta de rede é aberta.

## Protocol

| Step | Client (nova cópia) | Server (cópia em execução) |
|---|---|---|
| 1 | Conecta ao socket | Aceita a conexão |
| 2 | Envia `focus\n` | Atende uma conexão por vez; lê no máximo 16 bytes, com prazo de 1 s; conexão ociosa é encerrada no prazo |
| 3 | — | Mensagem igual a `focus\n`: responde `ok\n`, chama `RequestFocus()` via `fyne.Do` e exibe o aviso "Lima Desktop is already running". Qualquer outra mensagem: fecha a conexão sem resposta e registra em log. |
| 4 | Lê `ok\n` (prazo de 1 s), escreve no stderr "Lima Desktop is already running" e encerra com código 0 | Fecha a conexão |

## Startup Decision

| Condition on connect | Action |
|---|---|
| Conexão aceita | Executar o protocolo como cliente e encerrar, mesmo sem a resposta `ok` |
| Conexão recusada ou socket inexistente | Remover o socket obsoleto, se houver, escutar e seguir a inicialização |
| Erro de permissão, diretório de outro usuário, link simbólico, permissão de escrita para grupo ou outros (Unix), ou `instance.sock` que não é um socket (nunca é removido) | Registrar em log e seguir sem instância única, exibindo um aviso no Troubleshoot (R13) |

A verificação acontece antes da abertura do log, para que uma segunda cópia nunca escreva nele. O
pedido `focus` válido é atendido mesmo que o cliente já tenha encerrado a conexão.

## Shutdown

O socket é fechado e removido no encerramento normal. Um socket obsoleto deixado por falha é
tratado na inicialização seguinte (conexão recusada).
