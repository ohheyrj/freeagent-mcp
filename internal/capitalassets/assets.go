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

// listCapitalAssetsInput filters capital assets and optionally includes their history.
type listCapitalAssetsInput struct {
	View           string `json:"view,omitempty" jsonschema:"Filter by all, disposed or disposable. Defaults to all."`
	IncludeHistory bool   `json:"include_history,omitempty" jsonschema:"Include events such as purchase, depreciation and disposal under capital_asset_history. Defaults to false."`
}

// registerListCapitalAssets adds list_capital_assets, which returns all pages under capital_assets.
func registerListCapitalAssets(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_capital_assets"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent capital assets with their type, purchase and disposal dates and depreciation profile. Requires Banking access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listCapitalAssetsInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facapitalassets.List(ctx, client, facapitalassets.ListOptions{
			View:           input.View,
			IncludeHistory: input.IncludeHistory,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"capital_assets": result}, nil
	})
}

// getCapitalAssetInput identifies a capital asset and optionally includes its history.
type getCapitalAssetInput struct {
	CapitalAssetID string `json:"capital_asset_id" jsonschema:"Numeric ID from the capital asset URL returned by list_capital_assets. For example, use 42 for /capital_assets/42."`
	IncludeHistory bool   `json:"include_history,omitempty" jsonschema:"Include events such as purchase, depreciation and disposal under capital_asset_history. Defaults to false."`
}

// registerGetCapitalAsset adds get_capital_asset, which returns one asset under capital_asset.
func registerGetCapitalAsset(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_capital_asset"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent capital asset by ID. Requires Banking access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getCapitalAssetInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("capital_asset_id", input.CapitalAssetID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := facapitalassets.Get(ctx, client, input.CapitalAssetID, facapitalassets.GetOptions{IncludeHistory: input.IncludeHistory})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"capital_asset": result}, nil
	})
}
