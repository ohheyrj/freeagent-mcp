package invoices

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func writeSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Update: true, Duplicate: true, SetStatus: true, ConvertToCreditNote: true})
	})
}

// exchange is one expected request, with its exact JSON body, and the reply to it.
type exchange struct{ request, body, reply string }

// scriptedSession requires the exchanges to happen in order, with none left over.
func scriptedSession(t *testing.T, script ...exchange) *mcp.ClientSession {
	t.Helper()
	t.Cleanup(func() {
		if len(script) != 0 {
			t.Errorf("requests not made: %v", script)
		}
	})
	return writeSession(t, func(r *http.Request) (*http.Response, error) {
		var body []byte
		if r.Body != nil {
			var err error
			if body, err = io.ReadAll(r.Body); err != nil {
				return nil, err
			}
		}
		got := r.Method + " " + strings.TrimPrefix(r.URL.String(), freeagent.DefaultBaseURL)
		if len(script) == 0 || got != script[0].request || strings.TrimSpace(string(body)) != script[0].body {
			return nil, fmt.Errorf("unexpected request %s %s", got, body)
		}
		reply := script[0].reply
		script = script[1:]
		return testutil.JSONResponse(http.StatusOK, reply), nil
	})
}

func TestUpdateInvoice(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	const categories = `{"income_categories":[{"nominal_code":"001","url":"/categories/99"}]}`
	for _, tc := range []struct {
		name   string
		args   map[string]any
		lookup bool
		want   string
	}{
		{"explicit zero values", map[string]any{"comments": "", "payment_terms_in_days": 0, "omit_header": false, "discount_percent": "0", "payment_methods": map[string]bool{"stripe": false}},
			false, `{"comments":"","payment_terms_in_days":0,"payment_methods":{"stripe":false},"discount_percent":0,"omit_header":false}`},
		{"references", map[string]any{"contact_id": "1", "project_id": "2", "property_id": "3", "bank_account_id": "4", "exchange_rate": "1.123456789012345678", "include_timeslips": "billed_grouped_by_timeslip", "include_expenses": "billed_grouped_by_expense", "include_estimates": "billed_grouped_by_estimate"},
			false, `{"contact":"` + base + `/contacts/1","project":"` + base + `/projects/2","property":"` + base + `/properties/3","include_timeslips":"billed_grouped_by_timeslip","include_expenses":"billed_grouped_by_expense","include_estimates":"billed_grouped_by_estimate","bank_account":"` + base + `/bank_accounts/4","exchange_rate":1.123456789012345678}`},
		{"other fields", map[string]any{"dated_on": "2026-01-01", "due_on": "2026-01-31", "currency": "EUR", "client_contact_name": "A", "po_reference": "B", "reference": "C", "payment_terms": "D", "cis_rate": "E", "ec_status": "UK/Non-EC", "place_of_supply": "F", "show_project_name": true, "always_show_bic_and_iban": false},
			false, `{"dated_on":"2026-01-01","due_on":"2026-01-31","currency":"EUR","client_contact_name":"A","po_reference":"B","reference":"C","payment_terms":"D","cis_rate":"E","ec_status":"UK/Non-EC","place_of_supply":"F","show_project_name":true,"always_show_bic_and_iban":false}`},
		{"line changes", map[string]any{"invoice_items": []map[string]any{
			{"invoice_item_id": "5", "price": "0", "position": 0, "category_code": "001", "sales_tax_rate": "0"},
			{"invoice_item_id": "6", "delete": true},
			{"description": "New", "price": "10.00", "category_code": "001", "project_id": "2"},
			{"description": "Note", "item_type": "Comment"},
			{"description": "Part", "item_type": "Stock", "quantity": "2.5", "price": "1.10", "stock_item_id": "8", "second_sales_tax_rate": "5.5", "sales_tax_status": "TAXABLE"},
		}}, true, `{"invoice_items":[{"id":5,"position":0,"price":"0","sales_tax_rate":0,"category":"/categories/99"},{"id":6,"_destroy":1},{"description":"New","quantity":"1","price":"10.00","category":"/categories/99","project":"` + base + `/projects/2"},{"description":"Note","item_type":"Comment"},{"description":"Part","item_type":"Stock","quantity":"2.5","price":"1.10","second_sales_tax_rate":5.5,"sales_tax_status":"TAXABLE","stock_item":"` + base + `/stock_items/8"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := []exchange{{"PUT /invoices/42", `{"invoice":` + tc.want + `}`, `{}`}}
			if tc.lookup {
				script = append([]exchange{{"GET /categories", "", categories}}, script...)
			}
			tc.args["invoice_id"] = "42"
			out := testutil.CallToolOK(t, scriptedSession(t, script...), "update_invoice", tc.args)
			if out["updated"] != true || out["invoice_id"] != "42" {
				t.Errorf("unexpected result: %v", out)
			}
		})
	}
}

func TestDuplicateInvoice(t *testing.T) {
	session := scriptedSession(t, exchange{"POST /invoices/42/duplicate", "", `{"invoice":{"url":"/invoices/43","status":"Draft"}}`})
	out := testutil.CallToolOK(t, session, "duplicate_invoice", map[string]string{"invoice_id": "42"})
	if inv, ok := out["invoice"].(map[string]any); !ok || inv["url"] != "/invoices/43" {
		t.Errorf("unexpected result: %v", out)
	}
}

func TestConvertInvoiceToCreditNote(t *testing.T) {
	session := scriptedSession(t, exchange{"PUT /invoices/42/transitions/convert_to_credit_note", "", `{"credit_note":{"url":"/credit_notes/9"}}`})
	out := testutil.CallToolOK(t, session, "convert_invoice_to_credit_note", map[string]string{"invoice_id": "42"})
	if note, ok := out["credit_note"].(map[string]any); !ok || note["url"] != "/credit_notes/9" {
		t.Errorf("unexpected result: %v", out)
	}
}

func TestSetInvoiceStatus(t *testing.T) {
	for _, status := range []string{"mark_as_sent", "mark_as_draft", "mark_as_cancelled"} {
		script := []exchange{{"PUT /invoices/42/transitions/" + status, "", ""}}
		if status == "mark_as_sent" {
			script = append([]exchange{{"GET /invoices/42", "", `{"invoice":{"url":"/invoices/42"}}`}}, script...)
		}
		out := testutil.CallToolOK(t, scriptedSession(t, script...), "set_invoice_status", map[string]string{"invoice_id": "42", "status": status})
		if out["updated"] != true || out["invoice_id"] != "42" || out["status"] != status {
			t.Errorf("unexpected result: %v", out)
		}
	}
}

// Marking as sent must stop before the transition if FreeAgent could email the customer.
func TestSetInvoiceStatusRefusesAutomaticEmails(t *testing.T) {
	for _, flag := range []string{"send_new_invoice_emails", "send_reminder_emails", "send_thank_you_emails"} {
		session := scriptedSession(t, exchange{"GET /invoices/42", "", `{"invoice":{"url":"/invoices/42","` + flag + `":true}}`})
		testutil.CallToolError(t, session, "set_invoice_status", map[string]string{"invoice_id": "42", "status": "mark_as_sent"}, "automatic emails are enabled")
	}
}

func TestInvalidInvoiceWrites(t *testing.T) {
	session := scriptedSession(t)
	line := func(fields map[string]any) map[string]any {
		return map[string]any{"invoice_items": []any{fields}}
	}
	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"invoice_id": "INV-1", "comments": "x"}, "invoice_id must be"},
		{map[string]any{}, "at least one invoice field"},
		{map[string]any{"invoice_items": []any{}}, "at least one invoice field"},
		{map[string]any{"contact_id": ""}, "contact_id must be"},
		{map[string]any{"project_id": "0"}, "project_id must be"},
		{map[string]any{"property_id": "0"}, "property_id must be"},
		{map[string]any{"bank_account_id": "0"}, "bank_account_id must be"},
		{map[string]any{"dated_on": "2026-02-30"}, "dated_on"},
		{map[string]any{"payment_terms_in_days": -1}, "payment terms"},
		{map[string]any{"discount_percent": "5%"}, "discount_percent must be"},
		{map[string]any{"exchange_rate": ""}, "exchange_rate must be"},
		{map[string]any{"include_timeslips": "all"}, "invalid include_timeslips"},
		{map[string]any{"include_expenses": ""}, "must not be empty"},
		{map[string]any{"send_reminder_emails": true}, "send_reminder_emails"},
		{line(map[string]any{"delete": true}), "invoice_item_id is required"},
		{line(map[string]any{"invoice_item_id": "5", "delete": true, "category_code": "001"}), "cannot edit and delete"},
		{line(map[string]any{"invoice_item_id": "0"}), "invoice_item_id must be"},
		{line(map[string]any{"invoice_item_id": "18446744073709551615"}), "too large"},
		{line(map[string]any{"invoice_item_id": "5", "category_code": " "}), "category_code must not be empty"},
		{line(map[string]any{"invoice_item_id": "5", "price": "1e3"}), "price must be"},
		{line(map[string]any{"invoice_item_id": "5", "quantity": ""}), "quantity must be"},
		{line(map[string]any{"invoice_item_id": "5", "stock_item_id": "x"}), "stock_item_id must be"},
		{line(map[string]any{"invoice_item_id": "5", "project_id": "x"}), "project_id must be"},
		{line(map[string]any{"invoice_item_id": "5", "sales_tax_rate": "20%"}), "sales_tax_rate must be"},
		{line(map[string]any{"price": "1"}), "description is required"},
		{line(map[string]any{"description": "New"}), "price is required"},
	} {
		if _, ok := tc.args["invoice_id"]; !ok {
			tc.args["invoice_id"] = "42"
		}
		testutil.CallToolError(t, session, "update_invoice", tc.args, tc.want)
	}
	for _, name := range []string{"duplicate_invoice", "convert_invoice_to_credit_note"} {
		testutil.CallToolError(t, session, name, map[string]string{"invoice_id": "0"}, "invoice_id must be")
	}
	testutil.CallToolError(t, session, "set_invoice_status", map[string]string{"invoice_id": "0", "status": "mark_as_sent"}, "invoice_id must be")
	for _, status := range []string{"mark_as_scheduled", "sent", "convert_to_credit_note", ""} {
		testutil.CallToolError(t, session, "set_invoice_status", map[string]string{"invoice_id": "42", "status": status}, "status must be")
	}
}

func TestInvoiceWriteErrors(t *testing.T) {
	session := writeSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for name, args := range map[string]map[string]string{
		"update_invoice":                 {"invoice_id": "42", "comments": "x"},
		"duplicate_invoice":              {"invoice_id": "42"},
		"set_invoice_status":             {"invoice_id": "42", "status": "mark_as_draft"},
		"convert_invoice_to_credit_note": {"invoice_id": "42"},
	} {
		testutil.CallToolError(t, session, name, args, "api error 403")
	}
	testutil.CallToolError(t, session, "set_invoice_status", map[string]string{"invoice_id": "42", "status": "mark_as_sent"}, "api error 403")
}

func TestInvoiceWriteRegistration(t *testing.T) {
	for name, tc := range map[string]struct {
		opts        Options
		destructive bool
	}{
		"update_invoice":                 {Options{Update: true}, true},
		"duplicate_invoice":              {Options{Duplicate: true}, false},
		"set_invoice_status":             {Options{SetStatus: true}, true},
		"convert_invoice_to_credit_note": {Options{ConvertToCreditNote: true}, true},
	} {
		session := testutil.NewSession(t, func(s *mcp.Server) {
			Register(s, testutil.NewClient(t, http.DefaultTransport), &sync.Mutex{}, tc.opts)
		})
		tools, err := session.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var writes []string
		for _, tool := range tools.Tools {
			if tool.Annotations.ReadOnlyHint {
				continue
			}
			writes = append(writes, tool.Name)
			if hint := tool.Annotations.DestructiveHint; hint == nil || *hint != tc.destructive {
				t.Errorf("%s: unexpected destructive hint", tool.Name)
			}
		}
		if len(writes) != 1 || writes[0] != name {
			t.Errorf("expected only %s, got %v", name, writes)
		}
	}
}
