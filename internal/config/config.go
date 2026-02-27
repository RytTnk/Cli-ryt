package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	AuthURL       string `json:"auth_url"`
	TokenURL      string `json:"token_url"`
	APIBaseURL    string `json:"api_base_url"`
	ClientID      string `json:"client_id"`
	RedirectHost  string `json:"redirect_host"`
	RedirectPort  int    `json:"redirect_port"`
	RedirectPath  string `json:"redirect_path"`
	Scopes        string `json:"scopes"`
	ServiceName   string `json:"service_name"`
	TokenFileName string `json:"token_file_name"`
}

func defaultConfig() Config {
	return Config{
		AuthURL:       "http://localhost:18080/oauth/authorize",
		TokenURL:      "http://localhost:18080/oauth/token",
		APIBaseURL:    "http://localhost:18081",
		ClientID:      "agentctl-dev-client",
		RedirectHost:  "127.0.0.1",
		RedirectPort:  38080,
		RedirectPath:  "/callback",
		Scopes:        "agent:read agent:write",
		ServiceName:   "agentctl",
		TokenFileName: "token.json",
	}
}

func Load() (Config, error) {
	cfg := defaultConfig()
	path := os.Getenv("AGENTCTL_CONFIG")
	if path == "" {
		return cfg, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func ConfigDir() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".agentctl"), nil
}
