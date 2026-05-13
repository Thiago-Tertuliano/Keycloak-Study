# Fluxos OAuth 2.0 / OIDC

## Por que existem vários “grants”

Cada tipo de aplicação tem **superfície de ataque** e **capacidade de guardar segredo** diferentes. O OAuth define fluxos (hoje chamados de *grant types*) para atender esses cenários.

## Fluxos mais usados com Keycloak

### 1. Authorization Code com **PKCE** (recomendado para apps públicos)

**Quem:** SPAs, mobile, CLIs que abrem o browser, qualquer client que **não** pode guardar `client_secret` com segurança.

**Resumo:** o usuário autentica no Keycloak; o client recebe um **código** na URL de redirect; troca o código no **token endpoint** enviando também o **code_verifier** (PKCE prova que quem troca o código é quem iniciou o login).

**No lab:** `keycloak-go-lab/cmd/auth-code-pkce`.

### 2. Authorization Code **sem** PKCE (client confidencial)

**Quem:** backends com servidor próprio que guardam **client_secret** e fazem o redirect server-side.

**Resumo:** similar ao anterior, mas o client autentica-se no token endpoint com **secret** (e PKCE pode ser opcional ou obrigatório conforme política do realm).

### 3. Client Credentials

**Quem:** **Máquina a máquina (M2M)** — serviço chamando outro serviço, sem usuário humano no loop.

**Resumo:** `POST` no token endpoint com `grant_type=client_credentials`, `client_id` e `client_secret`. O token representa o **service account** do client (sujeito a roles mapeadas).

**No lab:** `keycloak-go-lab/cmd/client-credentials`.

### 4. Refresh Token

Não é um “login inicial” separado: após um fluxo com usuário, o Keycloak pode devolver **refresh_token**; o client pede novos access tokens sem repetir login (com políticas de sessão e revogação).

### 5. O que evitar em projeto novo

**Resource Owner Password Credentials** (usuário e senha direto no seu app) está **desencorajado** pelo ecossistema e pelo Keycloak em cenários modernos; prefira redirect ao IdP.

## Endpoints que você memoriza sem querer

Com base `https://{host}` e realm `{realm}`:

| Uso | Caminho típico |
|-----|------------------|
| Descoberta OIDC | `https://{host}/realms/{realm}/.well-known/openid-configuration` |
| Autorização (browser) | `.../realms/{realm}/protocol/openid-connect/auth` |
| Token | `.../realms/{realm}/protocol/openid-connect/token` |
| Logout OIDC | `.../realms/{realm}/protocol/openid-connect/logout` |

O lab encapsula isso em `keycloak-go-lab/internal/keycloak/urls.go`.

Próximo: [03-configuracao-no-admin-console.md](03-configuracao-no-admin-console.md).
