// Package accounting provides MCP tools for balance sheet, profit and loss, and trial balance reports.
package accounting

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Register adds the read-only accounting report tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetBalanceSheet(server, client, mu)
	registerGetProfitAndLoss(server, client, mu)
	registerGetTrialBalanceSummary(server, client, mu)
	registerGetBalanceSheetOpeningBalances(server, client, mu)
	registerGetTrialBalanceOpeningBalances(server, client, mu)
}
