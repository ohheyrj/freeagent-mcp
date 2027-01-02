package tasks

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
			"create minimal", "create_task",
			`{"project_id":"3","name":"Design"}`,
			"POST", "/tasks?project=https%3A%2F%2Fapi.freeagent.com%2Fv2%2Fprojects%2F3",
			`{"task":{"name":"Design"}}`,
			`{"task":{"url":"/tasks/42"}}`, "task", "/tasks/42",
		},
		{
			"create full", "create_task",
			`{"project_id":"3","name":"Design","status":"Active","is_billable":false,"billing_rate":"0","billing_period":"day"}`,
			"POST", "/tasks?project=https%3A%2F%2Fapi.freeagent.com%2Fv2%2Fprojects%2F3",
			`{"task":{"name":"Design","status":"Active","is_billable":false,"billing_rate":0,"billing_period":"day"}}`,
			`{"task":{"url":"/tasks/42"}}`, "task", "/tasks/42",
		},
		{
			"update zero values", "update_task",
			`{"task_id":"42","is_billable":false,"billing_rate":"0"}`,
			"PUT", "/tasks/42",
			`{"task":{"is_billable":false,"billing_rate":0}}`,
			`{}`, "task_id", "42",
		},
		{
			"update all", "update_task",
			`{"task_id":"42","name":"Build","status":"Hidden","is_billable":true,"billing_rate":"95.10","billing_period":"hour"}`,
			"PUT", "/tasks/42",
			`{"task":{"name":"Build","status":"Hidden","is_billable":true,"billing_rate":95.10,"billing_period":"hour"}}`,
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
		{"create_task", `{"project_id":"0","name":"Design"}`, "project_id must be a positive numeric ID"},
		{"create_task", `{"project_id":"3","name":" "}`, "name cannot be blank"},
		{"create_task", `{"project_id":"3","name":"Design","billing_rate":"1e3"}`, "billing_rate must be a decimal string"},
		{"create_task", `{"project_id":"3","name":"Design","status":"Cancelled"}`, "invalid task status"},
		{"update_task", `{"task_id":"/tasks/42","name":"Build"}`, "task_id must be a positive numeric ID"},
		{"update_task", `{"task_id":"42"}`, "at least one task field"},
		{"update_task", `{"task_id":"42","billing_rate":""}`, "billing_rate must be a decimal string"},
		{"update_task", `{"task_id":"42","billing_period":"week"}`, "invalid task billing_period"},
	} {
		testutil.CallToolError(t, session, tc.tool, json.RawMessage(tc.args), tc.want)
	}
}

func TestWriteErrors(t *testing.T) {
	session := writeSession(t, Options{Create: true, Update: true}, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for tool, args := range map[string]string{
		"create_task": `{"project_id":"3","name":"Design"}`,
		"update_task": `{"task_id":"42","name":"Build"}`,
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
		{Options{Create: true}, map[string]bool{"create_task": false}},
		{Options{Update: true}, map[string]bool{"update_task": true}},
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
