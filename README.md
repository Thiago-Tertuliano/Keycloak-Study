# Estudos — Keycloak

Repositório de estudo sobre **Keycloak** como provedor de identidade (**OpenID Connect** / **OAuth 2.0**), com laboratório prático em **Go**.

## Conteúdo nesta pasta

| Item | Descrição |
|------|-----------|
| [`keycloak-go-lab/`](keycloak-go-lab/) | Exemplos mínimos: `client_credentials`, validação de JWT (`go-oidc`), fluxo **Authorization Code + PKCE**. |
| [`docs/`](docs/) | Notas em Markdown: conceitos, fluxos, admin, tokens e uso do lab. |

## Documentação (Markdown)

Índice curto: [`docs/README.md`](docs/README.md).

Leia na ordem sugerida:

1. [Visão geral e conceitos](docs/01-visao-geral-e-conceitos.md)
2. [Fluxos OAuth 2.0 / OIDC](docs/02-fluxos-oauth-oidc.md)
3. [Configuração no Admin Console](docs/03-configuracao-no-admin-console.md)
4. [Tokens, JWT e APIs](docs/04-tokens-e-apis.md)
5. [Laboratório Go](docs/05-laboratorio-go.md)

## Pré-requisitos para rodar o lab

- [Go](https://go.dev/dl/) compatível com a versão indicada em `keycloak-go-lab/go.mod`.
- Uma instância **Keycloak** acessível (empresa, homologação ou [local com Docker](https://www.keycloak.org/getting-started/getting-started-docker)) e permissão para criar **realm**, **clients** e **usuários** de teste.

## Referências oficiais

- [Keycloak Documentation](https://www.keycloak.org/documentation)
- [OpenID Connect](https://openid.net/connect/) e [OAuth 2.0](https://oauth.net/2/)

## Segurança

- Não commite `.env` com segredos. Use `.env.example` como modelo (já previsto no lab).
- Tokens de produção não devem ser colados em issues, chats públicos nem em URLs do Git remoto.
