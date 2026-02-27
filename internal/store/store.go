package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	serviceName = "agentctl"
	accountName = "default"
)

// Credentials holds the stored authentication tokens.
type Credentials struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
	Scope        string    `json:"scope,omitempty"`
	TokenURL     string    `json:"token_url,omitempty"`
	ClientID     string    `json:"client_id,omitempty"`
	APIBase      string    `json:"api_base,omitempty"`
}

// Store provides token persistence.
type Store struct {
	dir string
}

// New creates a new Store. If dir is empty, defaults to ~/.agentctl.
func New(dir string) (*Store, error) {
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("cannot determine home directory: %w", err)
		}
		dir = filepath.Join(home, ".agentctl")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("cannot create store directory: %w", err)
	}
	return &Store{dir: dir}, nil
}

func (s *Store) credPath() string {
	return filepath.Join(s.dir, "credentials.json")
}

// Save persists credentials to the file store.
// In a production implementation, this would try OS keyring first.
func (s *Store) Save(creds *Credentials) error {
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling credentials: %w", err)
	}
	if err := os.WriteFile(s.credPath(), data, 0600); err != nil {
		return fmt.Errorf("writing credentials file: %w", err)
	}
	return nil
}

// Load reads credentials from the store.
func (s *Store) Load() (*Credentials, error) {
	data, err := os.ReadFile(s.credPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("not logged in (no credentials found)")
		}
		return nil, fmt.Errorf("reading credentials: %w", err)
	}
	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("parsing credentials: %w", err)
	}
	return &creds, nil
}

// Delete removes stored credentials (logout).
func (s *Store) Delete() error {
	err := os.Remove(s.credPath())
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing credentials: %w", err)
	}
	return nil
}

// IsExpired checks if the stored token has expired.
func (c *Credentials) IsExpired() bool {
	if c.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(c.ExpiresAt)
}

// IsExpiringSoon checks if the token expires within the given duration.
func (c *Credentials) IsExpiringSoon(within time.Duration) bool {
	if c.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().Add(within).After(c.ExpiresAt)
}

// Dir returns the store directory path.
func (s *Store) Dir() string {
	return s.dir
}
