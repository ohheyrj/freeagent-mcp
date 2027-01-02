package categories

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
			"create minimal", "create_category",
			`{"description":"Grants","nominal_code":"047","category_group":"income"}`,
			"POST", "/categories",
			`{"category":{"description":"Grants","nominal_code":"047","category_group":"income"}}`,
			`{"income_categories":{"url":"/categories/047"}}`, "category", "/categories/047",
		},
		{
			"create full", "create_category",
			`{"description":"Parts","nominal_code":"101","category_group":"cost_of_sales","tax_reporting_name":"purchases","allowable_for_tax":false,"auto_sales_tax_rate":"Zero rate"}`,
			"POST", "/categories",
			`{"category":{"description":"Parts","nominal_code":"101","category_group":"cost_of_sales","tax_reporting_name":"purchases","allowable_for_tax":false,"auto_sales_tax_rate":"Zero rate"}}`,
			`{"cost_of_sales_categories":{"url":"/categories/101"}}`, "category", "/categories/101",
		},
		{
			"update false", "update_category",
			`{"nominal_code":"101","allowable_for_tax":false}`,
			"PUT", "/categories/101",
			`{"category":{"allowable_for_tax":false}}`,
			`{"cost_of_sales_categories":{"url":"/categories/101"}}`, "category", "/categories/101",
		},
		{
			"update all", "update_category",
			`{"nominal_code":"101","new_nominal_code":"102","description":"Parts","tax_reporting_name":"purchases","allowable_for_tax":true,"auto_sales_tax_rate":"Zero rate"}`,
			"PUT", "/categories/101",
			`{"category":{"nominal_code":"102","description":"Parts","tax_reporting_name":"purchases","allowable_for_tax":true,"auto_sales_tax_rate":"Zero rate"}}`,
			`{"cost_of_sales_categories":{"url":"/categories/102"}}`, "category", "/categories/102",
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
		{"create_category", `{"description":"Parts","nominal_code":"200","category_group":"cost_of_sales"}`, "must be between 096 and 199"},
		{"create_category", `{"description":"Parts","nominal_code":"101","category_group":"other"}`, "invalid category group"},
		{"create_category", `{"description":"Grants","nominal_code":"047","category_group":"income","allowable_for_tax":false}`, "allowable_for_tax is not supported"},
		{"update_category", `{"nominal_code":"101"}`, "at least one category field"},
		{"update_category", `{"nominal_code":"101-1","description":"Parts"}`, "must be exactly three digits"},
		{"update_category", `{"nominal_code":"101","new_nominal_code":"200"}`, "must be between 096 and 199"},
		{"update_category", `{"nominal_code":"101","description":""}`, "description cannot be blank"},
	} {
		testutil.CallToolError(t, session, tc.tool, json.RawMessage(tc.args), tc.want)
	}
}

func TestWriteErrors(t *testing.T) {
	session := writeSession(t, Options{Create: true, Update: true}, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for tool, args := range map[string]string{
		"create_category": `{"description":"Parts","nominal_code":"101","category_group":"cost_of_sales"}`,
		"update_category": `{"nominal_code":"101","description":"Parts"}`,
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
		{Options{Create: true}, map[string]bool{"create_category": false}},
		{Options{Update: true}, map[string]bool{"update_category": true}},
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
