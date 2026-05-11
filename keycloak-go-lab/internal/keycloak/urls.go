package keycloak

import "strings"

func trimBase(base string) string {
	return strings.TrimRight(strings.TrimSpace(base), "/")
}

// Issuer retorna o issuer OIDC do realm (ex.: https://host/realms/lab).
func Issuer(base, realm string) string {
	return trimBase(base) + "/realms/" + strings.TrimSpace(realm)
}

func TokenURL(base, realm string) string {
	return Issuer(base, realm) + "/protocol/openid-connect/token"
}

func AuthURL(base, realm string) string {
	return Issuer(base, realm) + "/protocol/openid-connect/auth"
}

func LogoutURL(base, realm string) string {
	return Issuer(base, realm) + "/protocol/openid-connect/logout"
}