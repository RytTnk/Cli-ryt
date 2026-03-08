package auth

import (
	"strings"
	"testing"
)

func TestAuthorizeURL(t *testing.T) {
	url := AuthorizeURL(
		"http://localhost:9100/authorize",
		"agentctl",
		"http://127.0.0.1:54545/callback",
		"test_challenge",
		"test_state",
		[]string{"messages:write", "messages:read"},
	)

	if !strings.Contains(url, "response_type=code") {
		t.Error("URL should contain response_type=code")
	}
	if !strings.Contains(url, "client_id=agentctl") {
		t.Error("URL should contain client_id")
	}
	if !strings.Contains(url, "code_challenge=test_challenge") {
		t.Error("URL should contain code_challenge")
	}
	if !strings.Contains(url, "code_challenge_method=S256") {
		t.Error("URL should contain code_challenge_method=S256")
	}
	if !strings.Contains(url, "state=test_state") {
		t.Error("URL should contain state")
	}
	if !strings.Contains(url, "scope=messages") {
		t.Error("URL should contain scope")
	}
}

func TestRedirectURI(t *testing.T) {
	uri := RedirectURI(54545)
	expected := "http://127.0.0.1:54545/callback"
	if uri != expected {
		t.Errorf("RedirectURI = %s, want %s", uri, expected)
	}
}
