// Package bills provides MCP tools for listing and managing FreeAgent supplier bills.
package bills

import (
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options independently enables bill writes. The zero value is read-only.
type Options struct {
	// Create enables creating supplier bills with line items.
	Create bool
	// Update permits editing bills and adding, changing or removing individual lines.
	Update bool
	// Delete permits deleting whole bills without a confirmation prompt.
	Delete bool
}

// Register adds the bill tools to server. mu serialises calls to client.
// Read-only tools are always registered. Write tools require explicit opt-in.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListBills(server, client, mu)
	registerGetBill(server, client, mu)

	if opts.Create {
		registerCreateBill(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "create_bill")
	}
	if opts.Update {
		registerUpdateBill(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "update_bill")
	}
	if opts.Delete {
		registerDeleteBill(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "delete_bill")
	}
}
