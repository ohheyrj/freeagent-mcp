// Package stockitems provides MCP tools for reading FreeAgent stock items.
package stockitems

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fastockitems "github.com/ohheyrj/go-freeagent/stockitems"
)

// Register adds the read-only stock item tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListStockItems(server, client, mu)
	registerGetStockItem(server, client, mu)
}

// listStockItemsInput controls the order of stock items.
type listStockItemsInput struct {
	Sort string `json:"sort,omitempty" jsonschema:"Sort by created_at, updated_at or description. Prefix with a minus sign for descending order, e.g. -updated_at. Defaults to created_at."`
}

// registerListStockItems adds list_stock_items, which returns all pages under stock_items.
func registerListStockItems(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_stock_items"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent stock items with opening quantities and balances and current stock on hand. Requires Invoices, Estimates and Files access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listStockItemsInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fastockitems.List(ctx, client, fastockitems.ListOptions{Sort: input.Sort})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"stock_items": result}, nil
	})
}

// getStockItemInput identifies a stock item by its numeric ID, not its full URL.
type getStockItemInput struct {
	StockItemID string `json:"stock_item_id" jsonschema:"Numeric ID from the stock item URL returned by list_stock_items. For example, use 42 for /stock_items/42."`
}

// registerGetStockItem adds get_stock_item, which returns one item under stock_item.
func registerGetStockItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_stock_item"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent stock item by ID. Requires Invoices, Estimates and Files access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getStockItemInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("stock_item_id", input.StockItemID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fastockitems.Get(ctx, client, input.StockItemID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"stock_item": result}, nil
	})
}
