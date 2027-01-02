package properties

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faproperties "github.com/ohheyrj/go-freeagent/properties"
)

// registerListProperties adds list_properties, which returns all pages.
func registerListProperties(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_properties"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List all of a landlord's properties in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faproperties.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"properties": result}, nil
	})
}
