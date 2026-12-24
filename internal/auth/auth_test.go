package auth

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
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

func TestTokenStoreSaveIsAtomicForConcurrentReaders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "freeagent", "tokens.json")
	store := tokenStore{path: path}
	if err := store.Save(t.Context(), freeagent.Tokens{AccessToken: "a0", RefreshToken: "r0"}); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	readErr := make(chan error, 1)
	go func() {
		defer close(readErr)
		for {
			select {
			case <-done:
				return
			default:
			}
			got, err := store.load()
			if err == nil && (got.AccessToken == "" || got.RefreshToken == "") {
				err = errors.New("read an empty token record")
			}
			if err != nil {
				readErr <- err
				return
			}
		}
	}()

	for i := 0; i < 500; i++ {
		tokens := freeagent.Tokens{AccessToken: strings.Repeat("a", 4096), RefreshToken: strings.Repeat("r", 4096)}
		if err := store.Save(t.Context(), tokens); err != nil {
			t.Fatal(err)
		}
	}
	close(done)
	if err := <-readErr; err != nil {
		t.Fatalf("reader saw a partial cache: %v", err)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected only the cache file, found %d entries", len(entries))
	}
}

func TestTokenStoreFailedSaveKeepsExistingCache(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "freeagent")
	path := filepath.Join(dir, "tokens.json")
	store := tokenStore{path: path}
	if err := store.Save(t.Context(), freeagent.Tokens{AccessToken: "a", RefreshToken: "r"}); err != nil {
		t.Fatal(err)
	}
	// A read-only directory makes the temp file creation fail.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if os.Geteuid() == 0 {
		t.Skip("permissions are not enforced for root")
	}

	if err := store.Save(t.Context(), freeagent.Tokens{AccessToken: "new", RefreshToken: "new"}); err == nil {
		t.Fatal("expected save to fail")
	}
	got, err := store.load()
	if err != nil || got.AccessToken != "a" || got.RefreshToken != "r" {
		t.Fatalf("existing cache was damaged: %+v, %v", got, err)
	}
}
