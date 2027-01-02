package estimates

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

const (
	base         = freeagent.DefaultBaseURL
	categoryList = `{"income_categories":[{"nominal_code":"001","url":"` + base + `/categories/001"}]}`
)

func newSession(t *testing.T, opts Options, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, opts)
	})
}

func registerReads(s *mcp.Server, c *freeagent.Client, mu *sync.Mutex) {
	Register(s, c, mu, Options{})
}

// decode keeps numbers as written so that payload comparisons are exact.
func decode(t *testing.T, data string) map[string]any {
	t.Helper()
	var out map[string]any
	d := json.NewDecoder(strings.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&out); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	return out
}

var allWrites = Options{
	Create:           true,
	Update:           true,
	Duplicate:        true,
	SetStatus:        true,
	ConvertToInvoice: true,
	Delete:           true,
	ItemCreate:       true,
	ItemUpdate:       true,
	ItemDelete:       true,
}

func TestRegistration(t *testing.T) {
	reads := []string{"list_estimates", "get_estimate", "get_estimate_pdf", "get_estimate_default_additional_text"}
	for _, tc := range []struct {
		opts        Options
		want        string
		destructive bool
	}{
		{Options{}, "", false},
		{Options{Create: true}, "create_estimate", false},
		{Options{Update: true}, "update_estimate", true},
		{Options{Duplicate: true}, "duplicate_estimate", false},
		{Options{SetStatus: true}, "set_estimate_status", true},
		{Options{ConvertToInvoice: true}, "convert_estimate_to_invoice", true},
		{Options{Delete: true}, "delete_estimate", true},
		{Options{ItemCreate: true}, "create_estimate_item", false},
		{Options{ItemUpdate: true}, "update_estimate_item", true},
		{Options{ItemDelete: true}, "delete_estimate_item", true},
	} {
		t.Run(tc.want, func(t *testing.T) {
			session := newSession(t, tc.opts, nil)
			list, err := session.ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := slices.Clone(reads)
			if tc.want != "" {
				want = append(want, tc.want)
			}
			slices.Sort(want)
			var got []string
			for _, tool := range list.Tools {
				got = append(got, tool.Name)
				if tool.Name != tc.want {
					if !tool.Annotations.ReadOnlyHint {
						t.Errorf("%s is not marked read-only", tool.Name)
					}
				} else if a := tool.Annotations; a.ReadOnlyHint || a.DestructiveHint == nil || *a.DestructiveHint != tc.destructive {
					t.Errorf("%s: unexpected annotations %+v", tool.Name, a)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("got tools %v, want %v", got, want)
			}
		})
	}
}

func TestReads(t *testing.T) {
	const filters = `{"view":"sent","from_date":"2026-01-01","to_date":"2026-01-31","updated_since":"2026-01-01T09:00:00Z","nested_estimate_items":true,"contact_id":"7","project_id":"3","invoice_id":"9"}`
	query := url.Values{
		"view": {"sent"}, "from_date": {"2026-01-01"}, "to_date": {"2026-01-31"},
		"updated_since": {"2026-01-01T09:00:00Z"}, "nested_estimate_items": {"true"},
		"contact": {base + "/contacts/7"}, "project": {base + "/projects/3"}, "invoice": {base + "/invoices/9"},
		"page": {"1"}, "per_page": {"100"},
	}
	for _, tc := range []struct{ tool, args, path, body string }{
		{"list_estimates", `{}`, "/estimates?page=1&per_page=100", `{"estimates":[{"reference":"Q-1"}]}`},
		{"list_estimates", filters, "/estimates?" + query.Encode(), `{"estimates":[{"reference":"Q-1"}]}`},
	} {
		session := testutil.NewGETSession(t, registerReads, tc.path, tc.body)
		row := testutil.SingleRow(t, testutil.CallToolOK(t, session, tc.tool, decode(t, tc.args)), "estimates")
		if row["reference"] != "Q-1" {
			t.Errorf("unexpected estimate %v", row)
		}
	}

	session := testutil.NewGETSession(t, registerReads, "/estimates/42", `{"estimate":{"reference":"Q-1"}}`)
	out := testutil.CallToolOK(t, session, "get_estimate", map[string]string{"estimate_id": "42"})
	if estimate, _ := out["estimate"].(map[string]any); estimate["reference"] != "Q-1" {
		t.Errorf("unexpected estimate %v", out)
	}

	session = testutil.NewGETSession(t, registerReads, "/estimates/default_additional_text", `{"default_additional_text":"Reply soon"}`)
	if out := testutil.CallToolOK(t, session, "get_estimate_default_additional_text", nil); out["default_additional_text"] != "Reply soon" {
		t.Errorf("unexpected text %v", out)
	}
}

func TestGetEstimatePDF(t *testing.T) {
	pdf := []byte("%PDF-1.7\n%\xff\x00\n%%EOF")
	body := fmt.Sprintf(`{"pdf":{"content":%q}}`, base64.StdEncoding.EncodeToString(pdf))
	session := testutil.NewGETSession(t, registerReads, "/estimates/42/pdf", body)
	got := testutil.CallToolResource(t, session, "get_estimate_pdf", map[string]string{"estimate_id": "42"})
	if got.URI != "freeagent://estimates/42/pdf" || got.MIMEType != "application/pdf" || !bytes.Equal(got.Blob, pdf) {
		t.Fatalf("unexpected estimate PDF: %#v", got)
	}
}

func TestWrites(t *testing.T) {
	for _, tc := range []struct {
		name, tool, args   string
		method, path, body string // An empty body means none is sent.
		response, want     string
		lookups            int
	}{
		{
			`create minimal`, `create_estimate`,
			`{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP"}`,
			`POST`, `/estimates`,
			`{"estimate":{"contact":"` + base + `/contacts/7","estimate_type":"Quote","status":"Draft","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP"}}`,
			`{"estimate":{"url":"/estimates/42"}}`, `{"estimate":{"url":"/estimates/42"}}`, 0,
		},
		{
			`create full`, `create_estimate`,
			`{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","project_id":"3","notes":"Hi","client_contact_name":"Sam","discount_percent":"0","ec_status":"EC VAT MOSS","place_of_supply":"France","include_sales_tax_on_total_value":false,"estimate_items":[{"item_type":"Days","description":"Build","price":"100.10","category_code":"001","quantity":"1.5","position":2,"sales_tax_status":"TAXABLE","sales_tax_rate":"20.0","second_sales_tax_rate":"0"},{"item_type":"Comments","description":"Note","price":"0","category_code":"001"}]}`,
			`POST`, `/estimates`,
			`{"estimate":{"contact":"` + base + `/contacts/7","estimate_type":"Quote","status":"Draft","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","project":"` + base + `/projects/3","notes":"Hi","client_contact_name":"Sam","discount_percent":0,"ec_status":"EC VAT MOSS","place_of_supply":"France","include_sales_tax_on_total_value":false,"estimate_items":[{"item_type":"Days","description":"Build","price":"100.10","category":"` + base + `/categories/001","quantity":"1.5","position":2,"sales_tax_status":"TAXABLE","sales_tax_rate":20.0,"second_sales_tax_rate":0},{"item_type":"Comments","description":"Note","price":"0","category":"` + base + `/categories/001"}]}}`,
			`{"estimate":{"reference":"Q-1"}}`, `{"estimate":{"reference":"Q-1"}}`, 1,
		},
		{
			`update explicit empties`, `update_estimate`,
			`{"estimate_id":"42","notes":"","discount_percent":"0","include_sales_tax_on_total_value":false}`,
			`PUT`, `/estimates/42`,
			`{"estimate":{"notes":"","discount_percent":0,"include_sales_tax_on_total_value":false}}`,
			`{}`, `{"updated":true,"estimate_id":"42"}`, 0,
		},
		{
			`update all other fields`, `update_estimate`,
			`{"estimate_id":"42","contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","project_id":"3","client_contact_name":"Sam","ec_status":"","place_of_supply":""}`,
			`PUT`, `/estimates/42`,
			`{"estimate":{"contact":"` + base + `/contacts/7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","project":"` + base + `/projects/3","client_contact_name":"Sam","ec_status":"","place_of_supply":""}}`,
			`{}`, `{"updated":true,"estimate_id":"42"}`, 0,
		},
		{
			`duplicate`, `duplicate_estimate`,
			`{"estimate_id":"42"}`,
			`POST`, `/estimates/42/duplicate`,
			``,
			`{"estimate":{"reference":"Q-2"}}`, `{"estimate":{"reference":"Q-2"}}`, 0,
		},
		{
			`status draft`, `set_estimate_status`,
			`{"estimate_id":"42","status":"draft"}`,
			`PUT`, `/estimates/42/transitions/mark_as_draft`,
			``,
			``, `{"updated":true,"estimate_id":"42"}`, 0,
		},
		{
			`status sent`, `set_estimate_status`,
			`{"estimate_id":"42","status":"sent"}`,
			`PUT`, `/estimates/42/transitions/mark_as_sent`,
			``,
			``, `{"updated":true,"estimate_id":"42"}`, 0,
		},
		{
			`status approved`, `set_estimate_status`,
			`{"estimate_id":"42","status":"approved"}`,
			`PUT`, `/estimates/42/transitions/mark_as_approved`,
			``,
			``, `{"updated":true,"estimate_id":"42"}`, 0,
		},
		{
			`status rejected`, `set_estimate_status`,
			`{"estimate_id":"42","status":"rejected"}`,
			`PUT`, `/estimates/42/transitions/mark_as_rejected`,
			``,
			``, `{"updated":true,"estimate_id":"42"}`, 0,
		},
		{
			`convert`, `convert_estimate_to_invoice`,
			`{"estimate_id":"42"}`,
			`PUT`, `/estimates/42/transitions/convert_to_invoice`,
			``,
			`{"estimate":{"status":"Invoiced","invoice":"/invoices/9"}}`, `{"estimate":{"status":"Invoiced","invoice":"/invoices/9"}}`, 0,
		},
		{
			`delete`, `delete_estimate`,
			`{"estimate_id":"42"}`,
			`DELETE`, `/estimates/42`,
			``,
			``, `{"deleted":true,"estimate_id":"42"}`, 0,
		},
		{
			`create item`, `create_estimate_item`,
			`{"estimate_id":"42","item_type":"Days","description":"Build","price":"100.10","category_code":"001","sales_tax_rate":"0"}`,
			`POST`, `/estimate_items`,
			`{"estimate":"` + base + `/estimates/42","estimate_item":{"item_type":"Days","description":"Build","price":"100.10","category":"` + base + `/categories/001","sales_tax_rate":0}}`,
			`{"estimate_item":{"url":"/estimate_items/5"}}`, `{"estimate_item":{"url":"/estimate_items/5"}}`, 1,
		},
		{
			`create item minimal`, `create_estimate_item`,
			`{"estimate_id":"42","item_type":"Days","description":"Build","price":"100.10"}`,
			`POST`, `/estimate_items`,
			`{"estimate":"` + base + `/estimates/42","estimate_item":{"item_type":"Days","description":"Build","price":"100.10"}}`,
			`{"estimate_item":{"url":"/estimate_items/5"}}`, `{"estimate_item":{"url":"/estimate_items/5"}}`, 0,
		},
		{
			`update item explicit zeros`, `update_estimate_item`,
			`{"estimate_item_id":"5","price":"0","quantity":"0","sales_tax_rate":"0","sales_tax_status":""}`,
			`PUT`, `/estimate_items/5`,
			`{"estimate_item":{"price":"0","quantity":"0","sales_tax_rate":0,"sales_tax_status":""}}`,
			`{}`, `{"updated":true,"estimate_item_id":"5"}`, 0,
		},
		{
			`update item other fields`, `update_estimate_item`,
			`{"estimate_item_id":"5","item_type":"Hours","description":"New","position":1,"category_code":"001","second_sales_tax_rate":"2.50"}`,
			`PUT`, `/estimate_items/5`,
			`{"estimate_item":{"item_type":"Hours","description":"New","position":1,"category":"` + base + `/categories/001","second_sales_tax_rate":2.50}}`,
			`{}`, `{"updated":true,"estimate_item_id":"5"}`, 1,
		},
		{
			`delete item`, `delete_estimate_item`,
			`{"estimate_item_id":"5"}`,
			`DELETE`, `/estimate_items/5`,
			``,
			``, `{"deleted":true,"estimate_item_id":"5"}`, 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writes, lookups int
			session := newSession(t, allWrites, func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodGet && r.URL.String() == base+"/categories" {
					lookups++
					return testutil.JSONResponse(http.StatusOK, categoryList), nil
				}
				writes++
				if r.Method != tc.method || r.URL.String() != base+tc.path {
					return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				var body []byte
				if r.Body != nil {
					var err error
					if body, err = io.ReadAll(r.Body); err != nil {
						return nil, err
					}
				}
				if tc.body == "" {
					if len(body) != 0 {
						return nil, fmt.Errorf("unexpected body %s", body)
					}
				} else if got := decode(t, string(body)); !reflect.DeepEqual(got, decode(t, tc.body)) {
					return nil, fmt.Errorf("got body %s, want %s", body, tc.body)
				}
				return testutil.JSONResponse(http.StatusOK, tc.response), nil
			})
			out := testutil.CallToolOK(t, session, tc.tool, decode(t, tc.args))
			if writes != 1 || lookups != tc.lookups {
				t.Errorf("got %d writes and %d category lookups, want 1 and %d", writes, lookups, tc.lookups)
			}
			for key, want := range decode(t, tc.want) {
				got := out[key]
				if fields, ok := want.(map[string]any); ok {
					row, _ := got.(map[string]any)
					for field, value := range fields {
						if row[field] != value {
							t.Errorf("%s.%s = %v, want %v", key, field, row[field], value)
						}
					}
				} else if got != want {
					t.Errorf("%s = %v, want %v", key, got, want)
				}
			}
		})
	}
}

