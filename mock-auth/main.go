package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Mock OAuth2 Authorization Server with PKCE support.
// This is NOT production code — it is for local development/testing only.

type authSession struct {
	ClientID      string
	RedirectURI   string
	State         string
	CodeChallenge string
	Scope         string
	Code          string
	CreatedAt     time.Time
}

var (
	sessions = map[string]*authSession{}
	mu       sync.Mutex
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9100"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/authorize", handleAuthorize)
	mux.HandleFunc("/approve", handleApprove)
	mux.HandleFunc("/token", handleToken)
	mux.HandleFunc("/.well-known/openid-configuration", handleOIDCConfig)

	log.Printf("mock-auth starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok","service":"mock-auth"}`)
}

func handleOIDCConfig(w http.ResponseWriter, r *http.Request) {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:9100"
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"issuer":                 baseURL,
		"authorization_endpoint": baseURL + "/authorize",
		"token_endpoint":         baseURL + "/token",
	})
}

func handleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	clientID := q.Get("client_id")
	redirectURI := q.Get("redirect_uri")
	state := q.Get("state")
	codeChallenge := q.Get("code_challenge")
	scope := q.Get("scope")

	if clientID == "" || redirectURI == "" || state == "" {
		http.Error(w, "missing required parameters", http.StatusBadRequest)
		return
	}

	// Generate a temporary session ID
	sessionID := randomString(32)
	mu.Lock()
	sessions[sessionID] = &authSession{
		ClientID:      clientID,
		RedirectURI:   redirectURI,
		State:         state,
		CodeChallenge: codeChallenge,
		Scope:         scope,
		CreatedAt:     time.Now(),
	}
	mu.Unlock()

	// Render a simple approval page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Mock Auth - Approve</title></head>
<body>
<h2>Mock Authorization Server</h2>
<p>Application <b>%s</b> is requesting access.</p>
<p>Scopes: <code>%s</code></p>
<form method="POST" action="/approve">
  <input type="hidden" name="session_id" value="%s" />
  <button type="submit" style="font-size:1.2em;padding:10px 30px;">Approve</button>
</form>
</body>
</html>`, clientID, scope, sessionID)
}

func handleApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	sessionID := r.FormValue("session_id")

	mu.Lock()
	sess, ok := sessions[sessionID]
	if !ok {
		mu.Unlock()
		http.Error(w, "invalid session", http.StatusBadRequest)
		return
	}

	// Generate authorization code
	code := randomString(48)
	sess.Code = code
	sessions[code] = sess // index by code for /token lookup
	mu.Unlock()

	// Redirect back to CLI callback
	redirectURL, _ := url.Parse(sess.RedirectURI)
	q := redirectURL.Query()
	q.Set("code", code)
	q.Set("state", sess.State)
	redirectURL.RawQuery = q.Encode()

	http.Redirect(w, r, redirectURL.String(), http.StatusFound)
}

func handleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()

	grantType := r.FormValue("grant_type")

	switch grantType {
	case "authorization_code":
		handleTokenExchange(w, r)
	case "refresh_token":
		handleRefreshToken(w, r)
	default:
		tokenError(w, "unsupported_grant_type", "only authorization_code and refresh_token are supported")
	}
}

func handleTokenExchange(w http.ResponseWriter, r *http.Request) {
	code := r.FormValue("code")
	codeVerifier := r.FormValue("code_verifier")

	mu.Lock()
	sess, ok := sessions[code]
	mu.Unlock()

	if !ok {
		tokenError(w, "invalid_grant", "invalid authorization code")
		return
	}

	// Verify PKCE
	if sess.CodeChallenge != "" {
		h := sha256.Sum256([]byte(codeVerifier))
		computed := base64.RawURLEncoding.EncodeToString(h[:])
		if computed != sess.CodeChallenge {
			tokenError(w, "invalid_grant", "PKCE verification failed")
			return
		}
	}

	// Clean up session
	mu.Lock()
	delete(sessions, code)
	mu.Unlock()

	// Issue tokens
	accessToken := "at_" + randomString(40)
	refreshToken := "rt_" + randomString(40)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"expires_in":    3600,
		"refresh_token": refreshToken,
		"scope":         sess.Scope,
	})
}

func handleRefreshToken(w http.ResponseWriter, r *http.Request) {
	refreshToken := r.FormValue("refresh_token")
	if refreshToken == "" || !strings.HasPrefix(refreshToken, "rt_") {
		tokenError(w, "invalid_grant", "invalid refresh token")
		return
	}

	// Issue new tokens
	accessToken := "at_" + randomString(40)
	newRefreshToken := "rt_" + randomString(40)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"expires_in":    3600,
		"refresh_token": newRefreshToken,
		"scope":         "messages:write messages:read stream:read",
	})
}

func tokenError(w http.ResponseWriter, code, desc string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{
		"error":             code,
		"error_description": desc,
	})
}

func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}
