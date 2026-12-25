package bills

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

func registerReads(s *mcp.Server, c *freeagent.Client, mu *sync.Mutex) { Register(s, c, mu, Options{}) }

func TestListBills(t *testing.T) {
	query := url.Values{"page": {"1"}, "per_page": {"100"}, "contact": {freeagent.DefaultBaseURL + "/contacts/7"}, "project": {freeagent.DefaultBaseURL + "/projects/9"}, "nested_bill_items": {"true"}, "from_date": {"2026-01-01"}, "to_date": {"2026-01-31"}, "updated_since": {"2026-01-02T00:00:00Z"}, "view": {"open"}}
	for _, tc := range []struct {
		name, query string
		args        map[string]any
	}{
		{"default", "page=1&per_page=100", nil},
		{"filtered", query.Encode(), map[string]any{"project_id": "9", "contact_id": "7", "nested_bill_items": true, "view": "open", "from_date": "2026-01-01", "to_date": "2026-01-31", "updated_since": "2026-01-02T00:00:00Z"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, "/bills?"+tc.query, `{"bills":[{"reference":"SUP-1","bill_items":[{"description":"Parts"}]}]}`)
			bill := testutil.SingleRow(t, testutil.CallToolOK(t, session, "list_bills", tc.args), "bills")
			if bill["reference"] != "SUP-1" || testutil.SingleRow(t, bill, "bill_items")["description"] != "Parts" {
				t.Fatalf("unexpected bill: %v", bill)
			}
		})
	}
}

func TestGetBill(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/bills/42", `{"bill":{"reference":"SUP-1"}}`)
	out := testutil.CallToolOK(t, session, "get_bill", map[string]string{"bill_id": "42"})
	bill, ok := out["bill"].(map[string]any)
	if !ok || bill["reference"] != "SUP-1" {
		t.Fatalf("unexpected result: %v", out)
	}
}

func TestDeleteBill(t *testing.T) {
	rt := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodDelete || r.URL.String() != freeagent.DefaultBaseURL+"/bills/42" {
			return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusNoContent, ""), nil
	})
	session := testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Delete: true}) })
	out := testutil.CallToolOK(t, session, "delete_bill", map[string]string{"bill_id": "42"})
	if out["deleted"] != true || out["bill_id"] != "42" {
		t.Fatalf("unexpected result: %v", out)
	}
}

func TestBillInputErrors(t *testing.T) {
	rt := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached %s", r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	session := testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Delete: true}) })
	for _, tc := range []struct{ field, value, want string }{
		{"view", "draft", "invalid bill view"}, {"project_id", "0", "project_id must be"}, {"contact_id", "abc", "contact_id must be"}, {"updated_since", "yesterday", "updated_since must be"}, {"from_date", "2026-02-30", "from_date must be"},
	} {
		testutil.CallToolError(t, session, "list_bills", map[string]string{tc.field: tc.value}, tc.want)
	}
	for _, tool := range []string{"get_bill", "delete_bill"} {
		testutil.CallToolError(t, session, tool, map[string]string{"bill_id": "SUP-1"}, "bill_id must be a positive numeric ID")
	}
}

func TestBillAPIErrors(t *testing.T) {
	rt := testutil.RoundTripFunc(func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	session := testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Delete: true}) })
	testutil.CallToolError(t, session, "list_bills", nil, "api error 403")
	for _, tool := range []string{"get_bill", "delete_bill"} {
		testutil.CallToolError(t, session, tool, map[string]string{"bill_id": "42"}, "api error 403")
	}
}
