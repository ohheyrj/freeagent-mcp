package auth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ohheyrj/freeagent"
)

func setEnv(t *testing.T, cache string) {
	t.Helper()
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("FREEAGENT_BASE_URL", "https://api.sandbox.freeagent.com/v2")
	t.Setenv("FREEAGENT_CLIENT_ID", "id")
	t.Setenv("FREEAGENT_CLIENT_SECRET", "secret")
	t.Setenv("FREEAGENT_ACCESS_TOKEN", "env-access")
	t.Setenv("FREEAGENT_REFRESH_TOKEN", "env-refresh")
}

func TestNewClientReportsMissingVariables(t *testing.T) {
	setEnv(t, t.TempDir())
	t.Setenv("FREEAGENT_CLIENT_SECRET", "")
	t.Setenv("FREEAGENT_REFRESH_TOKEN", "")

	_, err := NewClient()
	if err == nil || !strings.Contains(err.Error(), "FREEAGENT_REFRESH_TOKEN, FREEAGENT_CLIENT_SECRET") {
		t.Fatalf("expected missing variables error, got %v", err)
	}
}

func TestNewClientPrefersCachedTokens(t *testing.T) {
	cache := t.TempDir()
	setEnv(t, cache)
	path, err := cachePath("https://api.sandbox.freeagent.com/v2")
	if err != nil {
		t.Fatal(err)
	}
	if err := (tokenStore{path: path}).Save(t.Context(), freeagent.Tokens{AccessToken: "cached-access", RefreshToken: "cached-refresh"}); err != nil {
		t.Fatal(err)
	}

	client, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if got := client.Tokens(); got.AccessToken != "cached-access" || got.RefreshToken != "cached-refresh" {
		t.Fatalf("expected cached tokens, got %+v", got)
	}
}

func TestNewClientFallsBackToEnvironmentTokens(t *testing.T) {
	setEnv(t, t.TempDir())

	client, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if got := client.Tokens(); got.AccessToken != "env-access" || got.RefreshToken != "env-refresh" {
		t.Fatalf("expected environment tokens, got %+v", got)
	}
}

func TestTokenStoreSavePrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "freeagent", "tokens.json")
	if err := (tokenStore{path: path}).Save(t.Context(), freeagent.Tokens{AccessToken: "a", RefreshToken: "r"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600, got %v", info.Mode().Perm())
	}
	got, err := (tokenStore{path: path}).load()
	if err != nil || got.AccessToken != "a" || got.RefreshToken != "r" {
		t.Fatalf("round trip failed: %+v, %v", got, err)
	}
}
