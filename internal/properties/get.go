package properties

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faproperties "github.com/ohheyrj/go-freeagent/properties"
)

type propertyIDInput struct {
	PropertyID string `json:"property_id" jsonschema:"Numeric ID from the end of the property URL returned by list_properties."`
}

// registerGetProperty adds the read-only get_property tool.
func registerGetProperty(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_property"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent property by ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input propertyIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("property_id", input.PropertyID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		property, err := faproperties.Get(ctx, client, input.PropertyID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"property": property}, nil
	})
}
