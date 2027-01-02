package notes

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

var (
	contact = url.QueryEscape(freeagent.DefaultBaseURL + "/contacts/7")
	project = url.QueryEscape(freeagent.DefaultBaseURL + "/projects/3")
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
			return testutil.JSONResponse(status, response), nil
		})), &sync.Mutex{}, opts)
	})
}

func TestWriteToolsAreOptIn(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts Options
		want map[string]bool // write tool name to destructive hint
	}{
		{"none", Options{}, map[string]bool{}},
		{"Create", Options{Create: true}, map[string]bool{"create_note": false}},
		{"Update", Options{Update: true}, map[string]bool{"update_note": true}},
		{"Delete", Options{Delete: true}, map[string]bool{"delete_note": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := writeSession(t, tc.opts, 0, "").ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, tool := range result.Tools {
				if a := tool.Annotations; a != nil && !a.ReadOnlyHint {
					got[tool.Name] = a.DestructiveHint == nil || *a.DestructiveHint
				}
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("write tools = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTools(t *testing.T) {
	for _, tc := range []struct {
		name, tool string
		args       map[string]any
		want       string
		response   string
		key        string
	}{
		{"list for contact", "list_notes", map[string]any{"contact_id": "7"}, "GET /notes?contact=" + contact + "&page=1&per_page=100", `{"notes":[{"note":"Hi"}]}`, "notes"},
		{"list for project", "list_notes", map[string]any{"project_id": "3"}, "GET /notes?page=1&per_page=100&project=" + project, `{"notes":[]}`, "notes"},
		{"get", "get_note", map[string]any{"note_id": "42"}, "GET /notes/42", `{"note":{"note":"Hi"}}`, "note"},
		{"create for contact", "create_note", map[string]any{"contact_id": "7", "note": "Hi"}, "POST /notes?contact=" + contact + ` {"note":{"note":"Hi"}}`, `{"note":{"url":"/notes/42"}}`, "note"},
		{"create for project", "create_note", map[string]any{"project_id": "3", "note": "Hi"}, "POST /notes?project=" + project + ` {"note":{"note":"Hi"}}`, `{"note":{"url":"/notes/42"}}`, "note"},
		{"update", "update_note", map[string]any{"note_id": "42", "note": "New"}, `PUT /notes/42 {"note":{"note":"New"}}`, `{"note":{"note":"New"}}`, "note"},
		{"delete", "delete_note", map[string]any{"note_id": "42"}, "DELETE /notes/42", `{}`, "deleted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := testutil.CallToolOK(t, writeSession(t, Options{Create: true, Update: true, Delete: true}, http.StatusOK, tc.response, tc.want), tc.tool, tc.args)
			if out[tc.key] == nil {
				t.Errorf("missing %q in %v", tc.key, out)
			}
		})
		t.Run(tc.name+" forbidden", func(t *testing.T) {
			testutil.CallToolError(t, writeSession(t, Options{Create: true, Update: true, Delete: true}, http.StatusForbidden, `{}`, tc.want), tc.tool, tc.args, "api error 403")
		})
	}
}

func TestInvalidInputSendsNoRequest(t *testing.T) {
	session := writeSession(t, Options{Create: true, Update: true, Delete: true}, 0, "")
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"list_notes", map[string]any{}, "exactly one"},
		{"list_notes", map[string]any{"contact_id": "7", "project_id": "3"}, "exactly one"},
		{"list_notes", map[string]any{"contact_id": "0"}, "invalid contact ID"},
		{"get_note", map[string]any{"note_id": "x"}, "note_id must be"},
		{"create_note", map[string]any{"note": "Hi"}, "exactly one"},
		{"create_note", map[string]any{"contact_id": "7", "project_id": "3", "note": "Hi"}, "exactly one"},
		{"create_note", map[string]any{"project_id": "../1", "note": "Hi"}, "invalid project ID"},
		{"create_note", map[string]any{"contact_id": "7", "note": " "}, "cannot be blank"},
		{"update_note", map[string]any{"note_id": "0", "note": "Hi"}, "note_id must be"},
		{"update_note", map[string]any{"note_id": "42", "note": ""}, "cannot be blank"},
		{"delete_note", map[string]any{"note_id": "0"}, "note_id must be"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
