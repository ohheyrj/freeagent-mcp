package trackinggroups

import (
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func testSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{})
	})
}

func TestReads(t *testing.T) {
	for _, tc := range []struct {
		tool       string
		args       map[string]any
		path, body string
		key, field string
		want       any
	}{
		{"list_tracking_groups", nil, "/tracking_groups?page=1&per_page=100", `{"tracking_groups":[{"name":"Region","status":"hidden"}]}`, "tracking_groups", "status", "hidden"},
		{"list_tracking_groups", map[string]any{"include_hidden": true, "order_by": "labels_count", "reverse": true}, "/tracking_groups?include_hidden=true&order_by=labels_count&page=1&per_page=100&reverse=true", `{"tracking_groups":[{"name":"Region","status":"hidden"}]}`, "tracking_groups", "name", "Region"},
		{"get_tracking_group", map[string]any{"tracking_group_id": "42"}, "/tracking_groups/42", `{"tracking_group":{"name":"Region","status":"hidden"}}`, "tracking_group", "status", "hidden"},
	} {
		t.Run(tc.tool+tc.path, func(t *testing.T) {
			session := testutil.NewGETSession(t, Register, tc.path, tc.body)
			out := testutil.CallToolOK(t, session, tc.tool, tc.args)
			row, ok := out[tc.key].(map[string]any)
			if !ok {
				row = testutil.SingleRow(t, out, tc.key)
			}
			if row[tc.field] != tc.want {
				t.Errorf("%s = %#v, want %#v", tc.field, row[tc.field], tc.want)
			}
		})
	}
}

func TestAPIErrors(t *testing.T) {
	session := testSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{}`), nil
	})
	testutil.CallToolError(t, session, "list_tracking_groups", nil, "api error 403")
	testutil.CallToolError(t, session, "get_tracking_group", map[string]any{"tracking_group_id": "42"}, "api error 403")
}

func TestInvalidInputs(t *testing.T) {
	session := testSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached FreeAgent: %s %s", r.Method, r.URL)
		return testutil.JSONResponse(http.StatusOK, `{}`), nil
	})
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"get_tracking_group", map[string]any{"tracking_group_id": "0"}, "tracking_group_id must be a positive numeric ID"},
		{"get_tracking_group", map[string]any{"tracking_group_id": "https://api.freeagent.com/v2/x/42"}, "tracking_group_id must be a positive numeric ID"},
		{"list_tracking_groups", map[string]any{"order_by": "created_at"}, "invalid tracking group order_by"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
