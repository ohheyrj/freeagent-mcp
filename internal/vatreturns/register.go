package vatreturns

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds the bank tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetVATReturn(server, client, mu)
	registerListVATReturns(server, client, mu)
}
