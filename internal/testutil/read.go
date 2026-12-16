package testutil

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// NewGETSession serves a JSON fixture for the expected FreeAgent path and query.
func NewGETSession(t *testing.T, register func(*mcp.Server, *freeagent.Client, *sync.Mutex), path, body string) *mcp.ClientSession {
	t.Helper()
	transport := RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		want := freeagent.BaseURL + path
		if r.Method != http.MethodGet || r.URL.String() != want {
			return nil, fmt.Errorf("expected GET %s, got %s %s", want, r.Method, r.URL)
		}
		return JSONResponse(http.StatusOK, body), nil
	})
	return NewSession(t, func(server *mcp.Server) {
		register(server, &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}, &sync.Mutex{})
	})
}

// SingleRow extracts the only object from a list in structured tool output.
func SingleRow(t *testing.T, output map[string]any, key string) map[string]any {
	t.Helper()
	rows, ok := output[key].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("expected one row under %q, got %#v", key, output)
	}
	row, ok := rows[0].(map[string]any)
	if !ok {
		t.Fatalf("expected object under %q, got %T", key, rows[0])
	}
	return row
}
