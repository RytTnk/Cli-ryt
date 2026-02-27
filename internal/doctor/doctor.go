package doctor

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"time"

	"github.com/example/agentctl/internal/config"
)

func Run(ctx context.Context, cfg config.Config, out io.Writer) error {
	checks := []string{"docker", "docker compose", "go"}
	for _, c := range checks {
		if err := exec.Command("bash", "-lc", c+" version >/dev/null 2>&1").Run(); err != nil {
			fmt.Fprintf(out, "WARN: %s not available\n", c)
			continue
		}
		fmt.Fprintf(out, "OK: %s\n", c)
	}

	httpClient := &http.Client{Timeout: 2 * time.Second}
	authBase := cfg.AuthURL
	if pu, err := url.Parse(cfg.AuthURL); err == nil {
		pu.Path = ""
		pu.RawQuery = ""
		authBase = pu.String()
	}
	for _, u := range []string{authBase + "/health", cfg.APIBaseURL + "/health"} {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		resp, err := httpClient.Do(req)
		if err != nil {
			fmt.Fprintf(out, "WARN: health check failed %s (%v)\n", u, err)
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			fmt.Fprintf(out, "WARN: health check %s status=%d\n", u, resp.StatusCode)
			continue
		}
		fmt.Fprintf(out, "OK: health %s\n", u)
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.RedirectHost, cfg.RedirectPort))
	if err != nil {
		fmt.Fprintf(out, "WARN: callback bind failed on %s:%d (%v)\n", cfg.RedirectHost, cfg.RedirectPort, err)
		return nil
	}
	_ = ln.Close()
	fmt.Fprintf(out, "OK: callback bind %s:%d\n", cfg.RedirectHost, cfg.RedirectPort)
	return nil
}
