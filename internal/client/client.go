package client

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/RytTnk/agentctl/internal/auth"
	"github.com/RytTnk/agentctl/internal/proto"
	"github.com/RytTnk/agentctl/internal/store"
)

// Client is the HTTP client for the agentctl API.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	Store      *store.Store
	Creds      *store.Credentials
}

// New creates a new API client from stored credentials.
// It performs lazy token refresh if the token is expiring soon.
func New(s *store.Store) (*Client, error) {
	creds, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Lazy refresh if expiring within 60 seconds
	if creds.IsExpiringSoon(60*time.Second) && creds.RefreshToken != "" {
		tok, err := auth.RefreshAccessToken(creds.TokenURL, creds.RefreshToken, creds.ClientID)
		if err != nil {
			return nil, fmt.Errorf("token refresh failed: %w", err)
		}
		creds.AccessToken = tok.AccessToken
		if tok.RefreshToken != "" {
			creds.RefreshToken = tok.RefreshToken
		}
		if tok.ExpiresIn > 0 {
			creds.ExpiresAt = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
		}
		if err := s.Save(creds); err != nil {
			return nil, fmt.Errorf("saving refreshed credentials: %w", err)
		}
	}

	return &Client{
		BaseURL: creds.APIBase,
		Token:   creds.AccessToken,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		Store: s,
		Creds: creds,
	}, nil
}

// SendMessage sends a message to the API.
func (c *Client) SendMessage(channel, msgType, payloadJSON, idempotencyKey string) (*proto.SendResponse, error) {
	var payload any
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("invalid JSON payload: %w", err)
	}

	req := proto.SendRequest{
		Channel:        channel,
		Type:           msgType,
		Payload:        payload,
		IdempotencyKey: idempotencyKey,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", c.BaseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.Token)
	if idempotencyKey != "" {
		httpReq.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(respBody))
	}

	var sendResp proto.SendResponse
	if err := json.Unmarshal(respBody, &sendResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &sendResp, nil
}

// StreamCallback is called for each SSE event received.
type StreamCallback func(event string, data []byte) error

// RecvStream connects to the SSE stream and calls cb for each event.
func (c *Client) RecvStream(channel string, since string, cb StreamCallback) error {
	url := fmt.Sprintf("%s/v1/stream?channel=%s", c.BaseURL, channel)
	if since != "" {
		url += "&since=" + since
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "text/event-stream")

	// No timeout for streaming
	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("stream connection failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("stream endpoint returned %d: %s", resp.StatusCode, string(body))
	}

	// Parse SSE
	scanner := bufio.NewScanner(resp.Body)
	var eventType string
	var dataLines []string

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			// Empty line = end of event
			if len(dataLines) > 0 {
				data := strings.Join(dataLines, "\n")
				if eventType == "" {
					eventType = "message"
				}
				if err := cb(eventType, []byte(data)); err != nil {
					return err
				}
			}
			eventType = ""
			dataLines = nil
			continue
		}

		if strings.HasPrefix(line, "event:") {
			eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
		// Ignore comments (lines starting with :) and other fields
	}

	return scanner.Err()
}

// GetMessages fetches messages via polling (non-streaming).
func (c *Client) GetMessages(channel, since string) ([]*proto.Message, error) {
	url := fmt.Sprintf("%s/v1/messages?channel=%s", c.BaseURL, channel)
	if since != "" {
		url += "&since=" + since
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get messages failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var messages []*proto.Message
	if err := json.Unmarshal(body, &messages); err != nil {
		return nil, fmt.Errorf("parsing messages: %w", err)
	}
	return messages, nil
}
