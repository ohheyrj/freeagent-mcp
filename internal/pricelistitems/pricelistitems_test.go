package pricelistitems

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	Create: true,
	Update: true,
	Delete: true,
}

func TestRegistration(t *testing.T) {
	reads := []string{"list_price_list_items", "get_price_list_item"}
	for _, tc := range []struct {
		opts        Options
		want        string
		destructive bool
	}{
		{Options{}, "", false},
		{Options{Create: true}, "create_price_list_item", false},
		{Options{Update: true}, "update_price_list_item", true},
		{Options{Delete: true}, "delete_price_list_item", true},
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
	for _, tc := range []struct{ args, path string }{
		{`{}`, "/price_list_items?page=1&per_page=100"},
		{`{"sort":"-code"}`, "/price_list_items?page=1&per_page=100&sort=-code"},
	} {
		session := testutil.NewGETSession(t, registerReads, tc.path, `{"price_list_items":[{"code":"DEV"}]}`)
		row := testutil.SingleRow(t, testutil.CallToolOK(t, session, "list_price_list_items", decode(t, tc.args)), "price_list_items")
		if row["code"] != "DEV" {
			t.Errorf("unexpected item %v", row)
		}
	}
	session := testutil.NewGETSession(t, registerReads, "/price_list_items/5", `{"price_list_item":{"code":"DEV"}}`)
	out := testutil.CallToolOK(t, session, "get_price_list_item", map[string]string{"price_list_item_id": "5"})
	if item, _ := out["price_list_item"].(map[string]any); item["code"] != "DEV" {
		t.Errorf("unexpected item %v", out)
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
			`create minimal`, `create_price_list_item`,
			`{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10"}`,
			`POST`, `/price_list_items`,
			`{"price_list_item":{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10"}}`,
			`{"price_list_item":{"code":"DEV"}}`, `{"price_list_item":{"code":"DEV"}}`, 0,
		},
		{
			`create full`, `create_price_list_item`,
			`{"code":"DEV","quantity":"1","item_type":"Stock","description":"Build","price":"100.10","vat_status":"zero","sales_tax_rate":"0","second_sales_tax_rate":"2.50","category_code":"001","stock_item_id":"9"}`,
			`POST`, `/price_list_items`,
			`{"price_list_item":{"code":"DEV","quantity":"1","item_type":"Stock","description":"Build","price":"100.10","vat_status":"zero","sales_tax_rate":"0","second_sales_tax_rate":"2.50","category":"` + base + `/categories/001","stock_item":"` + base + `/stock_items/9"}}`,
			`{"price_list_item":{"code":"DEV"}}`, `{"price_list_item":{"code":"DEV"}}`, 1,
		},
		{
			`update explicit zeros`, `update_price_list_item`,
			`{"price_list_item_id":"5","quantity":"0","price":"0","sales_tax_rate":"0"}`,
			`PUT`, `/price_list_items/5`,
			`{"price_list_item":{"quantity":"0","price":"0","sales_tax_rate":"0"}}`,
			`{}`, `{"updated":true,"price_list_item_id":"5"}`, 0,
		},
		{
			`update all fields`, `update_price_list_item`,
			`{"price_list_item_id":"5","code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10","vat_status":"zero","sales_tax_rate":"0","second_sales_tax_rate":"2.50","category_code":"001","stock_item_id":"9"}`,
			`PUT`, `/price_list_items/5`,
			`{"price_list_item":{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10","vat_status":"zero","sales_tax_rate":"0","second_sales_tax_rate":"2.50","category":"` + base + `/categories/001","stock_item":"` + base + `/stock_items/9"}}`,
			`{}`, `{"updated":true,"price_list_item_id":"5"}`, 1,
		},
		{
			`delete`, `delete_price_list_item`,
			`{"price_list_item_id":"5"}`,
			`DELETE`, `/price_list_items/5`,
			``,
			``, `{"deleted":true,"price_list_item_id":"5"}`, 0,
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
		{`list_price_list_items`, `{"sort":"price"}`, `invalid price list item sort`},
		{`get_price_list_item`, `{"price_list_item_id":"DEV"}`, `price_list_item_id must be a positive numeric ID`},
		{`update_price_list_item`, `{"price_list_item_id":"DEV"}`, `price_list_item_id must be a positive numeric ID`},
		{`delete_price_list_item`, `{"price_list_item_id":"DEV"}`, `price_list_item_id must be a positive numeric ID`},
		{`create_price_list_item`, `{"code":" ","quantity":"1","item_type":"Days","description":"Build","price":"100.10"}`, `code cannot be blank`},
		{`create_price_list_item`, `{"code":"DEV","quantity":"1","item_type":"Comments","description":"Build","price":"100.10"}`, `invalid price list item type`},
		{`create_price_list_item`, `{"code":"DEV","quantity":"","item_type":"Days","description":"Build","price":"100.10"}`, `quantity must be a decimal`},
		{`create_price_list_item`, `{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"1e2"}`, `price must be a decimal string`},
		{`create_price_list_item`, `{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10","vat_status":"exempt"}`, `VAT status`},
		{`create_price_list_item`, `{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10","stock_item_id":"x"}`, `stock_item_id must be`},
		{`update_price_list_item`, `{"price_list_item_id":"5"}`, `at least one price list item field`},
		{`update_price_list_item`, `{"price_list_item_id":"5","price":""}`, `price must be a decimal string`},
		{`update_price_list_item`, `{"price_list_item_id":"5","stock_item_id":""}`, `stock_item_id must be`},
		{`update_price_list_item`, `{"price_list_item_id":"5","category_code":""}`, `category_code cannot be empty`},
	} {
		testutil.CallToolError(t, session, tc.tool, decode(t, tc.args), tc.want)
	}
}

func TestAPIErrors(t *testing.T) {
	session := newSession(t, allWrites, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for _, tc := range []struct{ tool, args string }{
		{`list_price_list_items`, `{}`},
		{`get_price_list_item`, `{"price_list_item_id":"5"}`},
		{`create_price_list_item`, `{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10"}`},
		{`update_price_list_item`, `{"price_list_item_id":"5","price":"1"}`},
		{`delete_price_list_item`, `{"price_list_item_id":"5"}`},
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
		{`create_price_list_item`, `{"code":"DEV","quantity":"1","item_type":"Days","description":"Build","price":"100.10","category_code":"999"}`},
		{`update_price_list_item`, `{"price_list_item_id":"5","category_code":"999"}`},
	} {
		testutil.CallToolError(t, session, tc.tool, decode(t, tc.args), "no category URL found")
	}
}
