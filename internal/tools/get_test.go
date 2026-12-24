package tools

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func TestGetTools(t *testing.T) {
	for _, tc := range []struct {
		resource          string
		args              map[string]string
		path, body, field string
		want              any
	}{
		{"bank_account", map[string]string{"account_id": "42"}, "/bank_accounts/42", `{"bank_account":{"name":"Business","account_number":"12345678","sort_code":"112233","iban":"private"}}`, "name", "Business"},
		{"bank_transaction", map[string]string{"transaction_id": "42"}, "/bank_transactions/42", `{"bank_transaction":{"amount":"-42.50"}}`, "amount", "-42.50"},
		{"category", map[string]string{"nominal_code": "285-1"}, "/categories/285-1", `{"admin_expenses_categories":{"nominal_code":"285-1"}}`, "nominal_code", "285-1"},
		{"task", map[string]string{"task_id": "42"}, "/tasks/42", `{"task":{"name":"Design"}}`, "name", "Design"},
		{"timeslip", map[string]string{"timeslip_id": "42"}, "/timeslips/42", `{"timeslip":{"hours":"1.5"}}`, "hours", "1.5"},
		{"user", map[string]string{"user_id": "42"}, "/users/42", `{"user":{"first_name":"Sam"}}`, "first_name", "Sam"},
		{"mileage_settings", nil, "/expenses/mileage_settings", `{"mileage_settings":{"mileage_rates":[]}}`, "mileage_rates", []any{}},
	} {
		name := "get_" + tc.resource
		t.Run(name, func(t *testing.T) {
			transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.String() != freeagent.DefaultBaseURL+tc.path {
					return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				return testutil.JSONResponse(http.StatusOK, tc.body), nil
			})
			session := testutil.NewSession(t, func(server *mcp.Server) {
				Register(server, testutil.NewClient(t, transport), Permissions{})
			})
			output := testutil.CallToolOK(t, session, name, tc.args)
			row, ok := output[tc.resource].(map[string]any)
			if !ok || !reflect.DeepEqual(row[tc.field], tc.want) {
				t.Fatalf("unexpected %s result: %#v", name, output)
			}
			if tc.resource == "bank_account" {
				for _, field := range []string{"account_number", "sort_code", "iban"} {
					if _, found := row[field]; found {
						t.Errorf("unexpected banking field %s", field)
					}
				}
			}
		})
		t.Run(name+"/forbidden", func(t *testing.T) {
			transport := testutil.RoundTripFunc(func(*http.Request) (*http.Response, error) {
				return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
			})
			session := testutil.NewSession(t, func(server *mcp.Server) {
				Register(server, testutil.NewClient(t, transport), Permissions{})
			})
			testutil.CallToolError(t, session, name, tc.args, "api error 403")
		})
	}
}
