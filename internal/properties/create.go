package properties

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faproperties "github.com/ohheyrj/go-freeagent/properties"
)

type createPropertyInput struct {
	Address1 string `json:"address1" jsonschema:"First line of the address. Must not be blank."`
	Address2 string `json:"address2,omitempty"`
	Address3 string `json:"address3,omitempty"`
	Town     string `json:"town,omitempty"`
	Region   string `json:"region,omitempty"`
	Postcode string `json:"postcode,omitempty"`
}

// registerCreateProperty adds create_property. FreeAgent may return only the new property's URL.
func registerCreateProperty(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_property"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a UK property in FreeAgent. This takes effect immediately without confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createPropertyInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		property, err := faproperties.Create(ctx, client, faproperties.CreateOptions(input))
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"property": property}, nil
	})
}
