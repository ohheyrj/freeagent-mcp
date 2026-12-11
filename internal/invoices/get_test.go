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

func TestGetInvoices(t *testing.T) {
	wantURL := freeagent.BaseURL + "/invoices/42"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != wantURL {
			return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK, `{"invoice":{"total_value":"125.00","invoice_items":[{"description":"Consulting","price":"125.00"}]}}`), nil
	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{})
	})

	output := testutil.CallToolOK(t, session, "get_invoice", map[string]any{"invoice_id": "42"})
	invoice, ok := output["invoice"].(map[string]any)
	if !ok {
		t.Fatalf("expected invoice object, got %T", output["invoice"])
	}
	if got := invoice["total_value"]; got != "125.00" {
		t.Errorf("total_value = %v (%T), want string %q", got, got, "125.00")
	}

	items, ok := invoice["invoice_items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("expected one line item, got %v", invoice["invoice_items"])
	}
	item, ok := items[0].(map[string]any)
	if !ok || item["description"] != "Consulting" || item["price"] != "125.00" {
		t.Errorf("expected Consulting line item with string price %q, got %#v", "125.00", items[0])
	}

}
