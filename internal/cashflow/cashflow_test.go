package cashflow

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
		{"get_cashflow", map[string]any{"from_date": "2026-01-01", "to_date": "2026-03-31"}, "/cashflow?from_date=2026-01-01&to_date=2026-03-31", `{"cashflow":{"from":"2026-01-01","to":"2026-03-31","incoming":{"total":"100.10","months":[]},"outgoing":{"total":"40.05","months":[]},"balance":"60.05"}}`, "cashflow", "balance", json.Number("60.05")},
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
	testutil.CallToolError(t, session, "get_cashflow", map[string]any{"from_date": "2026-01-01", "to_date": "2026-03-31"}, "api error 403")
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
		{"get_cashflow", map[string]any{"from_date": "", "to_date": "2026-03-31"}, "from_date"},
		{"get_cashflow", map[string]any{"from_date": "2026-01-01", "to_date": ""}, "to_date"},
		{"get_cashflow", map[string]any{"from_date": "2026-02-30", "to_date": "2026-03-31"}, "from_date must be a valid date"},
		{"get_cashflow", map[string]any{"from_date": "2026-04-01", "to_date": "2026-03-31"}, "from_date must be on or before to_date"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
