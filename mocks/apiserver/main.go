package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type msg struct {
	Channel string `json:"channel"`
	Message string `json:"message"`
	At      string `json:"at"`
}

var (
	mu   sync.Mutex
	data = map[string][]msg{}
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var m msg
			_ = json.NewDecoder(r.Body).Decode(&m)
			m.At = time.Now().Format(time.RFC3339)
			mu.Lock()
			data[m.Channel] = append(data[m.Channel], m)
			mu.Unlock()
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"status":"queued"}`))
		case http.MethodGet:
			ch := r.URL.Query().Get("channel")
			mu.Lock()
			list := data[ch]
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(list)
		}
	})
	mux.HandleFunc("/v1/stream", func(w http.ResponseWriter, r *http.Request) {
		ch := r.URL.Query().Get("channel")
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for i := 0; i < 5; i++ {
			<-ticker.C
			mu.Lock()
			list := data[ch]
			mu.Unlock()
			for _, m := range list {
				b, _ := json.Marshal(m)
				fmt.Fprintf(w, "data: %s\n\n", b)
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	})
	println("mock api server on :18081")
	http.ListenAndServe(":18081", mux)
}
