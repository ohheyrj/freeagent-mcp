package vatreturns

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
		{"SetPaymentStatus", Options{SetPaymentStatus: true}, map[string]bool{"set_vat_return_payment_status": true}},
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

func TestSetPaymentStatus(t *testing.T) {
	for _, status := range []string{"mark_as_paid", "mark_as_unpaid"} {
		t.Run(status, func(t *testing.T) {
			args := map[string]any{"period_ends_on": "2026-03-31", "payment_date": "2026-05-07", "status": status}
			want := "PUT /vat_returns/2026-03-31/payments/2026-05-07/" + status
			out := testutil.CallToolOK(t, writeSession(t, Options{SetPaymentStatus: true}, http.StatusOK, `{"vat_return":{"period_ends_on":"2026-03-31"}}`, want), "set_vat_return_payment_status", args)
			if result, ok := out["vat_return"].(map[string]any); !ok || result["period_ends_on"] != "2026-03-31" {
				t.Errorf("unexpected result: %v", out)
			}
			testutil.CallToolError(t, writeSession(t, Options{SetPaymentStatus: true}, http.StatusForbidden, `{}`, want), "set_vat_return_payment_status", args, "api error 403")
		})
	}
}

func TestSetPaymentStatusRejectsInvalidInput(t *testing.T) {
	session := writeSession(t, Options{SetPaymentStatus: true}, 0, "")
	for _, tc := range []struct{ field, value, want string }{
		{"period_ends_on", "2026-02-30", "period_ends_on"},
		{"payment_date", "", "payment_date"},
		{"status", "mark_as_filed", "invalid payment status"},
	} {
		args := map[string]any{"period_ends_on": "2026-03-31", "payment_date": "2026-05-07", "status": "mark_as_paid"}
		args[tc.field] = tc.value
		testutil.CallToolError(t, session, "set_vat_return_payment_status", args, tc.want)
	}
}
