# Tokens, JWT e APIs

## Tipos de token (OIDC com Keycloak)

| Token | Papel usual |
|--------|-------------|
| **Access token** | Enviado à **API** (`Authorization: Bearer ...`). Indica **autorização** para escopos/recursos. No Keycloak costuma ser **JWT**. |
| **ID token** | Destinado ao **client** que iniciou o login; claims sobre o **usuário** (`sub`, `email`, etc.). Não substitui o access token para chamar APIs. |
| **Refresh token** | Usado no token endpoint para obter **novo access token** (e possivelmente novo refresh), dentro da política de sessão. |

## O que validar numa API (backend)

Quando sua API em Go (ou outra linguagem) recebe um **JWT** como access token:

1. **Assinatura** — chaves públicas via **JWKS** (URL vem no documento de descoberta OIDC).
2. **`iss` (issuer)** — deve ser o issuer do seu realm (`https://host/realms/realm`).
3. **`aud` (audience)** — deve incluir o identificador que a API espera (muitas vezes o **client** da API ou valor configurado por mapper).
4. **`exp`** — token não expirado; considere **skew** de relógio pequeno.
5. **Opcional:** `azp`, escopos, roles em `realm_access` / `resource_access`, conforme regra de negócio.

O programa `validate-access-token` usa a biblioteca **go-oidc**, que cobre issuer, assinatura, audience e expiração de forma padrão.

## Erros comuns

- **Audience inválida:** o token foi emitido para outro client; ajuste mappers no Keycloak ou a variável `EXPECTED_AUDIENCE` no lab.
- **Issuer diferente:** URL do realm errada ou Keycloak atrás de proxy com hostname público diferente do usado na configuração.
- **Clock skew:** servidores com horário muito divergente causam `token used before issued` ou expirado imediato.

## Boas práticas

- APIs devem **validar** JWT no servidor, não confiar só no front.
- Não logar o token inteiro em produção; em estudo local pode ser aceitável com cuidado.
- Rotacionar secrets e revisar **service account roles** do client M2M.

Próximo: [05-laboratorio-go.md](05-laboratorio-go.md).
