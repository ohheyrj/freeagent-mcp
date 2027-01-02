package creditnotes

import (
	"bytes"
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

func writeSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Create: true, Update: true, SetStatus: true, Delete: true})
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

func TestReadCreditNotes(t *testing.T) {
	session := scriptedSession(t,
		exchange{"GET /credit_notes?page=1&per_page=100&sort=-updated_at&updated_since=2026-12-01T09%3A00%3A00Z&view=last_3_months", "", `{"credit_notes":[{"url":"/credit_notes/42"}]}`},
		exchange{"GET /credit_notes/42", "", `{"credit_note":{"url":"/credit_notes/42","reference":"CN-1"}}`},
		exchange{"GET /credit_notes/42/pdf", "", `{"pdf":{"content":"JVBERg=="}}`},
	)
	out := testutil.CallToolOK(t, session, "list_credit_notes", map[string]string{"view": "last_3_months", "sort": "-updated_at", "updated_since": "2026-12-01T09:00:00Z"})
	if row := testutil.SingleRow(t, out, "credit_notes"); row["url"] != "/credit_notes/42" {
		t.Errorf("unexpected list: %v", out)
	}
	out = testutil.CallToolOK(t, session, "get_credit_note", map[string]string{"credit_note_id": "42"})
	if note, ok := out["credit_note"].(map[string]any); !ok || note["reference"] != "CN-1" {
		t.Errorf("unexpected credit note: %v", out)
	}
	pdf := testutil.CallToolResource(t, session, "get_credit_note_pdf", map[string]string{"credit_note_id": "42"})
	if pdf.URI != "freeagent://credit_notes/42/pdf" || pdf.MIMEType != "application/pdf" || !bytes.Equal(pdf.Blob, []byte("%PDF")) {
		t.Errorf("unexpected PDF: %#v", pdf)
	}
}

const categoryReply = `{"income_categories":[{"nominal_code":"001","url":"/categories/99"}]}`

