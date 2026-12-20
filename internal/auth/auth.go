// Package auth builds a FreeAgent client from the server's environment and the
// local token cache.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/ohheyrj/freeagent"
)

// tokenStore persists refreshed tokens in the local cache directory, in the
// same file the FreeAgent CLI uses, so both share one login.
type tokenStore struct{ path string }

func cachePath(baseURL string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "freeagent", fmt.Sprintf("tokens-%s.json", u.Host)), nil
}

func (s tokenStore) load() (freeagent.Tokens, error) {
	var tokens freeagent.Tokens
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return tokens, nil
	}
	if err != nil {
		return tokens, err
	}
	return tokens, json.Unmarshal(data, &tokens)
}

// Save writes tokens with owner-only permissions.
func (s tokenStore) Save(_ context.Context, tokens freeagent.Tokens) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

// NewClient reads FREEAGENT_CLIENT_ID, FREEAGENT_CLIENT_SECRET and
// FREEAGENT_BASE_URL from the environment. Cached tokens take precedence over
// FREEAGENT_ACCESS_TOKEN and FREEAGENT_REFRESH_TOKEN. Refreshed tokens are
// written back to the cache.
func NewClient() (*freeagent.Client, error) {
	cfg := freeagent.Config{
		AccessToken:  os.Getenv("FREEAGENT_ACCESS_TOKEN"),
		RefreshToken: os.Getenv("FREEAGENT_REFRESH_TOKEN"),
		ClientID:     os.Getenv("FREEAGENT_CLIENT_ID"),
		ClientSecret: os.Getenv("FREEAGENT_CLIENT_SECRET"),
		BaseURL:      os.Getenv("FREEAGENT_BASE_URL"),
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = freeagent.DefaultBaseURL
	} else {
		slog.Info("Using FreeAgent API", "base_url", baseURL)
	}

	if path, err := cachePath(baseURL); err == nil {
		store := tokenStore{path: path}
		cfg.TokenStore = store
		if cached, err := store.load(); err != nil {
			slog.Warn("Ignoring unreadable token cache", "error", err)
		} else {
			if cached.AccessToken != "" {
				cfg.AccessToken = cached.AccessToken
			}
			if cached.RefreshToken != "" {
				cfg.RefreshToken = cached.RefreshToken
			}
		}
	} else {
		slog.Warn("Token cache unavailable; refreshed tokens will not be saved", "error", err)
	}

	var missing []string
	for _, v := range []struct{ name, value string }{
		{"FREEAGENT_ACCESS_TOKEN", cfg.AccessToken},
		{"FREEAGENT_REFRESH_TOKEN", cfg.RefreshToken},
		{"FREEAGENT_CLIENT_ID", cfg.ClientID},
		{"FREEAGENT_CLIENT_SECRET", cfg.ClientSecret},
	} {
		if v.value == "" {
			missing = append(missing, v.name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	return freeagent.NewClient(cfg)
}
