package bankfeeds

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
		{"list_bank_feeds", nil, "/bank_feeds?page=1&per_page=100", `{"bank_feeds":[{"state":"active","feed_type":"api"}]}`, "bank_feeds", "state", "active"},
		{"get_bank_feed", map[string]any{"bank_feed_id": "42"}, "/bank_feeds/42", `{"bank_feed":{"state":"active","feed_type":"api"}}`, "bank_feed", "state", "active"},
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
	testutil.CallToolError(t, session, "list_bank_feeds", nil, "api error 403")
	testutil.CallToolError(t, session, "get_bank_feed", map[string]any{"bank_feed_id": "42"}, "api error 403")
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
		{"get_bank_feed", map[string]any{"bank_feed_id": "0"}, "bank_feed_id must be a positive numeric ID"},
		{"get_bank_feed", map[string]any{"bank_feed_id": "https://api.freeagent.com/v2/x/42"}, "bank_feed_id must be a positive numeric ID"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
