package invoices

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestGetContact(t *testing.T) {
	wantURL := freeagent.BaseURL + "/contacts/42"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != wantURL {
			return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK, `{"contact":{"organisation_name":"Example Ltd"}}`), nil
	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{})
	})

	output := testutil.CallToolOK(t, session, "get_contact", map[string]any{"contact_id": "42"})
	contact, ok := output["contact"].(map[string]any)
	if !ok {
		t.Fatalf("expected contact object, got %T", output["contact"])
	}
	if got := contact["organisation_name"]; got != "Example Ltd" {
		t.Errorf("organisation_name = %v, want %q", got, "Example Ltd")
	}

}
