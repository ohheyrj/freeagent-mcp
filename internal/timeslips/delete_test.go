package timeslips

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestDeleteTimeslipsCallsFreeAgent(t *testing.T) {
	transport := updateTestTransport(func(r *http.Request) (*http.Response, error) {
		wantURL := freeagent.BaseURL + "/timeslips/9999"
		if r.Method != http.MethodDelete || r.URL.String() != wantURL {
			t.Errorf("expected DELETE %s, got %s %s", wantURL, r.Method, r.URL)
		}
		if r.Body != nil && r.Body != http.NoBody {
			t.Error("expected DELETE request to have no body")
		}
		w := httptest.NewRecorder()
		w.WriteHeader(http.StatusNoContent)
		return w.Result(), nil
	})

	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	Register(server, faClient, &sync.Mutex{}, Options{Delete: true})
	ctx := t.Context()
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
		Name:      "delete_timeslip",
		Arguments: map[string]any{"timeslip_id": "9999"},
	})
	if err != nil {
		t.Fatalf("call delete_timelip: %v", err)
	}
	if result.IsError {
		t.Fatalf("delete_timeslip returned a tool error: %v", result.Content)
	}
	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected structured output, got %T", result.StructuredContent)
	}
	if output["deleted"] != true || output["timeslip_id"] != "9999" {
		t.Fatalf("expected confrmation that timeslip 9999 was deleted, got %v", output)
	}
}
