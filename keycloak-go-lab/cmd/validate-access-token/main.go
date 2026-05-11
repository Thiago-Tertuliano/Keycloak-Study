package main 

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"keycloak-go-lab/internal/keycloak"
)

func main() {
	base := os.Getenv("KEYCLOAK_BASE")
	realm := os.Getenv("REALM")
	expectedAudience := os.Getenv("EXPECTED_AUDIENCE")
	raw := os.Getenv("ACCESS_TOKEN")
	if len(os.Args) > 1 {
		raw = os.Args[1]
	}
	if base == "" || realm == "" || expectedAudience == "" || raw == "" {
		fmt.Fprintln(os.Stderr, "ACCESS_TOKEN (env ou arg1); KEYCLOAK_BASE, REALM, EXPECTED_AUDIENCE (env ou arg2)")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	provider, err := oidc.NewProvider(ctx, keycloak.Issuer(base, realm))
	if err != nil {
		panic(err)
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: expectedAudience})
	token, err := verifier.Verify(ctx, raw)
	if err != nil {
		panic(err)
	}

	var claims map[string]any
	if err := token.Claims(&claims); err != nil {
		panic(err)
	}
	fmt.Printf("subject=%s\nclaims=%v\n", token.Subject, claims)
}