func TestInvalidInputNeverReachesHTTP(t *testing.T) {
	session := newSession(t, allWrites, func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	for _, tc := range []struct{ tool, args, want string }{
		{`list_estimates`, `{"view":"bad"}`, `invalid estimate view`},
		{`list_estimates`, `{"from_date":"2026-02-02","to_date":"2026-02-01"}`, `from_date must be on or before`},
		{`list_estimates`, `{"updated_since":"yesterday"}`, `RFC 3339`},
		{`list_estimates`, `{"contact_id":"x"}`, `contact_id must be`},
		{`list_estimates`, `{"project_id":"0"}`, `project_id must be`},
		{`list_estimates`, `{"invoice_id":"-1"}`, `invoice_id must be`},
		{`get_estimate`, `{"estimate_id":"Q-1"}`, `estimate_id must be a positive numeric ID`},
		{`get_estimate_pdf`, `{"estimate_id":"Q-1"}`, `estimate_id must be a positive numeric ID`},
		{`duplicate_estimate`, `{"estimate_id":"Q-1"}`, `estimate_id must be a positive numeric ID`},
		{`convert_estimate_to_invoice`, `{"estimate_id":"Q-1"}`, `estimate_id must be a positive numeric ID`},
		{`delete_estimate`, `{"estimate_id":"Q-1"}`, `estimate_id must be a positive numeric ID`},
		{`update_estimate`, `{"estimate_id":"Q-1"}`, `estimate_id must be a positive numeric ID`},
		{`set_estimate_status`, `{"estimate_id":"0","status":"sent"}`, `estimate_id must be a positive numeric ID`},
		{`set_estimate_status`, `{"estimate_id":"42","status":"invoiced"}`, `invalid estimate status`},
		{`create_estimate`, `{"contact_id":"0","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP"}`, `contact_id must be`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Bid","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP"}`, `invalid estimate_type`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-02-30","currency":"GBP"}`, `dated_on`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","project_id":"x"}`, `project_id must be`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","discount_percent":"5%"}`, `discount_percent must be a decimal string`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","estimate_items":[{"item_type":"Days","description":"Build","price":"1e2"}]}`, `estimate item 1: price must be a decimal string`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","status":"Sent"}`, `unexpected additional properties`},
		{`update_estimate`, `{"estimate_id":"42"}`, `at least one estimate field`},
		{`update_estimate`, `{"estimate_id":"42","project_id":""}`, `project_id must be`},
		{`update_estimate`, `{"estimate_id":"42","contact_id":"x"}`, `contact_id must be`},
		{`update_estimate`, `{"estimate_id":"42","discount_percent":""}`, `discount_percent must be`},
		{`create_estimate_item`, `{"estimate_id":"0","item_type":"Days","description":"Build","price":"100.10"}`, `estimate_id must be a positive numeric ID`},
		{`create_estimate_item`, `{"estimate_id":"42","item_type":"Days","description":"Build","price":"100.10","quantity":"two"}`, `quantity must be`},
		{`create_estimate_item`, `{"estimate_id":"42","item_type":"Days","description":"Build","price":"100.10","sales_tax_rate":"x"}`, `sales_tax_rate must be`},
		{`create_estimate_item`, `{"estimate_id":"42","item_type":"Stock","description":"Build","price":"100.10"}`, `invalid item_type`},
		{`update_estimate_item`, `{"estimate_item_id":"0","price":"1"}`, `estimate_item_id must be a positive numeric ID`},
		{`update_estimate_item`, `{"estimate_item_id":"5"}`, `at least one estimate item field`},
		{`update_estimate_item`, `{"estimate_item_id":"5","price":""}`, `price must be`},
		{`update_estimate_item`, `{"estimate_item_id":"5","quantity":"1,5"}`, `quantity must be`},
		{`update_estimate_item`, `{"estimate_item_id":"5","sales_tax_rate":""}`, `sales_tax_rate must be`},
		{`update_estimate_item`, `{"estimate_item_id":"5","category_code":""}`, `category_code cannot be empty`},
		{`update_estimate_item`, `{"estimate_item_id":"5","position":0}`, `position must be 1 or greater`},
		{`delete_estimate_item`, `{"estimate_item_id":"x"}`, `estimate_item_id must be a positive numeric ID`},
	} {
		testutil.CallToolError(t, session, tc.tool, decode(t, tc.args), tc.want)
	}
}

