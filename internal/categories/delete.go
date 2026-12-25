package categories

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

// registerDeleteCategory uses the SDK's nominal code validation, including subaccounts.
func registerDeleteCategory(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "delete_category"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Delete an empty, user-created FreeAgent category by nominal code immediately without confirmation. Preserve leading zeros and subaccount suffixes.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getCategoryInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		if err := facategories.Delete(ctx, client, input.NominalCode); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"deleted": true, "nominal_code": input.NominalCode}, nil
	})
}
