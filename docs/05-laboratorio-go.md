# Laboratório Go (`keycloak-go-lab`)

Código em [`../keycloak-go-lab`](../keycloak-go-lab/). Este documento resume **comandos** e **variáveis**; detalhes extras estão no `README.md` dentro do lab.

## Estrutura do código

| Caminho | Função |
|---------|--------|
| `internal/keycloak/urls.go` | Monta URLs do realm (auth, token, issuer, logout). |
| `cmd/client-credentials` | `grant_type=client_credentials` (M2M). |
| `cmd/validate-access-token` | Valida JWT com **go-oidc** (`issuer` + audience). |
| `cmd/auth-code-pkce` | Authorization Code + **PKCE** + callback HTTP local. |

## Variáveis de ambiente

### Todas as rotinas

| Variável | Descrição |
|----------|-----------|
| `KEYCLOAK_BASE` | URL base do Keycloak, **sem** barra no fim (ex.: `https://auth.exemplo.com`). |
| `REALM` | Nome do realm. |

### `client-credentials`

| Variável | Descrição |
|----------|-----------|
| `CLIENT_ID` | Client **confidential** com service account. |
| `CLIENT_SECRET` | Secret do client. |

### `validate-access-token`

| Variável | Descrição |
|----------|-----------|
| `EXPECTED_AUDIENCE` | Valor de **audience** que o JWT deve satisfazer (alinhado ao token real). |
| `ACCESS_TOKEN` | JWT; ou passe como **primeiro argumento** da linha de comando. |

### `auth-code-pkce`

| Variável | Descrição |
|----------|-----------|
| `CLIENT_ID` | Client **público** com Standard flow. |
| `REDIRECT_URI` | Opcional; padrão `http://127.0.0.1:5555/callback` (deve coincidir com o Admin Console). |
| `LISTEN` | Opcional; padrão `127.0.0.1:5555`. |
| `CLIENT_SECRET` | Opcional; só se o client for **confidential** e exigir secret na troca do código. |

## Go não carrega `.env` sozinho

Copie valores para o shell ou use ferramenta externa. No **PowerShell**:

```powershell
cd keycloak-go-lab
$env:KEYCLOAK_BASE="https://..."
$env:REALM="lab"
$env:CLIENT_ID="..."
$env:CLIENT_SECRET="..."
go run ./cmd/client-credentials
```

Use `.env.example` como checklist de chaves; mantenha `.env` fora do Git (já listado no `.gitignore` do lab).

## Build

```powershell
go mod tidy
go build ./...
```

## Leitura adicional nesta pasta `docs`

- [Configuração no Admin Console](03-configuracao-no-admin-console.md) — alinhar clients com estes comandos.
- [Tokens e APIs](04-tokens-e-apis.md) — por que `EXPECTED_AUDIENCE` pode falhar e como depurar.
