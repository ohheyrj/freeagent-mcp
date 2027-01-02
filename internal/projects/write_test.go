package projects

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
			"create minimal", "create_project",
			`{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours"}`,
			"POST", "/projects",
			`{"project":{"name":"Site","contact":"` + base + `/contacts/7","status":"Active","currency":"GBP","budget_units":"Hours"}}`,
			`{"project":{"url":"/projects/42"}}`, "project", "/projects/42",
		},
		{
			"create full", "create_project",
			`{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours","budget":"0","contract_po_reference":"PO1","hours_per_day":"7.5","normal_billing_rate":"95.10","billing_period":"hour","uses_project_invoice_sequence":false,"is_ir35":false,"include_unbilled_time_in_profitability":true,"starts_on":"2026-01-01","ends_on":"2026-12-31"}`,
			"POST", "/projects",
			`{"project":{"name":"Site","contact":"` + base + `/contacts/7","status":"Active","currency":"GBP","budget_units":"Hours","budget":0,"contract_po_reference":"PO1","hours_per_day":7.5,"normal_billing_rate":95.10,"billing_period":"hour","uses_project_invoice_sequence":false,"is_ir35":false,"include_unbilled_time_in_profitability":true,"starts_on":"2026-01-01","ends_on":"2026-12-31"}}`,
			`{"project":{"url":"/projects/42"}}`, "project", "/projects/42",
		},
		{
			"update zero values", "update_project",
			`{"project_id":"42","budget":"0","is_ir35":false,"ends_on":""}`,
			"PUT", "/projects/42",
			`{"project":{"budget":0,"is_ir35":false,"ends_on":""}}`,
			`{}`, "project_id", "42",
		},
		{
			"update all", "update_project",
			`{"project_id":"42","name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours","budget":"10","contract_po_reference":"PO1","hours_per_day":"7.5","normal_billing_rate":"95.10","billing_period":"day","uses_project_invoice_sequence":true,"is_ir35":true,"include_unbilled_time_in_profitability":false,"starts_on":"2026-01-01","ends_on":"2026-12-31"}`,
			"PUT", "/projects/42",
			`{"project":{"name":"Site","contact":"` + base + `/contacts/7","status":"Active","currency":"GBP","budget_units":"Hours","budget":10,"contract_po_reference":"PO1","hours_per_day":7.5,"normal_billing_rate":95.10,"billing_period":"day","uses_project_invoice_sequence":true,"is_ir35":true,"include_unbilled_time_in_profitability":false,"starts_on":"2026-01-01","ends_on":"2026-12-31"}}`,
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
		{"create_project", `{"name":"Site","contact_id":"/contacts/7","status":"Active","currency":"GBP","budget_units":"Hours"}`, "contact_id must be a positive numeric ID"},
		{"create_project", `{"name":" ","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours"}`, "name cannot be blank"},
		{"create_project", `{"name":"Site","contact_id":"7","status":"active","currency":"GBP","budget_units":"Hours"}`, "invalid project status"},
		{"create_project", `{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours","budget":"1e3"}`, "budget must be a decimal string"},
		{"create_project", `{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours","hours_per_day":"7h"}`, "hours_per_day must be a decimal string"},
		{"create_project", `{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours","normal_billing_rate":"£95"}`, "normal_billing_rate must be a decimal string"},
		{"create_project", `{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours","starts_on":"2026-02-01","ends_on":"2026-01-01"}`, "starts_on must be on or before ends_on"},
		{"update_project", `{"project_id":"0","name":"Site"}`, "project_id must be a positive numeric ID"},
		{"update_project", `{"project_id":"42"}`, "at least one project field"},
		{"update_project", `{"project_id":"42","contact_id":""}`, "contact_id must be a positive numeric ID"},
		{"update_project", `{"project_id":"42","budget":""}`, "budget must be a decimal string"},
		{"update_project", `{"project_id":"42","hours_per_day":""}`, "hours_per_day must be a decimal string"},
		{"update_project", `{"project_id":"42","normal_billing_rate":""}`, "normal_billing_rate must be a decimal string"},
		{"update_project", `{"project_id":"42","starts_on":"01/02/2026"}`, "invalid starts_on"},
	} {
		testutil.CallToolError(t, session, tc.tool, json.RawMessage(tc.args), tc.want)
	}
}

func TestWriteErrors(t *testing.T) {
	session := writeSession(t, Options{Create: true, Update: true}, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for tool, args := range map[string]string{
		"create_project": `{"name":"Site","contact_id":"7","status":"Active","currency":"GBP","budget_units":"Hours"}`,
		"update_project": `{"project_id":"42","name":"Site"}`,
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
		{Options{Create: true}, map[string]bool{"create_project": false}},
		{Options{Update: true}, map[string]bool{"update_project": true}},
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
