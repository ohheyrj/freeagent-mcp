package auth

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
)

// fakeFreeAgent serves the token endpoint and records the exchange request.
type fakeFreeAgent struct {
	*httptest.Server
	mu   sync.Mutex
	form url.Values
}

func newFakeFreeAgent(t *testing.T) *fakeFreeAgent {
	t.Helper()
	f := &fakeFreeAgent{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v2/token_endpoint" {
			http.NotFound(w, r)
			return
		}
		if id, secret, ok := r.BasicAuth(); !ok || id != "id" || secret != "secret" {
			http.Error(w, "bad client credentials", http.StatusUnauthorized)
			return
		}
		_ = r.ParseForm()
		f.mu.Lock()
		f.form = r.PostForm
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"new-access","refresh_token":"new-refresh"}`)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeFreeAgent) exchanged() url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.form
}

func setLoginEnv(t *testing.T, fa *fakeFreeAgent) string {
	t.Helper()
	setEnv(t, t.TempDir())
	t.Setenv("FREEAGENT_BASE_URL", fa.URL+"/v2")
	path, err := cachePath(fa.URL + "/v2")
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// approveState checks the approval URL and returns its state.
func approveState(t *testing.T, fa *fakeFreeAgent, raw string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Errorf("approval URL: %v", err)
		return ""
	}
	q := u.Query()
	if got := u.Scheme + "://" + u.Host + u.Path; got != fa.URL+"/v2/approve_app" {
		t.Errorf("approval URL = %s", got)
	}
	if q.Get("client_id") != "id" || q.Get("response_type") != "code" || q.Get("redirect_uri") != DefaultRedirectURI || q.Get("state") == "" {
		t.Errorf("approval URL query = %v", q)
	}
	return q.Get("state")
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return ln
}

func get(t *testing.T, rawURL string) int {
	t.Helper()
	res, err := http.Get(rawURL)
	if err != nil {
		t.Errorf("GET %s: %v", rawURL, err)
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}

func TestLoginCallbackSavesTokens(t *testing.T) {
	fa := newFakeFreeAgent(t)
	path := setLoginEnv(t, fa)
	ln := listen(t)
	base := "http://" + ln.Addr().String()

	var stderr bytes.Buffer
	err := Login(t.Context(), LoginOptions{
		RedirectURI: DefaultRedirectURI,
		Stderr:      &stderr,
		listener:    ln,
		openURL: func(raw string) error {
			state := approveState(t, fa, raw)
			go func() {
				// Unrelated requests must not end the login.
				if code := get(t, base+"/favicon.ico"); code != http.StatusNotFound {
					t.Errorf("favicon status = %d", code)
				}
				if code := get(t, base+"/callback?code=evil&state=wrong"); code != http.StatusBadRequest {
					t.Errorf("wrong state status = %d", code)
				}
				if code := get(t, base+"/callback?code=the-code&state="+state); code != http.StatusOK {
					t.Errorf("callback status = %d", code)
				}
			}()
			return nil
		},
	})
	if err != nil {
		t.Fatalf("login: %v\n%s", err, stderr.String())
	}

	form := fa.exchanged()
	if form.Get("grant_type") != "authorization_code" || form.Get("code") != "the-code" || form.Get("redirect_uri") != DefaultRedirectURI {
		t.Fatalf("exchange form = %v", form)
	}
	got, err := (tokenStore{path: path}).load()
	if err != nil || got.AccessToken != "new-access" || got.RefreshToken != "new-refresh" {
		t.Fatalf("cached tokens = %+v, %v", got, err)
	}
	if !strings.Contains(stderr.String(), "/v2/approve_app?") {
		t.Fatalf("approval URL not printed:\n%s", stderr.String())
	}
}

func TestLoginCallbackReportsDenial(t *testing.T) {
	fa := newFakeFreeAgent(t)
	path := setLoginEnv(t, fa)
	ln := listen(t)
	base := "http://" + ln.Addr().String()

	err := Login(t.Context(), LoginOptions{
		RedirectURI: DefaultRedirectURI,
		Stderr:      io.Discard,
		listener:    ln,
		openURL: func(raw string) error {
			state := approveState(t, fa, raw)
			go get(t, base+"/callback?error=access_denied&state="+state)
			return nil
		},
	})
	if err == nil || !strings.Contains(err.Error(), "access_denied") {
		t.Fatalf("expected access_denied error, got %v", err)
	}
	if fa.exchanged() != nil {
		t.Fatal("code exchange should not run after a denial")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected no token cache, got %v", err)
	}
}

func TestLoginPasteSavesTokens(t *testing.T) {
	fa := newFakeFreeAgent(t)
	path := setLoginEnv(t, fa)
	stdinR, stdinW := io.Pipe()
	defer stdinW.Close()

	err := Login(t.Context(), LoginOptions{
		RedirectURI: DefaultRedirectURI,
		Paste:       true,
		Stdin:       stdinR,
		Stderr:      io.Discard,
		openURL: func(raw string) error {
			state := approveState(t, fa, raw)
			go io.WriteString(stdinW, "  "+DefaultRedirectURI+"?code=pasted&state="+state+"\n")
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := fa.exchanged().Get("code"); got != "pasted" {
		t.Fatalf("exchanged code = %q", got)
	}
	got, err := (tokenStore{path: path}).load()
	if err != nil || got.AccessToken != "new-access" {
		t.Fatalf("cached tokens = %+v, %v", got, err)
	}
}

func TestLoginPasteRejectsBadInput(t *testing.T) {
	for name, input := range map[string]string{
		"wrong state": DefaultRedirectURI + "?code=c&state=other\n",
		"no query":    "just-a-code\n",
		"empty":       "\n",
	} {
		t.Run(name, func(t *testing.T) {
			fa := newFakeFreeAgent(t)
			setLoginEnv(t, fa)
			err := Login(t.Context(), LoginOptions{
				RedirectURI: DefaultRedirectURI,
				Paste:       true,
				NoBrowser:   true,
				Stdin:       strings.NewReader(input),
				Stderr:      io.Discard,
			})
			if err == nil {
				t.Fatal("expected an error")
			}
			if fa.exchanged() != nil {
				t.Fatal("code exchange should not run")
			}
		})
	}
}

func TestLoginRequiresClientCredentials(t *testing.T) {
	fa := newFakeFreeAgent(t)
	setLoginEnv(t, fa)
	t.Setenv("FREEAGENT_CLIENT_SECRET", "")
	err := Login(t.Context(), LoginOptions{RedirectURI: DefaultRedirectURI, Stderr: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "FREEAGENT_CLIENT_SECRET") {
		t.Fatalf("expected missing credentials error, got %v", err)
	}
}

func TestRunLoginRejectsExtraArguments(t *testing.T) {
	if err := RunLogin(t.Context(), []string{"--paste", "extra"}); err == nil {
		t.Fatal("expected an error")
	}
}
