// Package vatreturns provides MCP tools for company VAT returns.
package vatreturns

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls VAT payment status changes. The zero value is read-only.
type Options struct {
	SetPaymentStatus bool
}

// Register adds the VAT return reads and enabled writes to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerGetVATReturn(server, client, mu)
	registerListVATReturns(server, client, mu)
	if opts.SetPaymentStatus {
		registerSetPaymentStatus(server, client, mu)
	}
}
