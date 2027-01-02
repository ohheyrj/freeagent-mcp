package bank

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// statementSession expects exactly the listed requests, each written as "METHOD path body".
func statementSession(t *testing.T, status int, response string, want ...string) *mcp.ClientSession {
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
		})), &sync.Mutex{}, Options{StatementUpload: true})
	})
}

func TestUploadBankStatement(t *testing.T) {
	args := map[string]any{"account_id": "7", "transactions": []map[string]any{
		{"dated_on": "2026-12-01", "amount": "-12.50", "description": "Train", "fitid": "A1", "transaction_type": "DEBIT"},
		{"dated_on": "2026-12-01", "amount": "0"},
	}}
	want := "POST /bank_transactions/statement?bank_account=" + url.QueryEscape(freeagent.DefaultBaseURL+"/bank_accounts/7") +
		` {"statement":[{"dated_on":"2026-12-01","description":"Train","amount":-12.50,"fitid":"A1","transaction_type":"DEBIT"},{"dated_on":"2026-12-01","amount":0}]}`
	out := testutil.CallToolOK(t, statementSession(t, http.StatusOK, `{}`, want), "upload_bank_statement", args)
	if out["uploaded"] != true || out["account_id"] != "7" || fmt.Sprint(out["transaction_count"]) != "2" {
		t.Errorf("unexpected result: %v", out)
	}
	testutil.CallToolError(t, statementSession(t, http.StatusForbidden, `{}`, want), "upload_bank_statement", args, "api error 403")
}

func TestUploadBankStatementRejectsInvalidInput(t *testing.T) {
	session := statementSession(t, 0, "")
	good := map[string]any{"dated_on": "2026-12-01", "amount": "1"}
	for _, tc := range []struct {
		name, account string
		rows          []map[string]any
		want          string
	}{
		{"account", "0", []map[string]any{good}, "account_id must be"},
		{"no rows", "7", []map[string]any{}, "at least one transaction"},
		{"missing amount", "7", []map[string]any{{"dated_on": "2026-12-01"}}, "amount"},
		{"empty amount", "7", []map[string]any{good, {"dated_on": "2026-12-01", "amount": ""}}, "transaction 2: amount must be"},
		{"bad amount", "7", []map[string]any{{"dated_on": "2026-12-01", "amount": "£1"}}, "amount must be"},
		{"bad date", "7", []map[string]any{{"dated_on": "2026-02-30", "amount": "1"}}, "invalid dated_on"},
		{"bad type", "7", []map[string]any{{"dated_on": "2026-12-01", "amount": "1", "transaction_type": "GIFT"}}, "invalid transaction_type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testutil.CallToolError(t, session, "upload_bank_statement", map[string]any{"account_id": tc.account, "transactions": tc.rows}, tc.want)
		})
	}
}

func TestUploadBankStatementIsOptIn(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		session := testutil.NewSession(t, func(server *mcp.Server) {
			Register(server, testutil.NewClient(t, http.DefaultTransport), &sync.Mutex{}, Options{StatementUpload: enabled})
		})
		result, err := session.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, tool := range result.Tools {
			if tool.Name == "upload_bank_statement" {
				found = true
				if a := tool.Annotations; a == nil || a.ReadOnlyHint || a.DestructiveHint == nil || !*a.DestructiveHint {
					t.Errorf("unexpected annotations: %+v", a)
				}
			}
		}
		if found != enabled {
			t.Errorf("registered = %t with StatementUpload %t", found, enabled)
		}
	}
}
