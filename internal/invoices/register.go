// Package invoices provides MCP tools for listing and looking up invoices.
package invoices

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds the read-only invoice tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListInvoices(server, client, mu)
	registerGetInvoice(server, client, mu)

}
