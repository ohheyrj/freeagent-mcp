package journalsets

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

func writeSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Create: true, Update: true})
	})
}

func TestJournalSetWrites(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	const entry = base + "/journal_sets/7/journal_entries/"
	for _, tc := range []struct {
		tool, method, path, args, want string
		status                         int
		response                       string
	}{
		{"create_journal_set", "POST", "/journal_sets",
			`{"dated_on":"2026-01-01","description":"Reallocation","tag":"audit","journal_entries":[
 {"category_code":"001","debit_value":"0.10","user_id":"4"},
 {"category_code":"285-1","debit_value":"0.20","stock_item_id":"9","stock_altering_quantity":0},
 {"category_code":"901","debit_value":"-0.30"}]}`,
			`{"journal_set":{"dated_on":"2026-01-01","description":"Reallocation","tag":"audit","journal_entries":[
 {"category":"` + base + `/categories/001","debit_value":"0.10","user":"` + base + `/users/4"},
 {"category":"` + base + `/categories/285-1","debit_value":"0.20","stock_item":"` + base + `/stock_items/9","stock_altering_quantity":0},
 {"category":"` + base + `/categories/901","debit_value":"-0.30"}]}}`, 201, `{"journal_set":{"description":"Reallocation"}}`},
		{"update_journal_set", "PUT", "/journal_sets/7",
			`{"journal_set_id":"7","tag":"","journal_entries":[{"journal_entry_id":"1","delete":true},{"journal_entry_id":"2","debit_value":"-20.00"},{"category_code":"001","debit_value":"15.00"}]}`,
			`{"journal_set":{"tag":"","journal_entries":[{"url":"` + entry + `1","_destroy":true},{"url":"` + entry + `2","debit_value":"-20.00"},{"category":"` + base + `/categories/001","debit_value":"15.00"}]}}`, 200, `{}`},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			var args, want map[string]any
			if err := json.Unmarshal([]byte(tc.args), &args); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			session := writeSession(t, func(r *http.Request) (*http.Response, error) {
				if r.Method != tc.method || r.URL.String() != base+tc.path {
					return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				var got map[string]any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					return nil, err
				}
				if !reflect.DeepEqual(got, want) {
					return nil, fmt.Errorf("got %v, want %v", got, want)
				}
				return testutil.JSONResponse(tc.status, tc.response), nil
			})
			out := testutil.CallToolOK(t, session, tc.tool, args)
			if tc.method == http.MethodPost {
				set, ok := out["journal_set"].(map[string]any)
				if !ok || set["description"] != "Reallocation" {
					t.Fatalf("unexpected result %v", out)
				}
			} else if out["updated"] != true || out["journal_set_id"] != "7" {
				t.Fatalf("unexpected result %v", out)
			}
		})
	}
}

func TestInvalidJournalWrites(t *testing.T) {
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request %s", r.URL)
		return nil, fmt.Errorf("invalid write")
	})
	for _, tc := range []struct{ code, value, want string }{
		{"001", "0.01", "must sum to zero"}, {"../1", "0", "invalid category_code"}, {"001", "1e2", "signed decimal"}, {"001", "", "debit_value cannot be empty"},
	} {
		testutil.CallToolError(t, session, "create_journal_set", map[string]any{"dated_on": "2026-01-01", "description": "Test", "journal_entries": []map[string]string{{"category_code": tc.code, "debit_value": tc.value}}}, tc.want)
	}
	testutil.CallToolError(t, session, "update_journal_set", map[string]string{"journal_set_id": "0"}, "journal_set_id must be")
	testutil.CallToolError(t, session, "update_journal_set", map[string]string{"journal_set_id": "7"}, "at least one journal set change")
	for _, tc := range []struct {
		line map[string]any
		want string
	}{
		{map[string]any{"journal_entry_id": "0"}, "journal_entry_id must be"},
		{map[string]any{"delete": true}, "journal_entry_id is required"},
		{map[string]any{"journal_entry_id": "1", "delete": true, "debit_value": "5"}, "cannot edit and delete"},
		{map[string]any{"journal_entry_id": "1"}, "an edit requires"},
		{map[string]any{"user_id": "bad"}, "user_id must be"},
		{map[string]any{"category_code": "001", "debit_value": "5", "stock_item_id": "3"}, "must be supplied together"},
	} {
		testutil.CallToolError(t, session, "update_journal_set", map[string]any{"journal_set_id": "7", "journal_entries": []map[string]any{tc.line}}, tc.want)
	}
}

func TestJournalWriteAPIErrors(t *testing.T) {
	session := writeSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	testutil.CallToolError(t, session, "create_journal_set", map[string]any{"dated_on": "2026-01-01", "description": "Test", "journal_entries": []map[string]string{{"category_code": "001", "debit_value": "1"}, {"category_code": "901", "debit_value": "-1"}}}, "api error 403")
	testutil.CallToolError(t, session, "update_journal_set", map[string]string{"journal_set_id": "7", "description": "Updated"}, "api error 403")
}
