package creditnotereconciliations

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

func writeSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{Create: true, Update: true, Delete: true})
	})
}

// exchange is one expected request, with its exact JSON body, and the reply to it.
type exchange struct{ request, body, reply string }

// scriptedSession requires the exchanges to happen in order, with none left over.
func scriptedSession(t *testing.T, script ...exchange) *mcp.ClientSession {
	t.Helper()
	t.Cleanup(func() {
		if len(script) != 0 {
			t.Errorf("requests not made: %v", script)
		}
	})
	return writeSession(t, func(r *http.Request) (*http.Response, error) {
		var body []byte
		if r.Body != nil {
			var err error
			if body, err = io.ReadAll(r.Body); err != nil {
				return nil, err
			}
		}
		got := r.Method + " " + strings.TrimPrefix(r.URL.String(), freeagent.DefaultBaseURL)
		if len(script) == 0 || got != script[0].request || strings.TrimSpace(string(body)) != script[0].body {
			return nil, fmt.Errorf("unexpected request %s %s", got, body)
		}
		reply := script[0].reply
		script = script[1:]
		return testutil.JSONResponse(http.StatusOK, reply), nil
	})
}

func TestReadReconciliations(t *testing.T) {
	session := scriptedSession(t,
		exchange{"GET /credit_note_reconciliations?from_date=2026-01-01&page=1&per_page=100&to_date=2026-01-31&updated_since=2026-12-01T09%3A00%3A00Z", "", `{"credit_note_reconciliations":[{"url":"/credit_note_reconciliations/3"}]}`},
		exchange{"GET /credit_note_reconciliations/3", "", `{"credit_note_reconciliations":{"url":"/credit_note_reconciliations/3","gross_value":"100.0"}}`},
	)
	out := testutil.CallToolOK(t, session, "list_credit_note_reconciliations", map[string]string{"from_date": "2026-01-01", "to_date": "2026-01-31", "updated_since": "2026-12-01T09:00:00Z"})
	if row := testutil.SingleRow(t, out, "credit_note_reconciliations"); row["url"] != "/credit_note_reconciliations/3" {
		t.Errorf("unexpected list: %v", out)
	}
	out = testutil.CallToolOK(t, session, "get_credit_note_reconciliation", map[string]string{"credit_note_reconciliation_id": "3"})
	if got, ok := out["credit_note_reconciliation"].(map[string]any); !ok || got["url"] != "/credit_note_reconciliations/3" {
		t.Errorf("unexpected reconciliation: %v", out)
	}
}

func TestCreateReconciliation(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	const required = `{"credit_note_reconciliation":{"gross_value":120.00,"invoice":"` + base + `/invoices/1","credit_note":"` + base + `/credit_notes/2"`
	for _, tc := range []struct {
		optional map[string]string
		want     string
	}{
		{nil, required + `}}`},
		{map[string]string{"dated_on": "2026-01-01", "exchange_rate": "1.123456789012345678", "currency": "EUR"}, required + `,"dated_on":"2026-01-01","exchange_rate":1.123456789012345678,"currency":"EUR"}}`},
	} {
		session := scriptedSession(t, exchange{"POST /credit_note_reconciliations", tc.want, `{"credit_note_reconciliation":{"url":"/credit_note_reconciliations/3"}}`})
		args := map[string]string{"invoice_id": "1", "credit_note_id": "2", "gross_value": "120.00"}
		maps.Copy(args, tc.optional)
		out := testutil.CallToolOK(t, session, "create_credit_note_reconciliation", args)
		if got, ok := out["credit_note_reconciliation"].(map[string]any); !ok || got["url"] != "/credit_note_reconciliations/3" {
			t.Errorf("unexpected result: %v", out)
		}
	}
}

func TestUpdateReconciliation(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	for _, tc := range []struct {
		args map[string]string
		want string
	}{
		{map[string]string{"gross_value": "0"}, `{"gross_value":0}`},
		{map[string]string{"invoice_id": "1", "credit_note_id": "2", "dated_on": "2026-01-01", "exchange_rate": "1.5", "currency": "EUR"},
			`{"invoice":"` + base + `/invoices/1","credit_note":"` + base + `/credit_notes/2","dated_on":"2026-01-01","exchange_rate":1.5,"currency":"EUR"}`},
	} {
		session := scriptedSession(t, exchange{"PUT /credit_note_reconciliations/3", `{"credit_note_reconciliation":` + tc.want + `}`, `{}`})
		tc.args["credit_note_reconciliation_id"] = "3"
		out := testutil.CallToolOK(t, session, "update_credit_note_reconciliation", tc.args)
		if out["updated"] != true || out["credit_note_reconciliation_id"] != "3" {
			t.Errorf("unexpected result: %v", out)
		}
	}
}

