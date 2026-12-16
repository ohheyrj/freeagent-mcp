// Package corporationtax provides MCP tools for company Corporation Tax returns.
package corporationtax

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds the read-only Corporation Tax return tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetCorporationTaxReturn(server, client, mu)
	registerListCorporationTaxReturns(server, client, mu)
}
