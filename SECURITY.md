# Security Policy

A segurança é o pilar de maior prioridade do **Lima Desktop** (Princípio I da
[constituição](.specify/memory/constitution.md)).

## Supported Versions

Somente a release mais recente publicada a partir da branch `main` recebe correções de segurança.
As correções seguem o fluxo de promoção `dev` → `stg` → `main` e chegam ao usuário na release
seguinte:

| Version | Supported |
|---|---|
| Última release oficial (`vX.Y.Z`) | Sim |
| Versões anteriores | Não |

## Reporting a Vulnerability

**Não abra uma issue pública** para relatar vulnerabilidades de segurança.

1. Utilize o canal privado **GitHub Security Advisories** na aba **Security → Advisories → Report a
   vulnerability** do repositório `danielsabatini/lima-desktop`.
2. Inclua na descrição:
   - versão afetada (`lima-desktop --version` ou **Help → About & Docs**);
   - versão do Lima (`limactl --version`), sistema operacional e arquitetura;
   - passos claros para reprodução e impacto estimado;
   - logs sempre anonimizados (nunca envie chaves SSH, senhas ou credenciais reais).

Após o relato, a falha será analisada, corrigida seguindo o fluxo de qualidade do projeto e
divulgada juntamente com uma nova versão corrigida.

## Security Guarantees

- O Lima Desktop executa exclusivamente com os privilégios do usuário corrente e nunca exige `root`.
- Processos externos (`limactl`, terminais, `remote-viewer`) são acionados com argumentos explícitos
  e separados, sem interpolação em shell.
- Credenciais, senhas VNC e caminhos sensíveis são isolados/redigidos e nunca gravados em logs.
- No macOS, o **Shell** e o **Console** abrem o Terminal sem passar o comando por shell: a aplicação
  grava uma requisição em um diretório privado (`0700`, arquivo `0600`) e o próprio executável a valida
  e a executa, uma única vez, repassando só `LIMA_HOME`. O **Display** de uma instância QEMU guarda a
  senha da sessão em um arquivo `.vncloc` privado por cerca de 30 segundos, nunca em argumentos de
  processo ou logs.
- Artefatos oficiais publicados no GitHub Releases (`AppImage` para Linux AMD64 e `.dmg` para
  macOS Apple Silicon) incluem checksums SHA-256, SBOM (SPDX) por plataforma, assinatura digital
  Cosign (*keyless* OIDC) e atestação de proveniência SLSA. O `.app` dentro do `.dmg` possui apenas
  assinatura *ad-hoc* e **não** é assinado com Apple Developer ID nem notarizado. Instruções de
  verificação estão em [`docs/release.md`](docs/release.md).
