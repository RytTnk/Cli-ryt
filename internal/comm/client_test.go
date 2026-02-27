package comm

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/agentctl/internal/config"
)

func TestSendAndRecvWithBearer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mock-access-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		_, _ = w.Write([]byte(`[{"channel":"demo","message":"hello"}]`))
	}))
	defer srv.Close()

	c := NewClient(config.Config{APIBaseURL: srv.URL})
	if err := c.Send(context.Background(), SendRequest{Body: []byte(`{"channel":"demo"}`), BearerToken: "mock-access-token"}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := c.Recv(context.Background(), "demo", false, "jsonl", "mock-access-token", &b); err != nil {
		t.Fatal(err)
	}
	if b.Len() == 0 {
		t.Fatal("no data")
	}
}
