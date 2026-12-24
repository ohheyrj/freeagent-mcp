// Package tasks provides MCP tools for FreeAgent tasks.
package tasks

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Register adds the read-only task tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListTasks(server, client, mu)
	registerGetTask(server, client, mu)
}
