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

## client-credentials (M2M)

PowerShell:
```powershell
$env:KEYCLOAK_BASE="https://..."
$env:REALM="lab"
$env:CLIENT_ID="lab-m2m"
$env:CLIENT_SECRET="..."
go run ./cmd/client-credentials
