package invoices

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Options controls which write tools are registered.
// type Options struct {
// 	Create, Update, Delete bool
// }

// Register adds the timeslip tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListInvoices(server, client, mu)
}
