// Package testutil provides in-memory MCP sessions and HTTP fixtures for tool tests.
package testutil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RoundTripFunc adapts a function to the [http.RoundTripper] interface.
type RoundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f with r.
func (f RoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// NewSession calls register on a new MCP server and connects an in-memory
// client to it. Both sessions close when the test finishes.
func NewSession(t *testing.T, register func(*mcp.Server)) *mcp.ClientSession {
	t.Helper()
	ctx := t.Context()

	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	register(server)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	t.Cleanup(func() { serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	t.Cleanup(func() { session.Close() })

	return session
}

// CallToolOK calls a tool and returns its structured output as an object.
func CallToolOK(t *testing.T, session *mcp.ClientSession, name string, args any) map[string]any {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if result.IsError {
		for _, content := range result.Content {
			if text, ok := content.(*mcp.TextContent); ok {
				t.Log(text.Text)
			}
		}
		t.Fatalf("%s returned a tool error", name)
	}
	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("%s: expected structured output object, got %T", name, result.StructuredContent)
	}
	return output
}

// CallToolError checks that the tool returns an MCP error result containing want.
func CallToolError(t *testing.T, session *mcp.ClientSession, name string, args any, want string) {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Errorf("call %s: expected a tool error result, got RPC error: %v", name, err)
		return
	}
	if !result.IsError {
		t.Errorf("%s: expected a tool error containing %q, got success", name, want)
		return
	}
	var message strings.Builder
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			message.WriteString(text.Text)
			message.WriteByte('\n')
		}
	}
	if got := strings.TrimSuffix(message.String(), "\n"); !strings.Contains(got, want) {
		t.Errorf("%s: expected a tool error containing %q, got %q", name, want, got)
	}
}

// JSONResponse builds a fake HTTP response with a JSON body.
func JSONResponse(status int, body string) *http.Response {
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	io.WriteString(w, body)
	return w.Result()
}
