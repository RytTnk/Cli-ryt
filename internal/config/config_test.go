package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AuthURL == "" || cfg.TokenURL == "" || cfg.APIBaseURL == "" {
		t.Fatal("expected default urls")
	}
	if cfg.RedirectPort != 54545 {
		t.Fatalf("unexpected default callback port: %d", cfg.RedirectPort)
	}
}
