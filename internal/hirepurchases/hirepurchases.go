// Package hirepurchases provides MCP tools for reading FreeAgent hire purchases.
package hirepurchases

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fahirepurchases "github.com/ohheyrj/go-freeagent/hirepurchases"
)

// Register adds the read-only hire purchase tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListHirePurchases(server, client, mu)
	registerGetHirePurchase(server, client, mu)
}

// registerListHirePurchases adds list_hire_purchases, which returns all pages under hire_purchases.
func registerListHirePurchases(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_hire_purchases"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent hire purchases with their associated bills and liability categories. UK companies only; requires Bills access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fahirepurchases.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"hire_purchases": result}, nil
	})
}

// getHirePurchaseInput identifies a hire purchase by its own ID, not its bill ID.
type getHirePurchaseInput struct {
	HirePurchaseID string `json:"hire_purchase_id" jsonschema:"Numeric ID from the hire purchase URL returned by list_hire_purchases, not the bill ID. For example, use 42 for /hire_purchases/42."`
}

// registerGetHirePurchase adds get_hire_purchase, which returns one hire purchase under hire_purchase.
func registerGetHirePurchase(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_hire_purchase"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent hire purchase by hire purchase ID. UK companies only; requires Bills access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getHirePurchaseInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("hire_purchase_id", input.HirePurchaseID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fahirepurchases.Get(ctx, client, input.HirePurchaseID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"hire_purchase": result}, nil
	})
}
