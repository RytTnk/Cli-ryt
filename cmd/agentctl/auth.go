package agentctl

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/RytTnk/agentctl/internal/auth"
	internalConfig "github.com/RytTnk/agentctl/internal/config"
	"github.com/RytTnk/agentctl/internal/store"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication (login, logout, status)",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate via browser OAuth2 + PKCE flow",
	RunE:  runAuthLogin,
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	RunE:  runAuthLogout,
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current authentication status",
	RunE:  runAuthStatus,
}

var (
	flagCallbackPort int
	flagAuthURL      string
	flagTokenURL     string
	flagAPIBase      string
	flagClientID     string
	flagNoBrowser    bool
	flagStatusJSON   bool
)

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authLogoutCmd)
	authCmd.AddCommand(authStatusCmd)

	authLoginCmd.Flags().IntVar(&flagCallbackPort, "callback-port", 0, "port for OAuth callback server (default: from config)")
	authLoginCmd.Flags().StringVar(&flagAuthURL, "auth-url", "", "authorization endpoint URL")
	authLoginCmd.Flags().StringVar(&flagTokenURL, "token-url", "", "token endpoint URL")
	authLoginCmd.Flags().StringVar(&flagAPIBase, "api-base", "", "API base URL")
	authLoginCmd.Flags().StringVar(&flagClientID, "client-id", "", "OAuth client ID")
	authLoginCmd.Flags().BoolVar(&flagNoBrowser, "no-browser", false, "print URL instead of opening browser")

	authStatusCmd.Flags().BoolVar(&flagStatusJSON, "json", false, "output status as JSON")
}

func runAuthLogin(cmd *cobra.Command, args []string) error {
	// Resolve config with flag overrides
	authURL := resolveString(flagAuthURL, internalConfig.KeyAuthURL)
	tokenURL := resolveString(flagTokenURL, internalConfig.KeyTokenURL)
	apiBase := resolveString(flagAPIBase, internalConfig.KeyAPIBase)
	clientID := resolveString(flagClientID, internalConfig.KeyClientID)
	callbackPort := flagCallbackPort
	if callbackPort == 0 {
		callbackPort = internalConfig.GetInt(internalConfig.KeyCallbackPort)
	}

	// Generate PKCE
	verifier, err := auth.GenerateCodeVerifier()
	if err != nil {
		return fmt.Errorf("generating code verifier: %w", err)
	}
	challenge := auth.CodeChallengeS256(verifier)

	// Generate state
	state, err := auth.GenerateState()
	if err != nil {
		return fmt.Errorf("generating state: %w", err)
	}

	redirectURI := auth.RedirectURI(callbackPort)
	scopes := []string{"messages:write", "messages:read", "stream:read"}

	authorizeURL := auth.AuthorizeURL(authURL, clientID, redirectURI, challenge, state, scopes)

	fmt.Fprintf(os.Stderr, "Opening browser for authentication...\n")
	fmt.Fprintf(os.Stderr, "If the browser does not open, visit:\n  %s\n\n", authorizeURL)

	if !flagNoBrowser {
		openBrowser(authorizeURL)
	}

	// Start callback server with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	fmt.Fprintf(os.Stderr, "Waiting for callback on http://127.0.0.1:%d/callback ...\n", callbackPort)
	result, err := auth.StartCallbackServer(ctx, callbackPort)
	if err != nil {
		return fmt.Errorf("callback server: %w", err)
	}

	if result.Error != "" {
		return fmt.Errorf("authorization error: %s", result.Error)
	}

	// Verify state
	if result.State != state {
		return fmt.Errorf("state mismatch: possible CSRF attack")
	}

	// Exchange code for tokens
	fmt.Fprintf(os.Stderr, "Exchanging authorization code for tokens...\n")
	tok, err := auth.ExchangeCode(tokenURL, result.Code, verifier, redirectURI, clientID)
	if err != nil {
		return fmt.Errorf("token exchange: %w", err)
	}

	// Save credentials
	s, err := store.New("")
	if err != nil {
		return err
	}

	creds := &store.Credentials{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		Scope:        tok.Scope,
		TokenURL:     tokenURL,
		ClientID:     clientID,
		APIBase:      apiBase,
	}
	if tok.ExpiresIn > 0 {
		creds.ExpiresAt = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	}

	if err := s.Save(creds); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Login successful! Credentials saved.\n")
	return nil
}

func runAuthLogout(cmd *cobra.Command, args []string) error {
	s, err := store.New("")
	if err != nil {
		return err
	}
	if err := s.Delete(); err != nil {
		return err
	}
	fmt.Println("Logged out. Credentials removed.")
	return nil
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	s, err := store.New("")
	if err != nil {
		return err
	}
	creds, err := s.Load()
	if err != nil {
		if flagStatusJSON {
			fmt.Println(`{"logged_in": false}`)
			return nil
		}
		fmt.Println("Not logged in.")
		return nil
	}

	if flagStatusJSON {
		info := map[string]any{
			"logged_in":         true,
			"api_base":          creds.APIBase,
			"scope":             creds.Scope,
			"expires_at":        creds.ExpiresAt.Format(time.RFC3339),
			"expired":           creds.IsExpired(),
			"has_refresh_token": creds.RefreshToken != "",
			"token_prefix":      maskToken(creds.AccessToken),
		}
		data, _ := json.MarshalIndent(info, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("Logged in\n")
	fmt.Printf("  API Base:       %s\n", creds.APIBase)
	fmt.Printf("  Scope:          %s\n", creds.Scope)
	fmt.Printf("  Token:          %s\n", maskToken(creds.AccessToken))
	fmt.Printf("  Expires at:     %s\n", creds.ExpiresAt.Format(time.RFC3339))
	if creds.IsExpired() {
		fmt.Printf("  Status:         EXPIRED\n")
	} else {
		fmt.Printf("  Status:         Valid\n")
	}
	fmt.Printf("  Refresh token:  %v\n", creds.RefreshToken != "")
	return nil
}

func maskToken(t string) string {
	if len(t) <= 8 {
		return "****"
	}
	return t[:4] + "..." + t[len(t)-4:]
}

func resolveString(flag, configKey string) string {
	if flag != "" {
		return flag
	}
	return viper.GetString(configKey)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
