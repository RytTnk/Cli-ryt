package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// CallbackResult holds the authorization code and state returned by the IdP.
type CallbackResult struct {
	Code  string
	State string
	Error string
}

// StartCallbackServer starts a temporary HTTP server on 127.0.0.1:<port>
// that listens for the OAuth2 redirect. It blocks until a callback is received
// or the context is cancelled.
func StartCallbackServer(ctx context.Context, port int) (*CallbackResult, error) {
	resultCh := make(chan *CallbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		result := &CallbackResult{
			Code:  q.Get("code"),
			State: q.Get("state"),
			Error: q.Get("error"),
		}

		if result.Error != "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `<!DOCTYPE html><html><body>
				<h2>Authentication Failed</h2>
				<p>Error: %s</p>
				<p>You can close this window.</p>
			</body></html>`, result.Error)
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<!DOCTYPE html><html><body>
				<h2>Authentication Successful</h2>
				<p>You can close this window and return to the terminal.</p>
			</body></html>`)
		}

		resultCh <- result
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("cannot bind callback server on %s: %w", addr, err)
	}

	srv := &http.Server{
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		_ = srv.Serve(listener)
	}()

	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	select {
	case result := <-resultCh:
		return result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// RedirectURI returns the redirect_uri for a given callback port.
func RedirectURI(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d/callback", port)
}
