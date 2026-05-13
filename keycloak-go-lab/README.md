# keycloak-go-lab

Exemplos mínimos em Go contra Keycloak (OIDC).

Documentação conceitual (realm, fluxos, tokens, admin): [../docs/README.md](../docs/README.md).

## Variáveis comuns

| Variável | Uso |
|----------|-----|
|`KEYCLOAK_BASE` | URL base, ex.: `https://keycloak.example.com` (sem `/` no fim) |
| `REALM` | Nome do realm |
| `CLIENT_ID` | ID do client |
| `CLIENT_SECRET` | Secret (client confidential / M2M) |
| `EXPECTED_AUDIENCE` | Audience esperada no JWT (`validate-access-token`) |
| `ACCESS_TOKEN` | JWT para validar (`validate-access-token`) |

## client-credentials (M2M)

PowerShell:
```powershell
$env:KEYCLOAK_BASE="https://..."
$env:REALM="lab"
$env:CLIENT_ID="lab-m2m"
$env:CLIENT_SECRET="..."
go run ./cmd/client-credentials
```

## validate-access-token

Valida JWT (`iss`, assinatura, `aud`, `exp`) com [go-oidc](https://github.com/coreos/go-oidc).

```powershell
$env:KEYCLOAK_BASE="https://..."
$env:REALM="lab"
$env:EXPECTED_AUDIENCE="<aud esperada no token>"
$env:ACCESS_TOKEN="<jwt>"
go run ./cmd/validate-access-token
```

Ou passe o JWT como primeiro argumento: `go run ./cmd/validate-access-token "<jwt>"`.

## auth-code-pkce

Client **público** no Keycloak; **Valid redirect URIs** deve coincidir com `REDIRECT_URI` (padrão `http://127.0.0.1:5555/callback`).

```powershell
$env:KEYCLOAK_BASE="https://..."
$env:REALM="lab"
$env:CLIENT_ID="lab-pkce"
go run ./cmd/auth-code-pkce
```

Opcional: `$env:REDIRECT_URI`, `$env:LISTEN`, `$env:CLIENT_SECRET` (client confidential).

## Build

```powershell
go mod tidy
go build ./...
```
