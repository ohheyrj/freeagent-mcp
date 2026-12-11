package bank

import (
	"fmt"
	"net/http"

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
