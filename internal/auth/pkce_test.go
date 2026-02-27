package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestGenerateCodeVerifier(t *testing.T) {
	v1, err := GenerateCodeVerifier()
	if err != nil {
		t.Fatalf("GenerateCodeVerifier() error: %v", err)
	}
	if len(v1) == 0 {
		t.Fatal("verifier is empty")
	}

	// Should be base64url encoded (86 chars for 64 bytes)
	if len(v1) != 86 {
		t.Errorf("expected verifier length 86, got %d", len(v1))
	}

	// Two calls should produce different verifiers
	v2, err := GenerateCodeVerifier()
	if err != nil {
		t.Fatalf("GenerateCodeVerifier() error: %v", err)
	}
	if v1 == v2 {
		t.Error("two verifiers should be different")
	}
}

func TestCodeChallengeS256(t *testing.T) {
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	challenge := CodeChallengeS256(verifier)

	// Verify manually
	h := sha256.Sum256([]byte(verifier))
	expected := base64.RawURLEncoding.EncodeToString(h[:])

	if challenge != expected {
		t.Errorf("challenge mismatch: got %s, want %s", challenge, expected)
	}
}

func TestCodeChallengeRoundTrip(t *testing.T) {
	verifier, err := GenerateCodeVerifier()
	if err != nil {
		t.Fatal(err)
	}

	challenge := CodeChallengeS256(verifier)

	// Simulate server-side verification
	h := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(h[:])

	if computed != challenge {
		t.Error("PKCE round-trip verification failed")
	}
}

func TestGenerateState(t *testing.T) {
	s1, err := GenerateState()
	if err != nil {
		t.Fatalf("GenerateState() error: %v", err)
	}
	if len(s1) == 0 {
		t.Fatal("state is empty")
	}

	s2, err := GenerateState()
	if err != nil {
		t.Fatalf("GenerateState() error: %v", err)
	}
	if s1 == s2 {
		t.Error("two states should be different")
	}
}
