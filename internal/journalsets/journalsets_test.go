package journalsets

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

func registerReads(s *mcp.Server, c *freeagent.Client, mu *sync.Mutex) { Register(s, c, mu, Options{}) }

func TestListJournalSets(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		args        map[string]string
	}{
		{"default", "page=1&per_page=100", nil},
		{"filtered", "from_date=2026-01-01&page=1&per_page=100&tag=year+end&to_date=2026-01-31&updated_since=2026-01-02T09%3A00%3A00Z", map[string]string{
			"from_date": "2026-01-01", "to_date": "2026-01-31", "tag": "year end", "updated_since": "2026-01-02T09:00:00Z",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, "/journal_sets?"+tc.query, `{"journal_sets":[{"description":"Reallocation"}]}`)
			out := testutil.CallToolOK(t, session, "list_journal_sets", tc.args)
			if row := testutil.SingleRow(t, out, "journal_sets"); row["description"] != "Reallocation" {
				t.Fatalf("unexpected journal set: %v", row)
			}
		})
	}
}

func TestGetJournalSet(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/journal_sets/7", `{"journal_set":{"dated_on":"2026-01-01","journal_entries":[{"debit_value":"10.00"},{"debit_value":"-10.00"}]}}`)
	out := testutil.CallToolOK(t, session, "get_journal_set", map[string]string{"journal_set_id": "7"})
	set, ok := out["journal_set"].(map[string]any)
	if !ok || set["dated_on"] != "2026-01-01" {
		t.Fatalf("unexpected journal set: %v", out)
	}
	entries, ok := set["journal_entries"].([]any)
	if !ok || len(entries) != 2 {
		t.Fatalf("unexpected entries: %v", set)
	}
}

func TestGetJournalSetOpeningBalances(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/journal_sets/opening_balances", `{"journal_set":{"bank_accounts":[{"debit_value":"12.00"}],"stock_items":[{"debit_value":"-5.00"}],"journal_entries":[{"debit_value":"-7.00"}]}}`)
	out := testutil.CallToolOK(t, session, "get_journal_set_opening_balances", nil)
	set, ok := out["journal_set"].(map[string]any)
	if !ok {
		t.Fatalf("unexpected result: %v", out)
	}
	for key, want := range map[string]string{"bank_accounts": "12.00", "stock_items": "-5.00", "journal_entries": "-7.00"} {
		if row := testutil.SingleRow(t, set, key); row["debit_value"] != want {
			t.Errorf("%s: got %v, want %s", key, row, want)
		}
	}
}

func TestDeleteJournalSet(t *testing.T) {
	rt := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodDelete || r.URL.String() != freeagent.DefaultBaseURL+"/journal_sets/7" {
			return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusNoContent, ""), nil
	})
	session := testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Delete: true}) })
	out := testutil.CallToolOK(t, session, "delete_journal_set", map[string]string{"journal_set_id": "7"})
	if out["deleted"] != true || out["journal_set_id"] != "7" {
		t.Fatalf("unexpected confirmation: %v", out)
	}
}

func TestJournalSetInvalidInputs(t *testing.T) {
	rt := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached %s", r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	session := testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Delete: true}) })
	for _, name := range []string{"get_journal_set", "delete_journal_set"} {
		testutil.CallToolError(t, session, name, map[string]string{"journal_set_id": "0"}, "journal_set_id must be a positive numeric ID")
	}
	testutil.CallToolError(t, session, "list_journal_sets", map[string]string{"updated_since": "yesterday"}, "updated_since must be a valid RFC 3339 timestamp")
	testutil.CallToolError(t, session, "list_journal_sets", map[string]string{"from_date": "2026-02-30"}, "invalid from_date")
	testutil.CallToolError(t, session, "list_journal_sets", map[string]string{"from_date": "2026-02-01", "to_date": "2026-01-01"}, "from_date must not follow to_date")
}

func TestJournalSetAPIErrors(t *testing.T) {
	rt := testutil.RoundTripFunc(func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	session := testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Delete: true}) })
	for _, name := range []string{"get_journal_set", "delete_journal_set"} {
		testutil.CallToolError(t, session, name, map[string]string{"journal_set_id": "7"}, "api error 403")
	}
	for _, name := range []string{"list_journal_sets", "get_journal_set_opening_balances"} {
		testutil.CallToolError(t, session, name, nil, "api error 403")
	}
}
