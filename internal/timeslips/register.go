// Package timeslips provides MCP tools for listing and managing time entries.
package timeslips

import (
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls which write tools are registered.
type Options struct {
	Create, Update, Delete bool
}

// Register adds the timeslip tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerTimeslipTools(server, client, mu)
	registerGetTimeslip(server, client, mu)

	if opts.Create {
		registerTimeslipCreateTool(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "create_timeslip")
	}
	if opts.Update {
		registerTimeslipUpdateTool(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "update_timeslip")
	}
	if opts.Delete {
		registerTimeslipDeleteTool(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "delete_timeslip")
	}
}
