package timeslips

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type updateTestTransport func(*http.Request) (*http.Response, error)

func (f updateTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestUpdateTimeslipSendsOnlyHours(t *testing.T) {
	// Intercept the SDK request without opening a port or changing freeagent.BaseURL.
	wantURL := freeagent.BaseURL + "/timeslips/42"
	transport := updateTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPut || r.URL.String() != wantURL {
			t.Errorf("expected PUT %s, got %s %s", wantURL, r.Method, r.URL)
		}
		if r.Body == nil {
			return nil, fmt.Errorf("missing update request body")
		}
		defer r.Body.Close()

		var payload map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			return nil, fmt.Errorf("decode update request: %w", err)
		}
		fields := payload["timeslip"]
		if len(payload) != 1 || len(fields) != 1 || fields["hours"] != "2.5" {
			t.Errorf(`expected {"timeslip":{"hours":"2.5"}}, got %v`, payload)
		}

		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"timeslip":{"url":"https://example.test/v2/timeslips/42","hours":"2.5"}}`)
		return w.Result(), nil
	})

	ctx := t.Context()
	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	Register(server, faClient, &sync.Mutex{}, Options{Update: true})

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	defer serverSession.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "update_timeslip",
		Arguments: map[string]any{
			"timeslip_id": "42",
			"hours":       "2.5",
		},
	})
	if err != nil {
		t.Fatalf("call update_timeslip: %v", err)
	}
	if result.IsError {
		t.Fatalf("update_timeslip returned a tool error: %+v", result.Content)
	}

	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected structured output, got %T", result.StructuredContent)
	}
	timeslip, ok := output["timeslip"].(map[string]any)
	if !ok || timeslip["url"] != "https://example.test/v2/timeslips/42" || timeslip["hours"] != "2.5" {
		t.Errorf("expected the saved timeslip with updated hours, got %v", output["timeslip"])
	}
}
