package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	mu        sync.Mutex
	challenge = map[string]string{}
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		code := fmt.Sprintf("code-%d", time.Now().UnixNano())
		mu.Lock()
		challenge[code] = q.Get("code_challenge")
		mu.Unlock()
		redirect := q.Get("redirect_uri")
		state := q.Get("state")
		http.Redirect(w, r, fmt.Sprintf("%s?code=%s&state=%s", redirect, code, state), http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		code := r.FormValue("code")
		verifier := r.FormValue("code_verifier")
		mu.Lock()
		_, ok := challenge[code]
		delete(challenge, code)
		mu.Unlock()
		if !ok || verifier == "" || len(strings.TrimSpace(verifier)) < 10 {
			http.Error(w, "invalid code_verifier", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "mock-access-token",
			"refresh_token": "mock-refresh-token",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	})
	println("mock auth server on :9100")
	_ = http.ListenAndServe(":9100", mux)
}
