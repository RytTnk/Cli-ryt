package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type msg struct {
	ID      string         `json:"id,omitempty"`
	Channel string         `json:"channel"`
	Type    string         `json:"type,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
	At      string         `json:"timestamp,omitempty"`
}

var (
	mu      sync.Mutex
	data    = map[string][]msg{}
	idempMu sync.Mutex
	idemp   = map[string]msg{}
)

func bearerOK(r *http.Request) bool {
	return r.Header.Get("Authorization") == "Bearer mock-access-token"
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		if !bearerOK(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.Method {
		case http.MethodPost:
			var m msg
			if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			m.At = time.Now().UTC().Format(time.RFC3339)
			if m.Channel == "" {
				http.Error(w, "channel required", http.StatusBadRequest)
				return
			}
			if key := r.Header.Get("Idempotency-Key"); key != "" {
				idempMu.Lock()
				if existing, ok := idemp[key]; ok {
					idempMu.Unlock()
					_ = json.NewEncoder(w).Encode(existing)
					return
				}
				idemp[key] = m
				idempMu.Unlock()
			}
			mu.Lock()
			data[m.Channel] = append(data[m.Channel], m)
			mu.Unlock()
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(m)
		case http.MethodGet:
			ch := r.URL.Query().Get("channel")
			mu.Lock()
			list := append([]msg{}, data[ch]...)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(list)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/v1/stream", func(w http.ResponseWriter, r *http.Request) {
		if !bearerOK(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ch := r.URL.Query().Get("channel")
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for i := 0; i < 5; i++ {
			<-ticker.C
			mu.Lock()
			list := append([]msg{}, data[ch]...)
			mu.Unlock()
			for _, m := range list {
				b, _ := json.Marshal(m)
				_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	})

	println("mock api server on :9200")
	_ = http.ListenAndServe(":9200", mux)
}
