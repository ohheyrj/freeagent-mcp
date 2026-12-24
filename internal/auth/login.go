package auth

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/ohheyrj/go-freeagent"
)

// DefaultRedirectURI matches the FreeAgent CLI's default callback, so an OAuth
// app registered for the CLI works without changes.
const DefaultRedirectURI = "http://localhost:8080/callback"

const loginTimeout = 5 * time.Minute

// LoginOptions configures [Login].
type LoginOptions struct {
	// RedirectURI must match one registered for the OAuth app.
	RedirectURI string
	// Listen is the callback listener's address. It defaults to 127.0.0.1 on
	// the redirect URI's port.
	Listen string
	// Paste reads the redirected URL from Stdin instead of listening.
	Paste bool
	// NoBrowser stops Login from opening the approval URL.
	NoBrowser bool

	Stdin  io.Reader
	Stderr io.Writer
	// openURL opens the approval URL. Tests replace it.
	openURL func(string) error
	// listener replaces the callback listener in tests.
	listener net.Listener
}

// RunLogin parses the login subcommand's arguments and runs [Login] with the
// process's standard streams.
func RunLogin(ctx context.Context, args []string) error {
	opts := LoginOptions{Stdin: os.Stdin, Stderr: os.Stderr}
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	redirect := os.Getenv("FREEAGENT_REDIRECT_URI")
	if redirect == "" {
		redirect = DefaultRedirectURI
	}
	fs.StringVar(&opts.RedirectURI, "redirect-uri", redirect, "OAuth redirect URI registered for the app (env FREEAGENT_REDIRECT_URI)")
	fs.StringVar(&opts.Listen, "listen", "", "callback listen address (default 127.0.0.1 on the redirect URI's port)")
	fs.BoolVar(&opts.Paste, "paste", false, "paste the redirected URL instead of listening for the callback")
	fs.BoolVar(&opts.NoBrowser, "no-browser", false, "print the approval URL without opening a browser")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("login: unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	return Login(ctx, opts)
}

// Login runs FreeAgent's OAuth authorization-code flow and saves the tokens to
// the cache the server reads at startup. It reads FREEAGENT_CLIENT_ID,
// FREEAGENT_CLIENT_SECRET and FREEAGENT_BASE_URL from the environment.
func Login(ctx context.Context, opts LoginOptions) error {
	cfg := freeagent.Config{
		ClientID:     os.Getenv("FREEAGENT_CLIENT_ID"),
		ClientSecret: os.Getenv("FREEAGENT_CLIENT_SECRET"),
		BaseURL:      baseURL(),
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return errors.New("FREEAGENT_CLIENT_ID and FREEAGENT_CLIENT_SECRET must be set")
	}
	redirect, err := url.Parse(opts.RedirectURI)
	if err != nil || (redirect.Scheme != "http" && redirect.Scheme != "https") || redirect.Host == "" {
		return fmt.Errorf("invalid redirect URI %q", opts.RedirectURI)
	}
	path, err := cachePath(cfg.BaseURL)
	if err != nil {
		return fmt.Errorf("locate token cache: %w", err)
	}
	state, err := randomState()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()

	var code string
	if opts.Paste {
		code, err = pasteCode(ctx, opts, authURL(cfg.BaseURL, cfg.ClientID, opts.RedirectURI, state), state)
	} else {
		code, err = callbackCode(ctx, opts, redirect, authURL(cfg.BaseURL, cfg.ClientID, opts.RedirectURI, state), state)
	}
	if err != nil {
		return err
	}

	tokens, err := freeagent.ExchangeAuthorizationCode(ctx, cfg, code, opts.RedirectURI)
	if err != nil {
		return err
	}
	if err := (tokenStore{path: path}).Save(ctx, tokens); err != nil {
		return fmt.Errorf("save tokens: %w", err)
	}
	fmt.Fprintf(opts.Stderr, "Logged in. Tokens saved to %s\n", path)
	return nil
}

func baseURL() string {
	if u := os.Getenv("FREEAGENT_BASE_URL"); u != "" {
		return u
	}
	return freeagent.DefaultBaseURL
}

func authURL(base, clientID, redirectURI, state string) string {
	q := url.Values{
		"client_id":     {clientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"state":         {state},
	}
	return strings.TrimRight(base, "/") + "/approve_app?" + q.Encode()
}

func showAuthURL(opts LoginOptions, u string) {
	fmt.Fprintf(opts.Stderr, "Open this URL to approve access to FreeAgent:\n\n  %s\n\n", u)
	if opts.NoBrowser {
		return
	}
	open := opts.openURL
	if open == nil {
		open = openBrowser
	}
	if err := open(u); err != nil {
		fmt.Fprintf(opts.Stderr, "(couldn't open a browser: %v)\n", err)
	}
}

// codeFromQuery checks state and returns the authorization code.
func codeFromQuery(q url.Values, state string) (string, error) {
	if q.Get("state") != state {
		return "", errors.New("state mismatch: the response doesn't belong to this login")
	}
	if e := q.Get("error"); e != "" {
		if d := q.Get("error_description"); d != "" {
			return "", fmt.Errorf("authorization failed: %s (%s)", e, d)
		}
		return "", fmt.Errorf("authorization failed: %s", e)
	}
	code := q.Get("code")
	if code == "" {
		return "", errors.New("no authorization code in the response")
	}
	return code, nil
}

func callbackCode(ctx context.Context, opts LoginOptions, redirect *url.URL, approveURL, state string) (string, error) {
	ln := opts.listener
	if ln == nil {
		addr := opts.Listen
		if addr == "" {
			port := redirect.Port()
			if port == "" {
				return "", fmt.Errorf("redirect URI %q has no port; set --listen", opts.RedirectURI)
			}
			addr = net.JoinHostPort("127.0.0.1", port)
		}
		var err error
		if ln, err = net.Listen("tcp", addr); err != nil {
			return "", fmt.Errorf("callback listener: %w", err)
		}
	}

	type result struct {
		code string
		err  error
	}
	results := make(chan result, 1)
	callbackPath := redirect.EscapedPath()
	if callbackPath == "" {
		callbackPath = "/"
	}
	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			// Ignore requests that aren't this login's callback, such as a
			// browser's favicon request or a stale tab, and keep waiting.
			http.Error(w, "this isn't the callback for the current login", http.StatusBadRequest)
			return
		}
		code, err := codeFromQuery(q, state)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			fmt.Fprintln(w, "Logged in to FreeAgent. You can close this window.")
		}
		select {
		case results <- result{code, err}:
		default:
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	fmt.Fprintf(opts.Stderr, "Waiting for the callback on %s\n", ln.Addr())
	showAuthURL(opts, approveURL)

	select {
	case r := <-results:
		return r.code, r.err
	case err := <-serveErr:
		return "", fmt.Errorf("callback listener: %w", err)
	case <-ctx.Done():
		return "", fmt.Errorf("waiting for the callback: %w", ctx.Err())
	}
}

func pasteCode(ctx context.Context, opts LoginOptions, approveURL, state string) (string, error) {
	showAuthURL(opts, approveURL)
	fmt.Fprintln(opts.Stderr, "After approving, your browser goes to the redirect URI, which may show an error page.")
	fmt.Fprint(opts.Stderr, "Paste the full address from the browser's address bar: ")

	lines := make(chan string, 1)
	readErr := make(chan error, 1)
	go func() {
		line, err := bufio.NewReader(opts.Stdin).ReadString('\n')
		if strings.TrimSpace(line) != "" {
			lines <- line
			return
		}
		if err == nil {
			err = errors.New("empty input")
		}
		readErr <- err
	}()

	var line string
	select {
	case line = <-lines:
	case err := <-readErr:
		return "", fmt.Errorf("read pasted URL: %w", err)
	case <-ctx.Done():
		return "", fmt.Errorf("waiting for the pasted URL: %w", ctx.Err())
	}
	u, err := url.Parse(strings.TrimSpace(line))
	if err != nil || u.RawQuery == "" {
		return "", errors.New("paste the full redirected URL, including ?code=…&state=…")
	}
	return codeFromQuery(u.Query(), state)
}

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// openBrowser opens u with the platform's opener, if there is one. The
// container image has none, so Login just prints the URL there.
func openBrowser(u string) error {
	var name string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "linux":
		name = "xdg-open"
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler"}
	default:
		return fmt.Errorf("unsupported OS %s", runtime.GOOS)
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return err
	}
	return exec.Command(path, append(args, u)...).Start()
}
