package salestaxperiods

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
		{"list_sales_tax_periods", nil, "/sales_tax_periods?page=1&per_page=100", `{"sales_tax_periods":[{"sales_tax_name":"GST","sales_tax_rate_1":"10.0"}]}`, "sales_tax_periods", "sales_tax_rate_1", "10.0"},
		{"get_sales_tax_period", map[string]any{"sales_tax_period_id": "42"}, "/sales_tax_periods/42", `{"sales_tax_period":{"sales_tax_name":"GST","sales_tax_rate_1":"10.0"}}`, "sales_tax_period", "sales_tax_rate_1", "10.0"},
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
	testutil.CallToolError(t, session, "list_sales_tax_periods", nil, "api error 403")
	testutil.CallToolError(t, session, "get_sales_tax_period", map[string]any{"sales_tax_period_id": "42"}, "api error 403")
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
		{"get_sales_tax_period", map[string]any{"sales_tax_period_id": "0"}, "sales_tax_period_id must be a positive numeric ID"},
		{"get_sales_tax_period", map[string]any{"sales_tax_period_id": "https://api.freeagent.com/v2/x/42"}, "sales_tax_period_id must be a positive numeric ID"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
