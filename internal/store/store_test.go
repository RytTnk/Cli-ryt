package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	creds := &Credentials{
		AccessToken:  "at_test_token_12345",
		RefreshToken: "rt_test_refresh_67890",
		ExpiresAt:    time.Now().Add(1 * time.Hour),
		Scope:        "messages:write messages:read",
		TokenURL:     "http://localhost:9100/token",
		ClientID:     "agentctl",
		APIBase:      "http://localhost:9200",
	}

	if err := s.Save(creds); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Verify file permissions
	info, err := os.Stat(filepath.Join(dir, "credentials.json"))
	if err != nil {
		t.Fatalf("Stat() error: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("file permissions = %o, want 0600", info.Mode().Perm())
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if loaded.AccessToken != creds.AccessToken {
		t.Errorf("AccessToken = %s, want %s", loaded.AccessToken, creds.AccessToken)
	}
	if loaded.RefreshToken != creds.RefreshToken {
		t.Errorf("RefreshToken = %s, want %s", loaded.RefreshToken, creds.RefreshToken)
	}
	if loaded.APIBase != creds.APIBase {
		t.Errorf("APIBase = %s, want %s", loaded.APIBase, creds.APIBase)
	}
}

func TestStoreDelete(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	creds := &Credentials{AccessToken: "at_test"}
	if err := s.Save(creds); err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(); err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	_, err = s.Load()
	if err == nil {
		t.Error("Load() after Delete() should return error")
	}
}

func TestStoreLoadNotLoggedIn(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.Load()
	if err == nil {
		t.Error("Load() with no credentials should return error")
	}
}

func TestCredentialsExpiry(t *testing.T) {
	expired := &Credentials{
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	if !expired.IsExpired() {
		t.Error("should be expired")
	}

	valid := &Credentials{
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	if valid.IsExpired() {
		t.Error("should not be expired")
	}

	expiringSoon := &Credentials{
		ExpiresAt: time.Now().Add(30 * time.Second),
	}
	if !expiringSoon.IsExpiringSoon(60 * time.Second) {
		t.Error("should be expiring soon")
	}
}
