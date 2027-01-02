package salestax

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
		{"list_sales_tax_rates", map[string]any{"country": "Czech Republic", "date": "2026-01-31"}, "/ec_moss/sales_tax_rates?country=Czech+Republic&date=2026-01-31", `{"sales_tax_rates":[{"percentage":"21.0","band":"Standard"}]}`, "sales_tax_rates", "percentage", json.Number("21.0")},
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
	testutil.CallToolError(t, session, "list_sales_tax_rates", map[string]any{"country": "Czech Republic", "date": "2026-01-31"}, "api error 403")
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
		{"list_sales_tax_rates", map[string]any{"country": " ", "date": "2026-01-31"}, "country is required"},
		{"list_sales_tax_rates", map[string]any{"country": "Austria", "date": "31/01/2026"}, "date must be a valid date"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
