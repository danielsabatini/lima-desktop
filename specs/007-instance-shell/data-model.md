# Data Model: Instance Shell

| Field | Meaning | Rule |
|---|---|---|
| `ShellRequest.Name` | Instância escolhida | Nome válido conforme `lima.ValidateName`; elegibilidade verificada em uma nova listagem |
| `ShellRequest.LimaPath` | Executável usado pelo app | Caminho absoluto obtido pela descoberta do ambiente |

**Activity** acompanha apenas a solicitação de abertura: solicitada, em andamento e finalizada
como entregue ao lançador, recusada ou com erro. A sessão em si não é modelada nem persistida.
