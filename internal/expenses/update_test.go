package expenses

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
			if r.URL.Path == "/v2/categories" {
				return testutil.JSONResponse(http.StatusOK, `{"admin_expenses_categories":[{"nominal_code":"001","url":"/categories/123"}]}`), nil
			}
			return testutil.JSONResponse(status, response), nil
		})), &sync.Mutex{}, opts)
	})
}

func TestUpdateExpenseIsOptIn(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts Options
		want map[string]bool // write tool name to destructive hint
	}{
		{"none", Options{}, map[string]bool{}},
		{"Update", Options{Update: true}, map[string]bool{"update_expense": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := writeSession(t, tc.opts, 0, "").ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, tool := range result.Tools {
				if a := tool.Annotations; a == nil || !a.ReadOnlyHint {
					got[tool.Name] = a == nil || a.DestructiveHint == nil || *a.DestructiveHint
				}
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("write tools = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUpdateExpense(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	for _, tc := range []struct {
		name string
		args map[string]any
		want []string
	}{
		{"explicit empty, false and zero values", map[string]any{
			"receipt_reference": "", "have_vat_receipt": false, "gross_value": "0", "reclaim_mileage": "0", "tracking_group_labels": []string{},
		}, []string{`PUT /expenses/42 {"expense":{"receipt_reference":"","gross_value":0,"reclaim_mileage":0,"have_vat_receipt":false,"tracking_group_labels":[]}}`}},
		{"category and receipt", map[string]any{
			"category_code": " 001 ", "attachment": map[string]any{"data": "YWJj", "file_name": "r.png", "content_type": "image/png"},
		}, []string{"GET /categories", `PUT /expenses/42 {"expense":{"category":"/categories/123","attachment":{"data":"YWJj","file_name":"r.png","content_type":"image/png"}}}`}},
		{"core fields", map[string]any{
			"user_id": "1", "dated_on": "2026-12-01", "description": "Train", "receipt_reference": "R1", "currency": "EUR",
			"gross_value": "-25.50", "native_gross_value": "-20.10", "project_id": "2", "property_id": "3",
			"recurring": "Weekly", "next_recurs_on": "2026-12-08", "recurring_end_date": "2027-01-01",
		}, []string{`PUT /expenses/42 {"expense":{"user":"` + base + `/users/1","dated_on":"2026-12-01","description":"Train","receipt_reference":"R1","currency":"EUR","gross_value":-25.50,"native_gross_value":-20.10,` +
			`"project":"` + base + `/projects/2","recurring":"Weekly","next_recurs_on":"2026-12-08","recurring_end_date":"2027-01-01","property":"` + base + `/properties/3"}}`}},
		{"tax, stock and rebilling", map[string]any{
			"sales_tax_rate": "20", "sales_tax_value": "4", "native_sales_tax_value": "5", "manual_sales_tax_amount": "6", "sales_tax_status": "TAXABLE",
			"second_sales_tax_rate": "7", "second_sales_tax_status": "EXEMPT", "ec_status": "EC Goods",
			"stock_item_id": "8", "stock_item_description": "Widget", "stock_altering_quantity": "9",
			"rebill_type": "markup", "rebill_factor": "1.5", "rebill_to_project_id": "10",
		}, []string{`PUT /expenses/42 {"expense":{"sales_tax_rate":20,"sales_tax_value":4,"native_sales_tax_value":5,"manual_sales_tax_amount":6,"sales_tax_status":"TAXABLE",` +
			`"second_sales_tax_rate":7,"second_sales_tax_status":"EXEMPT","ec_status":"EC Goods","stock_item":"` + base + `/stock_items/8","stock_item_description":"Widget","stock_altering_quantity":9,` +
			`"rebill_type":"markup","rebill_factor":1.5,"rebill_to_project":"` + base + `/projects/10"}}`}},
		{"mileage", map[string]any{
			"mileage": "12.5", "vehicle_type": "Car", "engine_type": "Petrol", "engine_size": "Up to 1400cc", "reclaim_mileage": "1",
			"initial_rate_mileage": "2", "reclaim_mileage_rate": "0.45", "rebill_mileage_rate": "0.5", "have_vat_receipt": true,
		}, []string{`PUT /expenses/42 {"expense":{"mileage":12.5,"vehicle_type":"Car","engine_type":"Petrol","engine_size":"Up to 1400cc","reclaim_mileage":1,` +
			`"initial_rate_mileage":2,"reclaim_mileage_rate":0.45,"rebill_mileage_rate":0.5,"have_vat_receipt":true}}`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.args["expense_id"] = "42"
			out := testutil.CallToolOK(t, writeSession(t, Options{Update: true}, http.StatusOK, `{}`, tc.want...), "update_expense", tc.args)
			if out["updated"] != true || out["expense_id"] != "42" {
				t.Errorf("unexpected result: %v", out)
			}
			testutil.CallToolError(t, writeSession(t, Options{Update: true}, http.StatusForbidden, `{}`, tc.want...), "update_expense", tc.args, "api error 403")
		})
	}
}

func TestUpdateExpenseRejectsInvalidInput(t *testing.T) {
	session := writeSession(t, Options{Update: true}, 0, "")
	for _, tc := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"no fields", map[string]any{}, "at least one expense field"},
		{"expense", map[string]any{"expense_id": "0", "currency": "GBP"}, "expense_id must be"},
		{"user", map[string]any{"user_id": ""}, "user_id must be"},
		{"category", map[string]any{"category_code": " "}, "category_code must not be blank"},
		{"description", map[string]any{"description": ""}, "description cannot be blank"},
		{"amount", map[string]any{"gross_value": "1e3"}, "gross_value must be"},
		{"date", map[string]any{"dated_on": "2026-02-30"}, "invalid dated_on"},
		{"reversed schedule", map[string]any{"next_recurs_on": "2027-02-01", "recurring_end_date": "2027-01-01"}, "on or before"},
		{"enum", map[string]any{"vehicle_type": "Van"}, "invalid vehicle_type"},
		{"base64", map[string]any{"attachment": map[string]any{"data": "!", "file_name": "r.png", "content_type": "image/png"}}, "valid base64"},
		{"receipt type", map[string]any{"attachment": map[string]any{"data": "YWJj", "file_name": "r.txt", "content_type": "text/plain"}}, "unsupported expense attachment"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.args["expense_id"] == nil {
				tc.args["expense_id"] = "42"
			}
			testutil.CallToolError(t, session, "update_expense", tc.args, tc.want)
		})
	}
	unknownCategory := writeSession(t, Options{Update: true}, 0, "", "GET /categories")
	testutil.CallToolError(t, unknownCategory, "update_expense", map[string]any{"expense_id": "42", "category_code": "999"}, "no category URL found")
}
