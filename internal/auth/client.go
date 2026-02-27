package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/example/agentctl/internal/config"
	"github.com/example/agentctl/internal/store"
	"golang.org/x/oauth2"
)

type LoginOptions struct {
	OpenBrowser  bool
	CallbackPort int
	AuthURL      string
	TokenURL     string
	APIBaseURL   string
}

type Client struct {
	cfg   config.Config
	store *store.TokenStore
	http  *http.Client
}

func NewClient(cfg config.Config) *Client {
	ts, _ := store.NewTokenStore(cfg)
	return &Client{cfg: cfg, store: ts, http: &http.Client{Timeout: 15 * time.Second}}
}

func (c *Client) Login(ctx context.Context, opts LoginOptions) (*oauth2.Token, error) {
	cfg := c.cfg
	if opts.CallbackPort > 0 {
		cfg.RedirectPort = opts.CallbackPort
	}
	if opts.AuthURL != "" {
		cfg.AuthURL = opts.AuthURL
	}
	if opts.TokenURL != "" {
		cfg.TokenURL = opts.TokenURL
	}
	if opts.APIBaseURL != "" {
		cfg.APIBaseURL = opts.APIBaseURL
	}

	state := random(24)
	stateCreatedAt := time.Now()
	verifier := random(48)
	challenge := pkceChallenge(verifier)
	redirectURI := fmt.Sprintf("http://%s:%d%s", cfg.RedirectHost, cfg.RedirectPort, cfg.RedirectPath)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.RedirectHost, cfg.RedirectPort))
	if err != nil {
		return nil, err
	}
	defer ln.Close()

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}
	defer srv.Shutdown(context.Background())

	mux.HandleFunc(cfg.RedirectPath, func(w http.ResponseWriter, r *http.Request) {
		if time.Since(stateCreatedAt) > 5*time.Minute {
			errCh <- errors.New("state expired")
			http.Error(w, "state expired", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("state") != state {
			errCh <- errors.New("state mismatch")
			http.Error(w, "state mismatch", http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- errors.New("missing code")
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, "Login successful. You can close this tab.")
		codeCh <- code
	})
	go srv.Serve(ln)

	authURL := fmt.Sprintf("%s?response_type=code&client_id=%s&redirect_uri=%s&scope=%s&state=%s&code_challenge=%s&code_challenge_method=S256",
		cfg.AuthURL,
		url.QueryEscape(cfg.ClientID),
		url.QueryEscape(redirectURI),
		url.QueryEscape(cfg.Scopes),
		url.QueryEscape(state),
		url.QueryEscape(challenge),
	)
	fmt.Printf("Open this URL to authenticate:\n%s\n", authURL)
	if opts.OpenBrowser {
		_ = open(authURL)
	}

	select {
	case code := <-codeCh:
		tok, err := c.exchange(ctx, cfg, code, verifier, redirectURI)
		if err != nil {
			return nil, err
		}
		if err := c.store.Save(ctx, tok); err != nil {
			return nil, err
		}
		return tok, nil
	case err := <-errCh:
		return nil, err
	case <-time.After(120 * time.Second):
		return nil, errors.New("oauth timeout waiting callback")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *Client) exchange(ctx context.Context, cfg config.Config, code, verifier, redirectURI string) (*oauth2.Token, error) {
	v := url.Values{}
	v.Set("grant_type", "authorization_code")
	v.Set("client_id", cfg.ClientID)
	v.Set("code", code)
	v.Set("redirect_uri", redirectURI)
	v.Set("code_verifier", verifier)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.TokenURL, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token exchange failed: %s", string(b))
	}
	var p struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	return &oauth2.Token{AccessToken: p.AccessToken, RefreshToken: p.RefreshToken, TokenType: p.TokenType, Expiry: time.Now().Add(time.Duration(p.ExpiresIn) * time.Second)}, nil
}

func (c *Client) Status(ctx context.Context) (*oauth2.Token, error) { return c.store.Load(ctx) }
func (c *Client) Logout(ctx context.Context) error                  { return c.store.Delete(ctx) }
func (c *Client) AccessToken(ctx context.Context) (string, error) {
	t, err := c.store.Load(ctx)
	if err != nil {
		return "", err
	}
	return t.AccessToken, nil
}

func random(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func pkceChallenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func open(uri string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", uri)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", uri)
	default:
		cmd = exec.Command("xdg-open", uri)
	}
	return cmd.Start()
}
