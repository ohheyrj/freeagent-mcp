package transactions

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func testSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{})
	})
}

func TestReads(t *testing.T) {
	for _, tc := range []struct {
		tool       string
		args       map[string]any
		path, body string
		key, field string
		want       any
	}{
		{"list_accounting_transactions", nil, "/accounting/transactions?page=1&per_page=100", `{"transactions":[{"dated_on":"2026-01-31","nominal_code":"750-1","debit_value":"-42.50"}]}`, "accounting_transactions", "debit_value", json.Number("-42.50")},
		{"list_accounting_transactions", map[string]any{"from_date": "2026-01-01", "to_date": "2026-01-31", "nominal_code": "750-1"}, "/accounting/transactions?from_date=2026-01-01&nominal_code=750-1&page=1&per_page=100&to_date=2026-01-31", `{"transactions":[{"dated_on":"2026-01-31","nominal_code":"750-1","debit_value":"-42.50"}]}`, "accounting_transactions", "nominal_code", "750-1"},
		{"get_accounting_transaction", map[string]any{"accounting_transaction_id": "42"}, "/accounting/transactions/42", `{"transaction":{"dated_on":"2026-01-31","nominal_code":"750-1","debit_value":"-42.50"}}`, "accounting_transaction", "debit_value", json.Number("-42.50")},
	} {
		t.Run(tc.tool+tc.path, func(t *testing.T) {
			session := testutil.NewGETSession(t, Register, tc.path, tc.body)
			out := testutil.CallToolOK(t, session, tc.tool, tc.args)
			row, ok := out[tc.key].(map[string]any)
			if !ok {
				row = testutil.SingleRow(t, out, tc.key)
			}
			if row[tc.field] != tc.want {
				t.Errorf("%s = %#v, want %#v", tc.field, row[tc.field], tc.want)
			}
		})
	}
}

func TestAPIErrors(t *testing.T) {
	session := testSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{}`), nil
	})
	testutil.CallToolError(t, session, "list_accounting_transactions", nil, "api error 403")
	testutil.CallToolError(t, session, "get_accounting_transaction", map[string]any{"accounting_transaction_id": "42"}, "api error 403")
}

func TestInvalidInputs(t *testing.T) {
	session := testSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached FreeAgent: %s %s", r.Method, r.URL)
		return testutil.JSONResponse(http.StatusOK, `{}`), nil
	})
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"get_accounting_transaction", map[string]any{"accounting_transaction_id": "0"}, "accounting_transaction_id must be a positive numeric ID"},
		{"get_accounting_transaction", map[string]any{"accounting_transaction_id": "https://api.freeagent.com/v2/x/42"}, "accounting_transaction_id must be a positive numeric ID"},
		{"list_accounting_transactions", map[string]any{"from_date": "2026-02-30"}, "from_date must be a valid date"},
		{"list_accounting_transactions", map[string]any{"from_date": "2026-02-01", "to_date": "2026-01-01"}, "from_date must be on or before to_date"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
