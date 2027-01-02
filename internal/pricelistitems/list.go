package pricelistitems

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapricelistitems "github.com/ohheyrj/go-freeagent/pricelistitems"
)

type listInput struct {
	Sort string `json:"sort,omitempty" jsonschema:"created_at, updated_at or code. Prefix with - for descending order. Defaults to created_at."`
}

// registerListPriceListItems adds the read-only list_price_list_items tool.
func registerListPriceListItems(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_price_list_items"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List the reusable invoice and estimate lines in the FreeAgent price list.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		result, err := fapricelistitems.List(ctx, client, fapricelistitems.ListOptions(input))
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"price_list_items": result}, nil
	})
}
