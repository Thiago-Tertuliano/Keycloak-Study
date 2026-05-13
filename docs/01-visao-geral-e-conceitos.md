# Visão geral e conceitos

## O que é o Keycloak

**Keycloak** é um servidor de identidade e gestão de acesso (**IAM**) open source. Ele centraliza **autenticação** (quem é o usuário), **sessão**, **MFA**, federação com outros IdPs e **autorização** (papéis, políticas), expondo isso principalmente via **OpenID Connect (OIDC)** sobre **OAuth 2.0**.

## Termos que você vai ver o tempo todo

| Termo | Significado curto |
|--------|-------------------|
| **Realm** | Espaço lógico isolado: usuários, clients, roles e configurações. Pense em “tenant” ou ambiente (`dev`, `lab`, `produção`). |
| **Client** | Aplicação registrada no Keycloak que consome login/tokens (SPA, API, mobile, job batch). |
| **User** | Conta que faz login (humano ou técnica, conforme o caso). |
| **Role / Group** | Autorização em estilo RBAC; groups podem mapear para roles. |
| **Identity Provider (IdP)** | Quem emite a identidade; aqui, o Keycloak no seu realm. |
| **Relying Party (RP)** | Aplicação que confia no IdP (seu front ou API que valida o token). |

## Protocolos

- **OAuth 2.0**: framework de **autorização** (concessão de acesso a recursos). Define *grants* (fluxos) e o **token endpoint**.
- **OpenID Connect (OIDC)**: camada sobre OAuth 2.0 para **identidade**: além do access token, há **ID Token** (JWT com claims do usuário) e descoberta via **`.well-known/openid-configuration`**.

Na prática de APIs e SPAs, você quase sempre fala em **OIDC** para login e **JWT** como formato típico de **access token** (no Keycloak isso é configurável).

## Onde isso se encaixa no seu lab em Go

Os programas em `keycloak-go-lab` conversam com o **token endpoint** e com o **issuer** do realm (`/realms/{nome}`) para obter ou validar tokens, sem substituir a documentação completa do produto — servem para fixar o fluxo mental.

Próximo passo sugerido: [02-fluxos-oauth-oidc.md](02-fluxos-oauth-oidc.md).
