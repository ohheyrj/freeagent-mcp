package capitalassets

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func testSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{TypeCreate: true, TypeUpdate: true, TypeDelete: true})
	})
}

func registerReads(s *mcp.Server, c *freeagent.Client, mu *sync.Mutex) {
	Register(s, c, mu, Options{})
}

func TestReads(t *testing.T) {
	for _, tc := range []struct {
		tool       string
		args       map[string]any
		path, body string
		key, field string
		want       any
	}{
		{"list_capital_assets", nil, "/capital_assets?page=1&per_page=100", `{"capital_assets":[{"description":"Laptop","capital_asset_history":[{"type":"purchase","value":"1200.00"}]}]}`, "capital_assets", "description", "Laptop"},
		{"list_capital_assets", map[string]any{"view": "disposed", "include_history": true}, "/capital_assets?include_history=true&page=1&per_page=100&view=disposed", `{"capital_assets":[{"description":"Laptop","capital_asset_history":[{"type":"purchase","value":"1200.00"}]}]}`, "capital_assets", "description", "Laptop"},
		{"get_capital_asset", map[string]any{"capital_asset_id": "42"}, "/capital_assets/42", `{"capital_asset":{"description":"Laptop","capital_asset_history":[{"type":"purchase","value":"1200.00"}]}}`, "capital_asset", "description", "Laptop"},
		{"get_capital_asset", map[string]any{"capital_asset_id": "42", "include_history": true}, "/capital_assets/42?include_history=true", `{"capital_asset":{"description":"Laptop","capital_asset_history":[{"type":"purchase","value":"1200.00"}]}}`, "capital_asset", "description", "Laptop"},
		{"list_capital_asset_types", nil, "/capital_asset_types?page=1&per_page=100", `{"capital_asset_types":[{"name":"Vehicles","system_default":true}]}`, "capital_asset_types", "system_default", true},
		{"get_capital_asset_type", map[string]any{"capital_asset_type_id": "42"}, "/capital_asset_types/42", `{"capital_asset_type":{"name":"Vehicles","system_default":true}}`, "capital_asset_type", "name", "Vehicles"},
	} {
		t.Run(tc.tool+tc.path, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, tc.path, tc.body)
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
	testutil.CallToolError(t, session, "list_capital_assets", nil, "api error 403")
	testutil.CallToolError(t, session, "get_capital_asset", map[string]any{"capital_asset_id": "42"}, "api error 403")
	testutil.CallToolError(t, session, "list_capital_asset_types", nil, "api error 403")
	testutil.CallToolError(t, session, "get_capital_asset_type", map[string]any{"capital_asset_type_id": "42"}, "api error 403")
	testutil.CallToolError(t, session, "create_capital_asset_type", map[string]any{"name": "Plant"}, "api error 403")
	testutil.CallToolError(t, session, "update_capital_asset_type", map[string]any{"capital_asset_type_id": "42", "name": "Plant"}, "api error 403")
	testutil.CallToolError(t, session, "delete_capital_asset_type", map[string]any{"capital_asset_type_id": "42"}, "api error 403")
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
		{"get_capital_asset", map[string]any{"capital_asset_id": "0"}, "capital_asset_id must be a positive numeric ID"},
		{"get_capital_asset", map[string]any{"capital_asset_id": "https://api.freeagent.com/v2/x/42"}, "capital_asset_id must be a positive numeric ID"},
		{"list_capital_assets", map[string]any{"view": "sold"}, "invalid capital asset view"},
		{"get_capital_asset_type", map[string]any{"capital_asset_type_id": "0"}, "capital_asset_type_id must be a positive numeric ID"},
		{"get_capital_asset_type", map[string]any{"capital_asset_type_id": "https://api.freeagent.com/v2/x/42"}, "capital_asset_type_id must be a positive numeric ID"},
		{"create_capital_asset_type", map[string]any{"name": " "}, "name is required"},
		{"update_capital_asset_type", map[string]any{"capital_asset_type_id": "0", "name": "Plant"}, "capital_asset_type_id must be a positive numeric ID"},
		{"update_capital_asset_type", map[string]any{"capital_asset_type_id": "42", "name": ""}, "name is required"},
		{"delete_capital_asset_type", map[string]any{"capital_asset_type_id": "0"}, "capital_asset_type_id must be a positive numeric ID"},
	} {
		testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
	}
}

func TestTypeWrites(t *testing.T) {
	const body = `{"capital_asset_type":{"name":"Plant"}}`
	for _, tc := range []struct {
		tool, method, path, payload string
		args                        map[string]any
	}{
		{"create_capital_asset_type", http.MethodPost, "/capital_asset_types", body, map[string]any{"name": "Plant"}},
		{"update_capital_asset_type", http.MethodPut, "/capital_asset_types/42", body, map[string]any{"capital_asset_type_id": "42", "name": "Plant"}},
		{"delete_capital_asset_type", http.MethodDelete, "/capital_asset_types/42", "", map[string]any{"capital_asset_type_id": "42"}},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			session := testSession(t, func(r *http.Request) (*http.Response, error) {
				var payload []byte
				if r.Body != nil {
					var err error
					if payload, err = io.ReadAll(r.Body); err != nil {
						return nil, err
					}
				}
				if r.Method != tc.method || r.URL.String() != freeagent.DefaultBaseURL+tc.path || string(payload) != tc.payload {
					return nil, fmt.Errorf("unexpected request %s %s %s", r.Method, r.URL, payload)
				}
				return testutil.JSONResponse(http.StatusOK, body), nil
			})
			out := testutil.CallToolOK(t, session, tc.tool, tc.args)
			if tc.method == http.MethodDelete {
				if out["deleted"] != true || out["capital_asset_type_id"] != "42" {
					t.Errorf("unexpected deletion result: %#v", out)
				}
				return
			}
			if row, _ := out["capital_asset_type"].(map[string]any); row["name"] != "Plant" {
				t.Errorf("unexpected capital asset type: %#v", out)
			}
		})
	}
}

func TestTypeWritesAreIndependentlyEnabled(t *testing.T) {
	for _, tc := range []struct {
		opts Options
		want map[string]bool // Write tool names mapped to their destructive hints.
	}{
		{Options{}, map[string]bool{}},
		{Options{TypeCreate: true}, map[string]bool{"create_capital_asset_type": false}},
		{Options{TypeUpdate: true}, map[string]bool{"update_capital_asset_type": true}},
		{Options{TypeDelete: true}, map[string]bool{"delete_capital_asset_type": true}},
	} {
		session := testutil.NewSession(t, func(s *mcp.Server) {
			Register(s, testutil.NewClient(t, http.DefaultTransport), &sync.Mutex{}, tc.opts)
		})
		tools, err := session.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var reads []string
		writes := map[string]bool{}
		for _, tool := range tools.Tools {
			if tool.Annotations.ReadOnlyHint {
				reads = append(reads, tool.Name)
			} else {
				writes[tool.Name] = *tool.Annotations.DestructiveHint
			}
		}
		slices.Sort(reads)
		if want := []string{"get_capital_asset", "get_capital_asset_type", "list_capital_asset_types", "list_capital_assets"}; !slices.Equal(reads, want) {
			t.Errorf("%+v: read tools = %v, want %v", tc.opts, reads, want)
		}
		if !maps.Equal(writes, tc.want) {
			t.Errorf("%+v: write tools = %v, want %v", tc.opts, writes, tc.want)
		}
	}
}