func TestAPIErrors(t *testing.T) {
	session := newSession(t, allWrites, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for _, tc := range []struct{ tool, args string }{
		{`list_estimates`, `{}`},
		{`get_estimate_default_additional_text`, `{}`},
		{`get_estimate`, `{"estimate_id":"42"}`},
		{`get_estimate_pdf`, `{"estimate_id":"42"}`},
		{`duplicate_estimate`, `{"estimate_id":"42"}`},
		{`convert_estimate_to_invoice`, `{"estimate_id":"42"}`},
		{`delete_estimate`, `{"estimate_id":"42"}`},
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP"}`},
		{`update_estimate`, `{"estimate_id":"42","notes":""}`},
		{`set_estimate_status`, `{"estimate_id":"42","status":"sent"}`},
		{`create_estimate_item`, `{"estimate_id":"42","item_type":"Days","description":"Build","price":"100.10"}`},
		{`update_estimate_item`, `{"estimate_item_id":"5","price":"1"}`},
		{`delete_estimate_item`, `{"estimate_item_id":"5"}`},
	} {
		testutil.CallToolError(t, session, tc.tool, decode(t, tc.args), "api error 403")
	}
}

func TestUnknownCategoryStopsWrite(t *testing.T) {
	session := newSession(t, allWrites, func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != base+"/categories" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK, categoryList), nil
	})
	for _, tc := range []struct{ tool, args string }{
		{`create_estimate`, `{"contact_id":"7","estimate_type":"Quote","reference":"Q-1","dated_on":"2026-01-01","currency":"GBP","estimate_items":[{"item_type":"Days","description":"Build","price":"100.10","category_code":"999"}]}`},
		{`create_estimate_item`, `{"estimate_id":"42","item_type":"Days","description":"Build","price":"100.10","category_code":"999"}`},
		{`update_estimate_item`, `{"estimate_item_id":"5","category_code":"999"}`},
	} {
		testutil.CallToolError(t, session, tc.tool, decode(t, tc.args), "no category URL found")
	}
}
