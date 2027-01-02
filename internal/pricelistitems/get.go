package pricelistitems

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapricelistitems "github.com/ohheyrj/go-freeagent/pricelistitems"
)

type priceListItemIDInput struct {
	PriceListItemID string `json:"price_list_item_id" jsonschema:"Numeric ID from the end of the item URL returned by list_price_list_items. Not the item code."`
}

// registerGetPriceListItem adds the read-only get_price_list_item tool.
func registerGetPriceListItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_price_list_item"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent price list item by numeric ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input priceListItemIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("price_list_item_id", input.PriceListItemID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := fapricelistitems.Get(ctx, client, input.PriceListItemID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"price_list_item": result}, nil
	})
}
