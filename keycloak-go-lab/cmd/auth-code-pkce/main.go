package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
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
	redirect := getenv("REDIRECT_URI", "http://127.0.0.1:5555/callback")
	listen := getenv("LISTEN", "127.0.0.1:5555")
	// Client confidential opcional: se CLIENT_SECRET não for definido, a autenticação será feita com o client_id e o client_secret
	clientSecret := os.Getenv("CLIENT_SECRET")

	if base == "" || realm == "" || clientID == "" {
		fmt.Fprintln(os.Stderr, "defina KEYCLOAK_BASE, REALM e CLIENT_ID")
		os.Exit(1)
	}

	verifier := randomURLString(32)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	oauthState := randomURLString(16)

	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirect)
	q.Set("response_type", "code")
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", oauthState)

	login := keycloak.AuthURL(base, realm) + "?" + q.Encode()

	done := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != oauthState {
			http.Error(w, "state inválido", http.StatusBadRequest)
			return
		}
		if errParam := r.URL.Query().Get("error"); errParam != "" {
			errCh <- fmt.Errorf("authorize error=%s desc=%s", errParam, r.URL.Query().Get("error_description"))
			http.Error(w, errParam, http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "code não encontrado", http.StatusBadRequest)
			return
		}
		done <- code
		fmt.Fprintf(w, "Ok, pode fechar esta janela")
	})

	srv := &http.Server{Addr: listen, Handler: mux}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	fmt.Println("Abra no browser:", login)

	var code string 
	select {
	case code = <-done:
	case err := <-errCh:
		fmt.Fprintln(os.Stderr, err)
		_ = shutdownServer(srv)
		os.Exit(1)
	}

	_ = shutdownServer(srv)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", clientID)
	data.Set("code", code)
	data.Set("redirect_uri", redirect)
	data.Set("code_verifier", verifier)
	if clientSecret != "" {
		data.Set("client_secret", clientSecret)
	}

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
		fmt.Fprintf(os.Stderr, "%s\n%s\n", resp.Status, body)
		os.Exit(1)
	}

	var tok map[string]any
	if err := json.Unmarshal(body, &tok); err != nil {
		panic(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(tok)
}

func shutdownServer(srv *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func randomURLString(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}