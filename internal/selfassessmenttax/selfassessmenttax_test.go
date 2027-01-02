package selfassessmenttax

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// writeSession expects exactly the listed requests, each written as "METHOD path body".
func writeSession(t *testing.T, opts Options, status int, response string, want ...string) *mcp.ClientSession {
	t.Helper()
	next := 0
	t.Cleanup(func() {
		if next != len(want) {
			t.Errorf("sent %d requests, want %d", next, len(want))
		}
	})
	return testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, testutil.NewClient(t, testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
			var body []byte
			if r.Body != nil {
				var err error
				if body, err = io.ReadAll(r.Body); err != nil {
					return nil, err
				}
			}
			got := strings.TrimSpace(r.Method + " " + strings.TrimPrefix(r.URL.String(), freeagent.DefaultBaseURL) + " " + string(body))
			if next >= len(want) || got != want[next] {
				t.Errorf("unexpected request %d: %s", next+1, got)
				return nil, fmt.Errorf("unexpected request")
			}
			next++
			if r.URL.Path == "/v2/users/me" {
				return testutil.JSONResponse(http.StatusOK, `{"user":{"url":"/users/42"}}`), nil
			}
			return testutil.JSONResponse(status, response), nil
		})), &sync.Mutex{}, opts)
	})
}

func TestWriteToolsAreOptIn(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts Options
		want map[string]bool // write tool name to destructive hint
	}{
		{"none", Options{}, map[string]bool{}},
		{"SetPaymentStatus", Options{SetPaymentStatus: true}, map[string]bool{"set_self_assessment_payment_status": true}},
		{"SetMTDPaymentStatus", Options{SetMTDPaymentStatus: true}, map[string]bool{"set_mtd_income_tax_payment_status": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := writeSession(t, tc.opts, 0, "").ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, tool := range result.Tools {
				if a := tool.Annotations; a != nil && !a.ReadOnlyHint {
					got[tool.Name] = a.DestructiveHint == nil || *a.DestructiveHint
				}
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("write tools = %v, want %v", got, tc.want)
			}
		})
	}
}

var allWrites = Options{SetPaymentStatus: true, SetMTDPaymentStatus: true}

func TestCurrentUserTools(t *testing.T) {
	period := map[string]any{"period_ends_on": "2026-04-05"}
	paid := map[string]any{"period_ends_on": "2026-04-05", "payment_date": "2027-01-31", "status": "mark_as_paid"}
	unpaid := map[string]any{"period_ends_on": "2026-04-05", "payment_date": "2027-01-31", "status": "mark_as_unpaid"}
	const list, item = `{"income_tax_returns":[{"period_ends_on":"2026-04-05"}]}`, `{"income_tax_return":{"period_ends_on":"2026-04-05"}}`
	for _, tc := range []struct {
		tool     string
		args     map[string]any
		want     string
		response string
		key      string
	}{
		{"list_income_tax_returns", nil, "GET /users/42/income_tax?page=1&per_page=100", list, "income_tax_returns"},
		{"list_mtd_income_tax_returns", nil, "GET /users/42/income_tax/mtd?page=1&per_page=100", list, "mtd_income_tax_returns"},
		{"get_mtd_income_tax_return", period, "GET /users/42/income_tax/mtd/2026-04-05", item, "mtd_income_tax_return"},
		{"set_self_assessment_payment_status", paid, "PUT /users/42/self_assessment_returns/2026-04-05/payments/2027-01-31/mark_as_paid", `{"self_assessment_return":{"period_ends_on":"2026-04-05"}}`, "self_assessment_return"},
		{"set_self_assessment_payment_status", unpaid, "PUT /users/42/self_assessment_returns/2026-04-05/payments/2027-01-31/mark_as_unpaid", `{"self_assessment_return":{"period_ends_on":"2026-04-05"}}`, "self_assessment_return"},
		{"set_mtd_income_tax_payment_status", paid, "PUT /users/42/income_tax/mtd/2026-04-05/payments/2027-01-31/mark_as_paid", item, "mtd_income_tax_return"},
		{"set_mtd_income_tax_payment_status", unpaid, "PUT /users/42/income_tax/mtd/2026-04-05/payments/2027-01-31/mark_as_unpaid", item, "mtd_income_tax_return"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			out := testutil.CallToolOK(t, writeSession(t, allWrites, http.StatusOK, tc.response, "GET /users/me", tc.want), tc.tool, tc.args)
			value := out[tc.key]
			if rows, ok := value.([]any); ok && len(rows) == 1 {
				value = rows[0]
			}
			if got, ok := value.(map[string]any); !ok || got["period_ends_on"] != "2026-04-05" {
				t.Errorf("unexpected result: %v", out)
			}
			testutil.CallToolError(t, writeSession(t, allWrites, http.StatusForbidden, `{}`, "GET /users/me", tc.want), tc.tool, tc.args, "api error 403")
		})
	}
}

// Invalid input must be caught before even the current user lookup.
func TestInvalidInputSendsNoRequest(t *testing.T) {
	session := writeSession(t, allWrites, 0, "")
	testutil.CallToolError(t, session, "get_mtd_income_tax_return", map[string]any{"period_ends_on": "2026-02-30"}, "period_ends_on must be")
	for _, tool := range []string{"set_self_assessment_payment_status", "set_mtd_income_tax_payment_status"} {
		for _, tc := range []struct{ field, value, want string }{
			{"period_ends_on", "2026-02-30", "period_ends_on must be"},
			{"payment_date", "", "payment_date is required"},
			{"status", "mark_as_filed", "status must be"},
		} {
			args := map[string]any{"period_ends_on": "2026-04-05", "payment_date": "2027-01-31", "status": "mark_as_paid"}
			args[tc.field] = tc.value
			testutil.CallToolError(t, session, tool, args, tc.want)
		}
	}
}
