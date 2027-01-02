package capitalassets

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facapitalassets "github.com/ohheyrj/go-freeagent/capitalassets"
)

// registerListCapitalAssetTypes adds list_capital_asset_types, which returns all pages under capital_asset_types.
func registerListCapitalAssetTypes(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_capital_asset_types"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent capital asset types, both system defaults and custom types. Requires Full Access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facapitalassets.ListTypes(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"capital_asset_types": result}, nil
	})
}

// capitalAssetTypeInput identifies a capital asset type for retrieval or deletion.
type capitalAssetTypeInput struct {
	CapitalAssetTypeID string `json:"capital_asset_type_id" jsonschema:"Numeric ID from the capital asset type URL returned by list_capital_asset_types, not a capital asset ID. For example, use 42 for /capital_asset_types/42."`
}

// registerGetCapitalAssetType adds get_capital_asset_type, which returns one type under capital_asset_type.
func registerGetCapitalAssetType(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_capital_asset_type"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent capital asset type by ID. Requires Full Access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input capitalAssetTypeInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("capital_asset_type_id", input.CapitalAssetTypeID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := facapitalassets.GetType(ctx, client, input.CapitalAssetTypeID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"capital_asset_type": result}, nil
	})
}

// createCapitalAssetTypeInput names a new capital asset type.
type createCapitalAssetTypeInput struct {
	Name string `json:"name" jsonschema:"Name of the new capital asset type. Must not be blank."`
}

// registerCreateCapitalAssetType adds create_capital_asset_type, which returns the new type under capital_asset_type.
func registerCreateCapitalAssetType(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_capital_asset_type"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a custom FreeAgent capital asset type. This takes effect immediately without confirmation. Requires Full Access.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createCapitalAssetTypeInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facapitalassets.CreateType(ctx, client, input.Name)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"capital_asset_type": result}, nil
	})
}

// updateCapitalAssetTypeInput identifies a capital asset type and gives its new name.
type updateCapitalAssetTypeInput struct {
	CapitalAssetTypeID string `json:"capital_asset_type_id" jsonschema:"Numeric ID from the capital asset type URL returned by list_capital_asset_types, not a capital asset ID. For example, use 42 for /capital_asset_types/42."`
	Name               string `json:"name" jsonschema:"New name for the capital asset type. Must not be blank."`
}

// registerUpdateCapitalAssetType adds update_capital_asset_type, which returns the renamed type under capital_asset_type.
func registerUpdateCapitalAssetType(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_capital_asset_type"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Rename a FreeAgent capital asset type. This takes effect immediately without confirmation. Requires Full Access.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateCapitalAssetTypeInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("capital_asset_type_id", input.CapitalAssetTypeID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := facapitalassets.UpdateType(ctx, client, input.CapitalAssetTypeID, input.Name)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"capital_asset_type": result}, nil
	})
}
