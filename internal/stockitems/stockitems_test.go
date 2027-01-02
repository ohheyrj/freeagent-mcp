package stockitems

import (
	"encoding/json"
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
		{"list_stock_items", nil, "/stock_items?page=1&per_page=100", `{"stock_items":[{"description":"Widget","stock_on_hand":"12.5"}]}`, "stock_items", "stock_on_hand", json.Number("12.5")},
		{"list_stock_items", map[string]any{"sort": "-updated_at"}, "/stock_items?page=1&per_page=100&sort=-updated_at", `{"stock_items":[{"description":"Widget","stock_on_hand":"12.5"}]}`, "stock_items", "description", "Widget"},
		{"get_stock_item", map[string]any{"stock_item_id": "42"}, "/stock_items/42", `{"stock_item":{"description":"Widget","stock_on_hand":"12.5"}}`, "stock_item", "stock_on_hand", json.Number("12.5")},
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
	testutil.CallToolError(t, session, "list_stock_items", nil, "api error 403")
	testutil.CallToolError(t, session, "get_stock_item", map[string]any{"stock_item_id": "42"}, "api error 403")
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
		{"get_stock_item", map[string]any{"stock_item_id": "0"}, "stock_item_id must be a positive numeric ID"},
		{"get_stock_item", map[string]any{"stock_item_id": "https://api.freeagent.com/v2/x/42"}, "stock_item_id must be a positive numeric ID"},
		{"list_stock_items", map[string]any{"sort": "price"}, "invalid stock item sort"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}
