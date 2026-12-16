package accounting

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds the read-only invoice tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetBalanceSheet(server, client, mu)
	registerGetProfitAndLoss(server, client, mu)
	registerGetTrialBalanceSummary(server, client, mu)
}
