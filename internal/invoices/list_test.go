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

func TestListInvoicesFiltersByView(t *testing.T) {
	const reference = "INV-042"
	wantURL := freeagent.BaseURL + "/invoices"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		endpoint := *r.URL
		endpoint.RawQuery = ""
		if r.Method != http.MethodGet || endpoint.String() != wantURL || r.URL.Query().Get("view") != "overdue" {
			return nil, fmt.Errorf("expected GET %s with view=overdue, got %s %s", wantURL, r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"invoices":[{"reference":%q,"status":"Overdue"}]}`, reference)), nil
	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{})
	})

	output := testutil.CallToolOK(t, session, "list_invoices", map[string]any{"view": "overdue"})
	invoices, ok := output["invoices"].([]any)
	if !ok || len(invoices) != 1 {
		t.Fatalf("expected one invoice, got %v", output["invoices"])
	}
	invoice, ok := invoices[0].(map[string]any)
	if !ok || invoice["reference"] != reference || invoice["status"] != "Overdue" {
		t.Errorf("expected overdue invoice %s, got %v", reference, invoices[0])
	}
}
