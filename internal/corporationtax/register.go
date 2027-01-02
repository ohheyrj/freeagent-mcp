// Package corporationtax provides MCP tools for company Corporation Tax returns.
package corporationtax

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls Corporation Tax payment status changes. The zero value is read-only.
type Options struct {
	SetPaymentStatus bool
}

// Register adds the Corporation Tax return reads and enabled writes to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerGetCorporationTaxReturn(server, client, mu)
	registerListCorporationTaxReturns(server, client, mu)
	if opts.SetPaymentStatus {
		registerSetPaymentStatus(server, client, mu)
	}
}
