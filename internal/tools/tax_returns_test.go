package tools

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestTaxReturnTools(t *testing.T) {
	const period = "2024-04-05"
	for _, tc := range []struct {
		resource string
		path     string
	}{
		{"vat_return", "/vat_returns"},
		{"corporation_tax_return", "/corporation_tax_returns"},
		{"self_assessment_return", "/users/42/self_assessment_returns"},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			plural := tc.resource + "s"
			item := fmt.Sprintf(`{"period_ends_on":%q,"filing_status":"filed"}`, period)
			for _, op := range []struct {
				name, path, key, body string
				args                  map[string]any
			}{
				{"list_" + plural, tc.path, plural, fmt.Sprintf(`{%q:[%s]}`, plural, item), nil},
				{"get_" + tc.resource, tc.path + "/" + period, tc.resource, fmt.Sprintf(`{%q:%s}`, tc.resource, item), map[string]any{"period_ends_on": period}},
			} {
				t.Run(op.name, func(t *testing.T) {
					type response struct{ path, body string }
					var responses []response
					if tc.resource == "self_assessment_return" {
						responses = append(responses, response{"/users/me", fmt.Sprintf(`{"user":{"url":%q}}`, freeagent.BaseURL+"/users/42")})
					}
					responses = append(responses, response{op.path, op.body})
					var requests atomic.Int32
					session := newTaxTestSession(t, func(r *http.Request) (*http.Response, error) {
						i := int(requests.Add(1)) - 1
						if i >= len(responses) {
							return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
						}
						endpoint := *r.URL
						endpoint.RawQuery = ""
						want := freeagent.BaseURL + responses[i].path
						if r.Method != http.MethodGet || endpoint.String() != want {
							return nil, fmt.Errorf("expected GET %s, got %s %s", want, r.Method, r.URL)
						}
						return testutil.JSONResponse(http.StatusOK, responses[i].body), nil
					})

					output := testutil.CallToolOK(t, session, op.name, op.args)
					value := output[op.key]
					if op.key == plural {
						items, ok := value.([]any)
						if !ok || len(items) != 1 {
							t.Fatalf("expected one return under %q, got %#v", op.key, value)
						}
						value = items[0]
					}
					got, ok := value.(map[string]any)
					if !ok || got["period_ends_on"] != period || got["filing_status"] != "filed" {
						t.Errorf("expected filed return for %s under %q, got %#v", period, op.key, value)
					}
					if n := int(requests.Load()); n != len(responses) {
						t.Errorf("expected %d requests, got %d", len(responses), n)
					}
				})
			}
		})
	}
}

func TestTaxReturnToolsRejectInvalidPeriod(t *testing.T) {
	for _, name := range []string{"get_vat_return", "get_corporation_tax_return", "get_self_assessment_return"} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			session := newTaxTestSession(t, func(r *http.Request) (*http.Response, error) {
				requests.Add(1)
				return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
			})
			testutil.CallToolError(t, session, name, map[string]any{"period_ends_on": ""}, "period_ends_on is required")
			testutil.CallToolError(t, session, name, map[string]any{"period_ends_on": "2024-02-30"}, "period_ends_on must be a valid date in YYYY-MM-DD format")
			if n := requests.Load(); n != 0 {
				t.Errorf("expected no requests for invalid period-end dates, got %d", n)
			}
		})
	}
}

func newTaxTestSession(t *testing.T, transport testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	return testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, client, Permissions{})
	})
}
