// Package users provides MCP tools for listing users and identifying the authenticated user.
package users

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Register adds the read-only user tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListUsers(server, client, mu)
	registerGetUser(server, client, mu)
	registerGetCurrentUser(server, client, mu)
}
