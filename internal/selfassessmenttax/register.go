// Package selfassessmenttax provides MCP tools for the authenticated user’s Self Assessment returns.
package selfassessmenttax

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds the read-only Self Assessment return tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetCurrentUserSelfAssessmentTaxReturn(server, client, mu)
	registerListSelfAssessmentTaxReturns(server, client, mu)
}
