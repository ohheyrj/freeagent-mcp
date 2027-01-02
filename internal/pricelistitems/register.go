// Package pricelistitems provides MCP tools for reading and managing the
// reusable invoice and estimate lines in the FreeAgent price list.
package pricelistitems

import (
	"log/slog"
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapricelistitems "github.com/ohheyrj/go-freeagent/pricelistitems"
)

// Options independently enables price list writes. The zero value is read-only.
type Options struct {
	// Create permits adding price list items.
	Create bool
	// Update permits editing price list items.
	Update bool
	// Delete permits deleting price list items.
	Delete bool
}

// Register adds the price list tools to server. mu serialises calls to client.
// Read-only tools are always registered. Write tools require explicit opt-in.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListPriceListItems(server, client, mu)
	registerGetPriceListItem(server, client, mu)

	if opts.Create {
		registerCreatePriceListItem(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "create_price_list_item")
	}
	if opts.Update {
		registerUpdatePriceListItem(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "update_price_list_item")
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_price_list_item",
			"Delete a FreeAgent price list item by its numeric ID, not its code.",
			"price_list_item_id", func(in priceListItemIDInput) string { return in.PriceListItemID }, fapricelistitems.Delete)
		slog.Info("MCP write tool enabled", "tool", "delete_price_list_item")
	}
}
