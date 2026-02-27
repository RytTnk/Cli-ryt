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

func NewClient(cfg config.Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}}
}

func (c *Client) Send(ctx context.Context, channel, message string) error {
	payload := map[string]string{"channel": channel, "message": message}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.APIBaseURL+"/v1/messages", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		rb, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("send failed: %s", string(rb))
	}
	fmt.Println("sent")
	return nil
}

func (c *Client) Recv(ctx context.Context, channel string, follow bool, out io.Writer) error {
	if follow {
		return c.recvSSE(ctx, channel, out)
	}
	resp, err := c.http.Get(c.cfg.APIBaseURL + "/v1/messages?channel=" + channel)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}

func (c *Client) recvSSE(ctx context.Context, channel string, out io.Writer) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.APIBaseURL+"/v1/stream?channel="+channel, nil)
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
