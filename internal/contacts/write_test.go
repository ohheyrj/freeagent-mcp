package contacts

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func writeSession(t *testing.T, opts Options, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, opts)
	})
}

// decodeJSON keeps numbers as written so that comparisons catch rounding.
func decodeJSON(t *testing.T, text string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		t.Fatalf("decode %q: %v", text, err)
	}
	return value
}

func TestWriteRequests(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	for _, tc := range []struct {
		name, tool, args   string
		method, path, body string
		response           string
		key                string
		want               any
	}{
		{
			"create minimal", "create_contact",
			`{"organisation_name":"Acme"}`,
			"POST", "/contacts",
			`{"contact":{"organisation_name":"Acme"}}`,
			`{"contact":{"url":"/contacts/42"}}`, "contact", "/contacts/42",
		},
		{
			"create full", "create_contact",
			`{"first_name":"Ada","last_name":"Byron","organisation_name":"Acme","email":"a@example.test","billing_email":"b@example.test","phone_number":"1","mobile":"2","address1":"3","address2":"4","address3":"5","town":"6","region":"7","postcode":"8","country":"9","uses_contact_invoice_sequence":false,"contact_name_on_invoices":true,"charge_sales_tax":"Never","sales_tax_registration_number":"10","status":"Active","default_payment_terms_in_days":0,"locale":"en","is_cis_subcontractor":true,"cis_deduction_rate":"cis_gross","unique_tax_reference":"1234567890","subcontractor_verification_number":"V1234567890A"}`,
			"POST", "/contacts",
			`{"contact":{"first_name":"Ada","last_name":"Byron","organisation_name":"Acme","email":"a@example.test","billing_email":"b@example.test","phone_number":"1","mobile":"2","address1":"3","address2":"4","address3":"5","town":"6","region":"7","postcode":"8","country":"9","uses_contact_invoice_sequence":false,"contact_name_on_invoices":true,"charge_sales_tax":"Never","sales_tax_registration_number":"10","status":"Active","default_payment_terms_in_days":0,"locale":"en","is_cis_subcontractor":true,"cis_deduction_rate":"cis_gross","unique_tax_reference":"1234567890","subcontractor_verification_number":"V1234567890A"}}`,
			`{"contact":{"url":"/contacts/42"}}`, "contact", "/contacts/42",
		},
		{
			"update zero values", "update_contact",
			`{"contact_id":"42","email":"","contact_name_on_invoices":false,"default_payment_terms_in_days":0}`,
			"PUT", "/contacts/42",
			`{"contact":{"email":"","contact_name_on_invoices":false,"default_payment_terms_in_days":0}}`,
			`{}`, "contact_id", "42",
		},
		{
			"update all", "update_contact",
			`{"contact_id":"42","first_name":"Ada","last_name":"Byron","organisation_name":"Acme","email":"a@example.test","billing_email":"b@example.test","phone_number":"1","mobile":"2","address1":"3","address2":"4","address3":"5","town":"6","region":"7","postcode":"8","country":"9","uses_contact_invoice_sequence":false,"contact_name_on_invoices":true,"charge_sales_tax":"Never","sales_tax_registration_number":"10","status":"Active","default_payment_terms_in_days":0,"locale":"en","is_cis_subcontractor":true,"cis_deduction_rate":"cis_gross","unique_tax_reference":"1234567890","subcontractor_verification_number":"V1234567890A"}`,
			"PUT", "/contacts/42",
			`{"contact":{"first_name":"Ada","last_name":"Byron","organisation_name":"Acme","email":"a@example.test","billing_email":"b@example.test","phone_number":"1","mobile":"2","address1":"3","address2":"4","address3":"5","town":"6","region":"7","postcode":"8","country":"9","uses_contact_invoice_sequence":false,"contact_name_on_invoices":true,"charge_sales_tax":"Never","sales_tax_registration_number":"10","status":"Active","default_payment_terms_in_days":0,"locale":"en","is_cis_subcontractor":true,"cis_deduction_rate":"cis_gross","unique_tax_reference":"1234567890","subcontractor_verification_number":"V1234567890A"}}`,
			`{}`, "updated", true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var method, url, body string
			calls := 0
			session := writeSession(t, Options{Create: true, Update: true}, func(r *http.Request) (*http.Response, error) {
				data, err := io.ReadAll(r.Body)
				if err != nil {
					return nil, err
				}
				calls++
				method, url, body = r.Method, r.URL.String(), string(data)
				return testutil.JSONResponse(http.StatusOK, tc.response), nil
			})
			out := testutil.CallToolOK(t, session, tc.tool, json.RawMessage(tc.args))
			if calls != 1 || method != tc.method || url != base+tc.path {
				t.Errorf("made %d requests, last %s %s, want one %s %s", calls, method, url, tc.method, base+tc.path)
			}
			if !reflect.DeepEqual(decodeJSON(t, body), decodeJSON(t, tc.body)) {
				t.Errorf("payload = %s, want %s", body, tc.body)
			}
			got := out[tc.key]
			if saved, ok := got.(map[string]any); ok {
				got = saved["url"]
			}
			if got != tc.want {
				t.Errorf("output = %v, want %s %v", out, tc.key, tc.want)
			}
		})
	}
}

func TestInvalidWritesSendNoRequest(t *testing.T) {
	session := writeSession(t, Options{Create: true, Update: true}, func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	for _, tc := range []struct{ tool, args, want string }{
		{"create_contact", `{"first_name":"Ada"}`, "either organisation_name or both"},
		{"create_contact", `{"organisation_name":"Acme","is_cis_subcontractor":true}`, "cis_deduction_rate is required"},
		{"create_contact", `{"organisation_name":"Acme","charge_sales_tax":"auto"}`, "invalid charge_sales_tax"},
		{"update_contact", `{"contact_id":"0","email":""}`, "contact_id must be a positive numeric ID"},
		{"update_contact", `{"contact_id":"42"}`, "at least one contact field"},
		{"update_contact", `{"contact_id":"42","status":""}`, "invalid status"},
		{"update_contact", `{"contact_id":"42","default_payment_terms_in_days":-1}`, "must not be negative"},
	} {
		testutil.CallToolError(t, session, tc.tool, json.RawMessage(tc.args), tc.want)
	}
}

func TestWriteErrors(t *testing.T) {
	session := writeSession(t, Options{Create: true, Update: true}, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for tool, args := range map[string]string{
		"create_contact": `{"organisation_name":"Acme"}`,
		"update_contact": `{"contact_id":"42","email":""}`,
	} {
		testutil.CallToolError(t, session, tool, json.RawMessage(args), "api error 403")
	}
}

func TestWritesAreOptIn(t *testing.T) {
	for _, tc := range []struct {
		opts Options
		want map[string]bool // Write tool name to its destructive hint.
	}{
		{Options{}, map[string]bool{}},
		{Options{Create: true}, map[string]bool{"create_contact": false}},
		{Options{Update: true}, map[string]bool{"update_contact": true}},
	} {
		session := writeSession(t, tc.opts, nil)
		result, err := session.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, tool := range result.Tools {
			if !tool.Annotations.ReadOnlyHint {
				got[tool.Name] = *tool.Annotations.DestructiveHint
			}
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%+v: write tools = %v, want %v", tc.opts, got, tc.want)
		}
	}
}
