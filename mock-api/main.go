package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Mock API Server for agentctl local development.
// Provides message send/receive and SSE streaming endpoints.

type message struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"`
	TraceID   string    `json:"trace_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	From      *agent    `json:"from,omitempty"`
	To        *agent    `json:"to,omitempty"`
	Payload   any       `json:"payload"`
}

type agent struct {
	AgentName string `json:"agent"`
}

var (
	messages     = []*message{}
	msgMu        sync.RWMutex
	subscribers  = map[chan *message]string{}
	subMu        sync.RWMutex
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9200"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/v1/messages", handleMessages)
	mux.HandleFunc("/v1/stream", handleStream)

	log.Printf("mock-api starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok","service":"mock-api"}`)
}

func handleMessages(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}

	switch r.Method {
	case http.MethodPost:
		handlePostMessage(w, r)
	case http.MethodGet:
		handleGetMessages(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handlePostMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel        string `json:"channel"`
		Type           string `json:"type"`
		Payload        any    `json:"payload"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid_request","detail":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if req.Channel == "" {
		http.Error(w, `{"error":"invalid_request","detail":"channel is required"}`, http.StatusBadRequest)
		return
	}

	if req.Type == "" {
		req.Type = "request"
	}

	// Check idempotency
	if req.IdempotencyKey != "" {
		msgMu.RLock()
		for _, m := range messages {
			if m.TraceID == req.IdempotencyKey {
				msgMu.RUnlock()
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{
					"id":        m.ID,
					"timestamp": m.Timestamp,
				})
				return
			}
		}
		msgMu.RUnlock()
	}

	msg := &message{
		ID:        "msg_" + randomString(16),
		Channel:   req.Channel,
		Type:      req.Type,
		TraceID:   req.IdempotencyKey,
		Timestamp: time.Now().UTC(),
		Payload:   req.Payload,
	}

	msgMu.Lock()
	messages = append(messages, msg)
	msgMu.Unlock()

	// Notify SSE subscribers
	subMu.RLock()
	for ch, channel := range subscribers {
		if channel == "" || channel == req.Channel {
			select {
			case ch <- msg:
			default:
			}
		}
	}
	subMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"id":        msg.ID,
		"timestamp": msg.Timestamp,
	})
}

func handleGetMessages(w http.ResponseWriter, r *http.Request) {
	channel := r.URL.Query().Get("channel")
	since := r.URL.Query().Get("since")

	var sinceTime time.Time
	if since != "" {
		t, err := time.Parse(time.RFC3339, since)
		if err == nil {
			sinceTime = t
		}
	}

	msgMu.RLock()
	var result []*message
	for _, m := range messages {
		if channel != "" && m.Channel != channel {
			continue
		}
		if !sinceTime.IsZero() && m.Timestamp.Before(sinceTime) {
			continue
		}
		result = append(result, m)
	}
	msgMu.RUnlock()

	if result == nil {
		result = []*message{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func handleStream(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}

	channel := r.URL.Query().Get("channel")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := make(chan *message, 32)
	subMu.Lock()
	subscribers[ch] = channel
	subMu.Unlock()

	defer func() {
		subMu.Lock()
		delete(subscribers, ch)
		subMu.Unlock()
		close(ch)
	}()

	// Send initial ping
	fmt.Fprintf(w, "event: ping\ndata: {\"time\":\"%s\"}\n\n", time.Now().UTC().Format(time.RFC3339))
	flusher.Flush()

	// Send existing messages for channel
	msgMu.RLock()
	for _, m := range messages {
		if channel != "" && m.Channel != channel {
			continue
		}
		data, _ := json.Marshal(m)
		fmt.Fprintf(w, "event: message\ndata: %s\n\n", string(data))
	}
	msgMu.RUnlock()
	flusher.Flush()

	// Stream new messages
	ctx := r.Context()
	pingTicker := time.NewTicker(15 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			data, _ := json.Marshal(msg)
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", string(data))
			flusher.Flush()
		case <-pingTicker.C:
			fmt.Fprintf(w, "event: ping\ndata: {\"time\":\"%s\"}\n\n", time.Now().UTC().Format(time.RFC3339))
			flusher.Flush()
		}
	}
}

func checkAuth(w http.ResponseWriter, r *http.Request) bool {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":"unauthorized","detail":"missing or invalid Bearer token"}`)
		return false
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if !strings.HasPrefix(token, "at_") {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":"unauthorized","detail":"invalid token format"}`)
		return false
	}

	return true
}

func randomString(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}