func TestCreateCreditNote(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	for _, tc := range []struct {
		name   string
		args   map[string]any
		lookup bool
		want   string
	}{
		{"minimal", map[string]any{}, false, `{"contact":"` + base + `/contacts/7","dated_on":"2026-01-01","payment_terms_in_days":0}`},
		{"full", map[string]any{
			"project_id": "2", "property_id": "3", "bank_account_id": "4", "due_on": "2026-01-31", "currency": "EUR", "reference": "CN-1", "payment_terms": "A", "client_contact_name": "B", "po_reference": "C", "comments": "D",
			"omit_header": false, "show_project_name": true, "discount_percent": "0", "exchange_rate": "1.123456789012345678", "cis_rate": "E", "ec_status": "UK/Non-EC", "place_of_supply": "F",
			"credit_note_items": []map[string]any{
				{"description": "Service credit", "price": "-25.00", "category_code": "001", "sales_tax_rate": "0", "position": 0},
				{"description": "Part", "item_type": "Stock", "quantity": "2.5", "price": "-1.10", "stock_item_id": "8", "project_id": "2", "category_code": "001", "sales_tax_status": "TAXABLE", "second_sales_tax_rate": "5.5"},
				{"description": "Note", "item_type": "Comment"},
			},
		}, true, `{"contact":"` + base + `/contacts/7","project":"` + base + `/projects/2","property":"` + base + `/properties/3","reference":"CN-1","dated_on":"2026-01-01","due_on":"2026-01-31","currency":"EUR","credit_note_items":[{"position":0,"description":"Service credit","quantity":1,"price":-25.00,"sales_tax_rate":0,"category":"/categories/99"},{"description":"Part","item_type":"Stock","quantity":2.5,"price":-1.10,"second_sales_tax_rate":5.5,"sales_tax_status":"TAXABLE","stock_item":"` + base + `/stock_items/8","category":"/categories/99","project":"` + base + `/projects/2"},{"description":"Note","item_type":"Comment"}],"payment_terms_in_days":0,"payment_terms":"A","bank_account":"` + base + `/bank_accounts/4","client_contact_name":"B","po_reference":"C","comments":"D","omit_header":false,"show_project_name":true,"discount_percent":0,"exchange_rate":1.123456789012345678,"cis_rate":"E","ec_status":"UK/Non-EC","place_of_supply":"F"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := []exchange{{"POST /credit_notes", `{"credit_note":` + tc.want + `}`, `{"credit_note":{"url":"/credit_notes/42","status":"Draft"}}`}}
			if tc.lookup {
				script = append([]exchange{{"GET /categories", "", categoryReply}}, script...)
			}
			tc.args["contact_id"], tc.args["dated_on"], tc.args["payment_terms_in_days"] = "7", "2026-01-01", 0
			out := testutil.CallToolOK(t, scriptedSession(t, script...), "create_credit_note", tc.args)
			if note, ok := out["credit_note"].(map[string]any); !ok || note["url"] != "/credit_notes/42" {
				t.Errorf("unexpected result: %v", out)
			}
		})
	}
}

func TestUpdateCreditNote(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	for _, tc := range []struct {
		name   string
		args   map[string]any
		lookup bool
		want   string
	}{
		{"explicit zero values", map[string]any{"comments": "", "payment_terms_in_days": 0, "omit_header": false, "discount_percent": "0"}, false,
			`{"payment_terms_in_days":0,"comments":"","omit_header":false,"discount_percent":0}`},
		{"references", map[string]any{"contact_id": "1", "project_id": "2", "dated_on": "2026-01-01"}, false,
			`{"contact":"` + base + `/contacts/1","project":"` + base + `/projects/2","dated_on":"2026-01-01"}`},
		{"line changes", map[string]any{"credit_note_items": []map[string]any{
			{"credit_note_item_id": "5", "price": "0", "category_code": "001"},
			{"credit_note_item_id": "6", "delete": true},
			{"description": "New", "price": "-10.00", "category_code": "001"},
		}}, true, `{"credit_note_items":[{"id":5,"price":0,"category":"/categories/99"},{"id":6,"_destroy":1},{"description":"New","quantity":1,"price":-10.00,"category":"/categories/99"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := []exchange{{"PUT /credit_notes/42", `{"credit_note":` + tc.want + `}`, `{}`}}
			if tc.lookup {
				script = append([]exchange{{"GET /categories", "", categoryReply}}, script...)
			}
			tc.args["credit_note_id"] = "42"
			out := testutil.CallToolOK(t, scriptedSession(t, script...), "update_credit_note", tc.args)
			if out["updated"] != true || out["credit_note_id"] != "42" {
				t.Errorf("unexpected result: %v", out)
			}
		})
	}
}

func TestSetCreditNoteStatus(t *testing.T) {
	for _, status := range []string{"mark_as_sent", "mark_as_draft"} {
		session := scriptedSession(t, exchange{"PUT /credit_notes/42/transitions/" + status, "", ""})
		out := testutil.CallToolOK(t, session, "set_credit_note_status", map[string]string{"credit_note_id": "42", "status": status})
		if out["updated"] != true || out["credit_note_id"] != "42" || out["status"] != status {
			t.Errorf("unexpected result: %v", out)
		}
	}
}

func TestDeleteCreditNote(t *testing.T) {
	session := scriptedSession(t, exchange{"DELETE /credit_notes/42", "", ""})
	out := testutil.CallToolOK(t, session, "delete_credit_note", map[string]string{"credit_note_id": "42"})
	if out["deleted"] != true || out["credit_note_id"] != "42" {
		t.Errorf("unexpected result: %v", out)
	}
}

func TestInvalidCreditNoteInput(t *testing.T) {
	session := scriptedSession(t)
	type invalid struct {
		args map[string]any
		want string
	}
	line := func(fields map[string]any) map[string]any {
		return map[string]any{"credit_note_items": []any{fields}}
	}
	shared := []invalid{
		{map[string]any{"contact_id": "0"}, "contact_id must be"},
		{map[string]any{"project_id": "0"}, "project_id must be"},
		{map[string]any{"property_id": "0"}, "property_id must be"},
		{map[string]any{"bank_account_id": ""}, "bank_account_id must be"},
		{map[string]any{"dated_on": "2026-02-30"}, "dated_on"},
		{map[string]any{"due_on": "bad"}, "due_on"},
		{map[string]any{"payment_terms_in_days": -1}, "payment terms"},
		{map[string]any{"discount_percent": "5%"}, "discount_percent must be"},
		{map[string]any{"exchange_rate": "1e3"}, "exchange_rate must be"},
		{line(map[string]any{"description": "A", "price": "1,000"}), "price must be"},
		{line(map[string]any{"description": "A", "price": "1", "quantity": "one"}), "quantity must be"},
		{line(map[string]any{"description": "A", "price": "1", "stock_item_id": "x"}), "stock_item_id must be"},
		{line(map[string]any{"description": "A", "price": "1", "project_id": "x"}), "project_id must be"},
		{line(map[string]any{"description": "A", "price": "1", "sales_tax_rate": "20%"}), "sales_tax_rate must be"},
		{line(map[string]any{"description": "A", "price": "1", "category_code": ""}), "category_code must not be empty"},
		{line(map[string]any{"description": "A"}), "price is required"},
		{line(map[string]any{"description": " ", "price": "1"}), "description is required"},
		{line(map[string]any{"description": "A", "price": "1", "item_type": "Stock"}), "stock_item is required"},
	}
	for _, tc := range shared {
		args := map[string]any{"contact_id": "7", "dated_on": "2026-01-01", "payment_terms_in_days": 0}
		maps.Copy(args, tc.args)
		testutil.CallToolError(t, session, "create_credit_note", args, tc.want)
	}
	for _, tc := range append(shared,
		invalid{map[string]any{"credit_note_id": "CN-1", "comments": "x"}, "credit_note_id must be"},
		invalid{map[string]any{}, "at least one credit note field"},
		invalid{line(map[string]any{"delete": true}), "credit_note_item_id is required"},
		invalid{line(map[string]any{"credit_note_item_id": "5", "delete": true, "category_code": "001"}), "cannot edit and delete"},
		invalid{line(map[string]any{"credit_note_item_id": "0"}), "credit_note_item_id must be"},
		invalid{line(map[string]any{"credit_note_item_id": "18446744073709551615"}), "too large"},
	) {
		args := map[string]any{"credit_note_id": "42"}
		maps.Copy(args, tc.args)
		testutil.CallToolError(t, session, "update_credit_note", args, tc.want)
	}
	for _, name := range []string{"get_credit_note", "get_credit_note_pdf", "delete_credit_note"} {
		testutil.CallToolError(t, session, name, map[string]string{"credit_note_id": "0"}, "credit_note_id must be")
	}
	testutil.CallToolError(t, session, "set_credit_note_status", map[string]string{"credit_note_id": "0", "status": "mark_as_sent"}, "credit_note_id must be")
	for _, status := range []string{"mark_as_scheduled", "mark_as_cancelled", ""} {
		testutil.CallToolError(t, session, "set_credit_note_status", map[string]string{"credit_note_id": "42", "status": status}, "invalid credit note status")
	}
	for field, want := range map[string]string{"view": "invalid credit note view", "sort": "invalid credit note sort", "updated_since": "updated_since must be"} {
		testutil.CallToolError(t, session, "list_credit_notes", map[string]string{field: "bad"}, want)
	}
}

func TestCreditNoteAPIErrors(t *testing.T) {
	session := writeSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for name, args := range map[string]map[string]any{
		"list_credit_notes":      {},
		"get_credit_note":        {"credit_note_id": "42"},
		"get_credit_note_pdf":    {"credit_note_id": "42"},
		"create_credit_note":     {"contact_id": "7", "dated_on": "2026-01-01", "payment_terms_in_days": 0},
		"update_credit_note":     {"credit_note_id": "42", "comments": "x"},
		"set_credit_note_status": {"credit_note_id": "42", "status": "mark_as_sent"},
		"delete_credit_note":     {"credit_note_id": "42"},
	} {
		testutil.CallToolError(t, session, name, args, "api error 403")
	}
}

func TestCreditNoteWriteRegistration(t *testing.T) {
	for name, tc := range map[string]struct {
		opts        Options
		destructive bool
	}{
		"create_credit_note":     {Options{Create: true}, false},
		"update_credit_note":     {Options{Update: true}, true},
		"set_credit_note_status": {Options{SetStatus: true}, true},
		"delete_credit_note":     {Options{Delete: true}, true},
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
