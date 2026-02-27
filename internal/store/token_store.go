package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/example/agentctl/internal/config"
	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

type TokenStore struct {
	service string
	file    string
}

func NewTokenStore(cfg config.Config) (*TokenStore, error) {
	dir, err := config.ConfigDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &TokenStore{service: cfg.ServiceName, file: filepath.Join(dir, cfg.TokenFileName)}, nil
}

func (s *TokenStore) Save(_ context.Context, tok *oauth2.Token) error {
	b, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	if err := keyring.Set(s.service, "default", string(b)); err == nil {
		return nil
	}
	return os.WriteFile(s.file, b, 0o600)
}

func (s *TokenStore) Load(_ context.Context) (*oauth2.Token, error) {
	v, err := keyring.Get(s.service, "default")
	if err == nil {
		var t oauth2.Token
		if uErr := json.Unmarshal([]byte(v), &t); uErr == nil {
			return &t, nil
		}
	}

	b, ferr := os.ReadFile(s.file)
	if ferr != nil {
		return nil, errors.New("no token found")
	}
	var t oauth2.Token
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("decode token: %w", err)
	}
	return &t, nil
}

func (s *TokenStore) Delete(_ context.Context) error {
	_ = keyring.Delete(s.service, "default")
	if err := os.Remove(s.file); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
