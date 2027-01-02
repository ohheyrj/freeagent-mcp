package properties

import (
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
		{"Create", Options{Create: true}, map[string]bool{"create_property": false}},
		{"Update", Options{Update: true}, map[string]bool{"update_property": true}},
		{"Delete", Options{Delete: true}, map[string]bool{"delete_property": true}},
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
		{"list", "list_properties", nil, "GET /properties?page=1&per_page=100", `{"properties":[{"address1":"1 High St"}]}`, "properties"},
		{"get", "get_property", map[string]any{"property_id": "6"}, "GET /properties/6", `{"property":{"address1":"1 High St"}}`, "property"},
		{"create minimal", "create_property", map[string]any{"address1": "1 High St"}, `POST /properties {"property":{"address1":"1 High St"}}`, `{"property":{"url":"/properties/6"}}`, "property"},
		{"create full", "create_property", map[string]any{"address1": "1", "address2": "2", "address3": "3", "town": "T", "region": "R", "postcode": "P"}, `POST /properties {"property":{"address1":"1","address2":"2","address3":"3","town":"T","region":"R","postcode":"P"}}`, `{"property":{"url":"/properties/6"}}`, "property"},
		{"update clears field", "update_property", map[string]any{"property_id": "6", "address2": "", "town": "Leeds"}, `PUT /properties/6 {"property":{"address2":"","town":"Leeds"}}`, `{"property":{"town":"Leeds"}}`, "property"},
		{"update full", "update_property", map[string]any{"property_id": "6", "address1": "1", "address2": "2", "address3": "3", "town": "T", "region": "R", "postcode": "P"}, `PUT /properties/6 {"property":{"address1":"1","address2":"2","address3":"3","town":"T","region":"R","postcode":"P"}}`, `{"property":{"town":"T"}}`, "property"},
		{"delete", "delete_property", map[string]any{"property_id": "6"}, "DELETE /properties/6", `{}`, "deleted"},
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
		{"get_property", map[string]any{"property_id": "0"}, "property_id must be"},
		{"create_property", map[string]any{"address1": " "}, "address1 is required"},
		{"update_property", map[string]any{"property_id": "x", "town": "Leeds"}, "property_id must be"},
		{"update_property", map[string]any{"property_id": "6"}, "at least one property field"},
		{"update_property", map[string]any{"property_id": "6", "address1": ""}, "address1 cannot be blank"},
		{"delete_property", map[string]any{"property_id": "0"}, "property_id must be"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