func TestDeleteReconciliation(t *testing.T) {
	session := scriptedSession(t, exchange{"DELETE /credit_note_reconciliations/3", "", ""})
	out := testutil.CallToolOK(t, session, "delete_credit_note_reconciliation", map[string]string{"credit_note_reconciliation_id": "3"})
	if out["deleted"] != true || out["credit_note_reconciliation_id"] != "3" {
		t.Errorf("unexpected result: %v", out)
	}
}

func TestInvalidReconciliationInput(t *testing.T) {
	session := scriptedSession(t)
	for _, tc := range []struct{ field, value, want string }{
		{"invoice_id", "0", "invoice_id must be"},
		{"credit_note_id", "CN-1", "credit_note_id must be"},
		{"gross_value", "", "gross_value must be"},
		{"gross_value", "1e3", "gross_value must be"},
		{"exchange_rate", "x", "exchange_rate must be"},
		{"dated_on", "2026-02-30", "dated_on"},
	} {
		args := map[string]string{"invoice_id": "1", "credit_note_id": "2", "gross_value": "120.00"}
		args[tc.field] = tc.value
		testutil.CallToolError(t, session, "create_credit_note_reconciliation", args, tc.want)
		testutil.CallToolError(t, session, "update_credit_note_reconciliation", map[string]string{"credit_note_reconciliation_id": "3", tc.field: tc.value}, tc.want)
	}
	testutil.CallToolError(t, session, "update_credit_note_reconciliation", map[string]string{"credit_note_reconciliation_id": "3"}, "at least one")
	for _, name := range []string{"get_credit_note_reconciliation", "update_credit_note_reconciliation", "delete_credit_note_reconciliation"} {
		testutil.CallToolError(t, session, name, map[string]string{"credit_note_reconciliation_id": "0"}, "credit_note_reconciliation_id must be")
	}
	const list = "list_credit_note_reconciliations"
	testutil.CallToolError(t, session, list, map[string]string{"from_date": "bad"}, "from_date must be")
	testutil.CallToolError(t, session, list, map[string]string{"from_date": "2026-02-01", "to_date": "2026-01-01"}, "on or before")
	testutil.CallToolError(t, session, list, map[string]string{"updated_since": "2026-01-01"}, "updated_since must be")
}

func TestReconciliationAPIErrors(t *testing.T) {
	session := writeSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	for name, args := range map[string]map[string]string{
		"list_credit_note_reconciliations":  {},
		"get_credit_note_reconciliation":    {"credit_note_reconciliation_id": "3"},
		"create_credit_note_reconciliation": {"invoice_id": "1", "credit_note_id": "2", "gross_value": "1"},
		"update_credit_note_reconciliation": {"credit_note_reconciliation_id": "3", "currency": "GBP"},
		"delete_credit_note_reconciliation": {"credit_note_reconciliation_id": "3"},
	} {
		testutil.CallToolError(t, session, name, args, "api error 403")
	}
}

func TestReconciliationWriteRegistration(t *testing.T) {
	for name, tc := range map[string]struct {
		opts        Options
		destructive bool
	}{
		"create_credit_note_reconciliation": {Options{Create: true}, false},
		"update_credit_note_reconciliation": {Options{Update: true}, true},
		"delete_credit_note_reconciliation": {Options{Delete: true}, true},
	} {
		session := testutil.NewSession(t, func(s *mcp.Server) {
			Register(s, testutil.NewClient(t, http.DefaultTransport), &sync.Mutex{}, tc.opts)
		})
		tools, err := session.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var writes []string
		for _, tool := range tools.Tools {
			if tool.Annotations.ReadOnlyHint {
				continue
			}
			writes = append(writes, tool.Name)
			if hint := tool.Annotations.DestructiveHint; hint == nil || *hint != tc.destructive {
				t.Errorf("%s: unexpected destructive hint", tool.Name)
			}
		}
		if len(writes) != 1 || writes[0] != name {
			t.Errorf("expected only %s, got %v", name, writes)
		}
	}
}
