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

// CallToolResource calls a tool and checks that it returns one embedded resource
// without duplicating the file in text or structured output.
func CallToolResource(t *testing.T, session *mcp.ClientSession, name string, args any) *mcp.ResourceContents {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if result.IsError || len(result.Content) != 1 || result.StructuredContent != nil {
		t.Fatalf("%s: expected only one resource, got isError=%t, content count=%d, structured=%T", name, result.IsError, len(result.Content), result.StructuredContent)
	}
	embedded, ok := result.Content[0].(*mcp.EmbeddedResource)
	if !ok || embedded.Resource == nil {
		t.Fatalf("%s: expected a populated embedded resource, got %T", name, result.Content[0])
	}
	return embedded.Resource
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
