package invoices

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

func draftSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Create: true}) })
}

func draftArgs() map[string]any {
	return map[string]any{"contact_id": "42", "dated_on": "2026-01-01", "payment_terms_in_days": 0, "invoice_items": []map[string]string{{"description": "Support", "price": "100.00"}}}
}

func TestCreateInvoice(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	lookups := 0
	session := draftSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet && r.URL.String() == base+"/categories" {
			lookups++
			return testutil.JSONResponse(200, `{"income_categories":[{"nominal_code":"001","url":"/categories/99"}]}`), nil
		}
		if r.Method != http.MethodPost || r.URL.String() != base+"/invoices" {
			return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		var body struct{ Invoice map[string]any }
		d := json.NewDecoder(r.Body)
		d.UseNumber()
		if err := d.Decode(&body); err != nil {
			return nil, err
		}
		inv := body.Invoice
		for k, want := range map[string]any{"contact": base + "/contacts/42", "dated_on": "2026-01-01", "payment_terms_in_days": json.Number("0"), "send_new_invoice_emails": false, "send_reminder_emails": false, "send_thank_you_emails": false, "bank_account": base + "/bank_accounts/2", "exchange_rate": json.Number("1.123456789012345678"), "discount_percent": json.Number("5.5")} {
			if inv[k] != want {
				t.Errorf("%s = %v, want %v", k, inv[k], want)
			}
		}
		methods, ok := inv["payment_methods"].(map[string]any)
		if !ok || methods["stripe"] != false {
			t.Error("explicit payment method false was lost")
		}
		lines, ok := inv["invoice_items"].([]any)
		if !ok || len(lines) != 2 {
			return nil, fmt.Errorf("unexpected lines: %v", lines)
		}
		line := lines[0].(map[string]any)
		if line["category"] != "/categories/99" || line["quantity"] != "1" || line["price"] != "10.00" || line["sales_tax_rate"] != json.Number("20") || line["position"] != json.Number("1") {
			t.Errorf("unexpected invoice line: %v", line)
		}
		return testutil.JSONResponse(201, `{"invoice":{"url":"/invoices/73","status":"Draft","reference":"INV-73"}}`), nil
	})
	args := draftArgs()
	args["bank_account_id"] = "2"
	args["exchange_rate"] = "1.123456789012345678"
	args["discount_percent"] = "5.5"
	args["payment_methods"] = map[string]bool{"stripe": false}
	args["invoice_items"] = []map[string]any{
		{"description": "Support", "price": "10.00", "category_code": "001", "sales_tax_rate": "20", "position": 1},
		{"description": "Materials", "quantity": "2.5", "price": "2.00", "category_code": "001"},
	}
	result := testutil.CallToolOK(t, session, "create_invoice", args)
	inv, ok := result["invoice"].(map[string]any)
	if !ok || inv["status"] != "Draft" || inv["reference"] != "INV-73" || lookups != 1 {
		t.Fatalf("unexpected invoice or lookup count: %v, %d", result, lookups)
	}
}

func TestCreateInvoiceProjectBilling(t *testing.T) {
	session := draftSession(t, func(r *http.Request) (*http.Response, error) {
		var body struct{ Invoice map[string]any }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		for key, want := range map[string]string{"project": freeagent.DefaultBaseURL + "/projects/7", "include_timeslips": "billed_grouped_by_timeslip_task", "include_expenses": "billed_grouped_by_expense", "include_estimates": "billed_grouped_by_single_estimate"} {
			if body.Invoice[key] != want {
				t.Errorf("%s = %v, want %s", key, body.Invoice[key], want)
			}
		}
		resp := testutil.JSONResponse(http.StatusCreated, "")
		resp.Header.Set("Location", freeagent.DefaultBaseURL+"/invoices/74")
		return resp, nil
	})
	args := draftArgs()
	delete(args, "invoice_items")
	args["project_id"] = "7"
	args["include_timeslips"] = "billed_grouped_by_timeslip_task"
	args["include_expenses"] = "billed_grouped_by_expense"
	args["include_estimates"] = "billed_grouped_by_single_estimate"
	out := testutil.CallToolOK(t, session, "create_invoice", args)
	inv, ok := out["invoice"].(map[string]any)
	if !ok || inv["url"] != freeagent.DefaultBaseURL+"/invoices/74" {
		t.Fatalf("missing Location URL: %v", out)
	}
}

func TestCreateInvoiceInvalidInput(t *testing.T) {
	session := draftSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached %s", r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	for _, tc := range []struct {
		field string
		value any
		want  string
	}{
		{"contact_id", "0", "contact_id must be"}, {"project_id", "0", "project_id must be"}, {"property_id", "0", "property_id must be"}, {"bank_account_id", "0", "bank_account_id must be"},
		{"dated_on", "2026-02-29", "dated_on must be"}, {"due_on", "bad", "due_on must be"}, {"payment_terms_in_days", -1, "payment terms"},
		{"exchange_rate", "1e3", "exchange_rate must be"}, {"discount_percent", "5%", "discount_percent must be"},
		{"invoice_items", []any{}, "supply invoice_items"}, {"include_timeslips", "billed_grouped_by_timeslip", "project_id is required"},
	} {
		args := draftArgs()
		args[tc.field] = tc.value
		testutil.CallToolError(t, session, "create_invoice", args, tc.want)
	}
	for _, field := range []string{"include_timeslips", "include_expenses", "include_estimates"} {
		args := draftArgs()
		args["project_id"] = "7"
		args[field] = "invalid"
		testutil.CallToolError(t, session, "create_invoice", args, "invalid "+field)
	}
	for _, tc := range []struct{ field, value, want string }{
		{"quantity", "one", "quantity must be"}, {"price", "10 GBP", "price must be"}, {"stock_item_id", "-1", "stock_item_id must be"}, {"project_id", "bad", "project_id must be"}, {"sales_tax_rate", "20%", "sales_tax_rate must be"}, {"second_sales_tax_rate", "tax", "second_sales_tax_rate must be"}, {"description", " ", "description is required"}, {"item_type", "Stock", "stock_item is required"}, {"price", "", "price is required"},
	} {
		args := draftArgs()
		args["invoice_items"].([]map[string]string)[0][tc.field] = tc.value
		testutil.CallToolError(t, session, "create_invoice", args, tc.want)
	}
}

func TestInvoiceCreationErrors(t *testing.T) {
	session := draftSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet {
			return testutil.JSONResponse(200, `{"income_categories":[]}`), nil
		}
		return testutil.JSONResponse(403, `{"error":"Forbidden"}`), nil
	})
	args := draftArgs()
	testutil.CallToolError(t, session, "create_invoice", args, "api error 403")
	args["invoice_items"].([]map[string]string)[0]["category_code"] = "999"
	testutil.CallToolError(t, session, "create_invoice", args, "no category URL found")
}
