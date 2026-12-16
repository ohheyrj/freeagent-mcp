package bank

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestListBankTransactionsRejectsNonNumericAccountID(t *testing.T) {
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid account ID reached FreeAgent: %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected FreeAgent request")
	})
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, client, &sync.Mutex{}, Options{})
	})

	testutil.CallToolError(t, session, "list_bank_transactions",
		map[string]any{"account_id": "not-an-id"}, "account_id must be a positive numeric ID")
}

func TestListBankTransactions(t *testing.T) {
	account := url.QueryEscape(freeagent.BaseURL + "/bank_accounts/42")
	path := "/bank_transactions?bank_account=" + account + "&from_date=2025-03-01&page=1&per_page=100&to_date=2025-03-31&view=unexplained"
	session := testutil.NewGETSession(t, registerBankTransactionTools, path, `{"bank_transactions":[{"amount":"-42.50","description":"Hosting"}]}`)
	output := testutil.CallToolOK(t, session, "list_bank_transactions", map[string]string{
		"account_id": "42", "from_date": "2025-03-01", "to_date": "2025-03-31", "view": "unexplained",
	})
	row := testutil.SingleRow(t, output, "transactions")
	if row["amount"] != "-42.50" || row["description"] != "Hosting" {
		t.Errorf("unexpected transaction: %#v", row)
	}
}
