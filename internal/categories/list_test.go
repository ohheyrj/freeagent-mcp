package categories

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"

	"freeagent-mcp/internal/testutil"
)

func TestListCategoriesIncludesSubAccounts(t *testing.T) {
	const nominalCode = "001-1"
	wantURL := freeagent.BaseURL + "/categories?sub_accounts=true"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != wantURL {
			return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"admin_expenses_categories":[{"nominal_code":%q,"description":"Office supplies"}],"cost_of_sales_categories":[],"income_categories":[],"general_categories":[]}`, nominalCode)), nil
	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{})
	})

	output := testutil.CallToolOK(t, session, "list_categories", map[string]any{"include_sub_accounts": true})
	groups, ok := output["categories"].(map[string]any)
	if !ok {
		t.Fatalf("expected categories object, got %v", output["categories"])
	}
	expenses, ok := groups["admin_expenses_categories"].([]any)
	if !ok || len(expenses) != 1 {
		t.Fatalf("expected one admin expense category, got %v", groups["admin_expenses_categories"])
	}
	category, ok := expenses[0].(map[string]any)
	if !ok || category["nominal_code"] != nominalCode || category["description"] != "Office supplies" {
		t.Errorf("expected office supplies category with code %q, got %v", nominalCode, expenses[0])
	}
}
