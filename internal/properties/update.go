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

type updatePropertyInput struct {
	propertyIDInput
	Address1 *string `json:"address1,omitempty" jsonschema:"First line of the address. Cannot be blank."`
	Address2 *string `json:"address2,omitempty"`
	Address3 *string `json:"address3,omitempty"`
	Town     *string `json:"town,omitempty"`
	Region   *string `json:"region,omitempty"`
	Postcode *string `json:"postcode,omitempty"`
}

// registerUpdateProperty adds update_property for partial address changes.
func registerUpdateProperty(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_property"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent property immediately without confirmation. Supply at least one address field. Omitted fields stay unchanged, and an empty string clears any field except address1.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updatePropertyInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("property_id", input.PropertyID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		property, err := faproperties.Update(ctx, client, input.PropertyID, faproperties.UpdateOptions{
			Address1: input.Address1,
			Address2: input.Address2,
			Address3: input.Address3,
			Town:     input.Town,
			Region:   input.Region,
			Postcode: input.Postcode,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"property": property}, nil
	})
}
