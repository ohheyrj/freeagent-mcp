package finalaccountsreports

import (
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
		{"list_final_accounts_reports", nil, "/final_accounts_reports?page=1&per_page=100", `{"final_accounts_reports":[{"period_ends_on":"2026-03-31","filing_status":"unfiled"}]}`, "final_accounts_reports", "filing_status", "unfiled"},
		{"get_final_accounts_report", map[string]any{"period_ends_on": "2026-03-31"}, "/final_accounts_reports/2026-03-31", `{"final_accounts_report":{"period_ends_on":"2026-03-31","filing_status":"unfiled"}}`, "final_accounts_report", "filing_status", "unfiled"},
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
	testutil.CallToolError(t, session, "list_final_accounts_reports", nil, "api error 403")
	testutil.CallToolError(t, session, "get_final_accounts_report", map[string]any{"period_ends_on": "2026-03-31"}, "api error 403")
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
		{"get_final_accounts_report", map[string]any{"period_ends_on": ""}, "period_ends_on is required"},
		{"get_final_accounts_report", map[string]any{"period_ends_on": "42"}, "period_ends_on must be a valid date"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
