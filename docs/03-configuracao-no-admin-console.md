# Configuração no Admin Console

Este guia descreve o **mínimo** para reproduzir os três exemplos do `keycloak-go-lab`. Os nomes de menus podem variar levemente entre versões do Keycloak; use a documentação da sua versão se algo mudou.

## 1. Realm

1. Acesse o Admin Console (URL depende do seu deploy).
2. Crie um realm de estudo (ex.: `lab`) ou use um existente **não** compartilhado com produção.

Anote: **URL base** (host) e **nome do realm** — viram `KEYCLOAK_BASE` e `REALM` no lab.

## 2. Client para `client-credentials` (M2M)

1. **Clients** → **Create client**.
2. **Client ID** (ex.: `lab-m2m`).
3. Habilite **Client authentication** (client **confidential**).
4. Em **Capability config**, ative o que o Keycloak chama de acesso de **service account** / **service accounts roles** (conforme a versão).
5. Salve. Na aba **Credentials**, copie o **Client secret** → `CLIENT_SECRET`.

Sem isso, o token endpoint retorna erro de client inválido ou grant não permitido.

## 3. Client para `auth-code-pkce` (público)

1. **Create client** com ID (ex.: `lab-pkce`).
2. **Client authentication**: **Off** (client **public**).
3. **Standard flow** (Authorization Code) habilitado.
4. **Valid redirect URIs**: exatamente o que o programa usa, por padrão `http://127.0.0.1:5555/callback` (ou o valor de `REDIRECT_URI` no ambiente).
5. **Web origins** (CORS): se for SPA no futuro, inclua a origem do front; para o lab em Go local costuma ser `http://127.0.0.1:5555` ou `+` em estudo (prefira restrito).

PKCE **S256** costuma ser aceito por padrão; se o realm exigir PKCE, o client público já está alinhado com o lab.

## 4. Validação de JWT (`validate-access-token`)

O programa usa **issuer** do realm e uma **audience** esperada (`EXPECTED_AUDIENCE`).

- O **access token** emitido pelo Keycloak traz claims como `iss`, `exp`, `aud` (ou lista), às vezes `azp`.
- Configure no Keycloak **mappers** / **audience** do client da **API** ou alinhe o valor que o token realmente carrega com a variável `EXPECTED_AUDIENCE` do lab.

Se `Verify` falhar, decodifique o JWT (somente para análise) e compare `aud` com o que você passou no programa.

## 5. Usuário de teste

Para o fluxo com browser (`auth-code-pkce`), crie um usuário em **Realm** → **Users**, defina senha temporária ou permanente conforme política, e use no login.

## Checklist rápido

- [ ] Realm criado e anotado.
- [ ] Client M2M com secret e service account.
- [ ] Client público com redirect URI exato.
- [ ] Usuário de teste com senha conhecida (só para lab).

Próximo: [04-tokens-e-apis.md](04-tokens-e-apis.md).
