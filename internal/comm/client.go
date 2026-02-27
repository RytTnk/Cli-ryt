package comm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/example/agentctl/internal/config"
)

type Client struct {
	cfg  config.Config
	http *http.Client
}

type SendRequest struct {
	Channel        string
	Body           []byte
	BearerToken    string
	IdempotencyKey string
}

func NewClient(cfg config.Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 25 * time.Second}}
}

func (c *Client) Send(ctx context.Context, reqData SendRequest) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.APIBaseURL+"/v1/messages", bytes.NewReader(reqData.Body))
	req.Header.Set("Content-Type", "application/json")
	if reqData.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+reqData.BearerToken)
	}
	if reqData.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", reqData.IdempotencyKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		rb, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("send failed: %s", strings.TrimSpace(string(rb)))
	}
	fmt.Println("sent")
	return nil
}

func (c *Client) Recv(ctx context.Context, channel string, follow bool, format string, bearer string, out io.Writer) error {
	if follow {
		return c.recvSSE(ctx, channel, bearer, out)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.APIBaseURL+"/v1/messages?channel="+channel, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if format == "text" {
		var raw []map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
			return err
		}
		for _, m := range raw {
			fmt.Fprintf(out, "%s\n", m["message"])
		}
		return nil
	}
	_, err = io.Copy(out, resp.Body)
	return err
}

func (c *Client) recvSSE(ctx context.Context, channel string, bearer string, out io.Writer) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.APIBaseURL+"/v1/stream?channel="+channel, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "data:") {
			fmt.Fprintln(out, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	return sc.Err()
}
