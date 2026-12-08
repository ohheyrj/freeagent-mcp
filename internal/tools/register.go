package tools

import (
	"log/slog"
	"sync"

	"freeagent-mcp/internal/bank"
	"freeagent-mcp/internal/timeslips"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds all FreeAgent tools to server.
func Register(server *mcp.Server, client *freeagent.Client, perms Permissions) {
	var mu sync.Mutex
	registerProjectTools(server, client, &mu)
	registerTaskTools(server, client, &mu)
	registerUserTools(server, client, &mu)
	bank.Register(server, client, &mu)
	timeslips.Register(server, client, &mu, timeslips.Options{
		Create: perms.TimeslipsCreate,
		Update: perms.TimeslipsUpdate,
		Delete: perms.TimeslipsDelete,
	})
	slog.Info("MCP tools registered")
}
