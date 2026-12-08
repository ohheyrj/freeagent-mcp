package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestDeleteTimeslipsCallsFreeAgent(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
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

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := connectForTest(t, faClient, toolPermissions{TimeslipsDelete: true})
	ctx := t.Context()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "delete_timeslip",
		Arguments: map[string]any{"timeslip_id": "9999"},
	})
	if err != nil {
		t.Fatalf("call delete_timeslip: %v", err)
	}
	if result.IsError {
		t.Fatalf("delete_timeslip returned a tool error: %v", result.Content)
	}
	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected structured output, got %T", result.StructuredContent)
	}
	if output["deleted"] != true || output["timeslip_id"] != "9999" {
		t.Fatalf("expected confirmation that timeslip 9999 was deleted, got %v", output)
	}
}
