package main

import (
	"context"
	"encoding/json"
	"fmt"
      "io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"keycloak-go-lab/internal/keycloak"
)

func main() {
	base := os.Getenv("KEYCLOAK_BASE")
	realm := os.Getenv("REALM")
	clientID := os.Getenv("CLIENT_ID")
	secret := os.Getenv("CLIENT_SECRET")
	if base == "" || realm == "" || clientID == "" || secret == "" {
		fmt.Fprintln(os.Stderr, "defina KEYCLOAK_BASE, REALM, CLIENT_ID e CLIENT_SECRET")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", clientID)
	data.Set("client_secret", secret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, keycloak.TokenURL(base, realm), strings.NewReader(data.Encode()))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "token endpoint: %s\n%s\n", resp.Status, body)
		os.Exit(1)
	}

	var tok struct {
		AccessToken string `json:"access_token"`
		TokenType string `json:"token_type"`
		ExpiresIn int `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		panic(err)
	}
	fmt.Printf("token_type=%s expires_in=%d\naccess_token=%s\n", tok.TokenType, tok.ExpiresIn, tok.AccessToken)
}