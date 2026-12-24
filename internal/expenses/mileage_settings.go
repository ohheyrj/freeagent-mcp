package expenses

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faexpenses "github.com/ohheyrj/go-freeagent/expenses"
)

// registerGetMileageSettings adds the read-only get_mileage_settings tool to server.
func registerGetMileageSettings(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_mileage_settings"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's mileage settings from FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faexpenses.GetMileageSettings(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"mileage_settings": result}, nil
	})
}
