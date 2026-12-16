// Package contacts provides MCP tools for listing and looking up contacts.
package contacts

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds the read-only contact tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetContact(server, client, mu)
	registerListContacts(server, client, mu)
}
