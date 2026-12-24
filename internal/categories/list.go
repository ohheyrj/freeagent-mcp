// Package categories lists and retrieves FreeAgent accounting categories and subaccounts over MCP.
package categories

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

type listInput struct {
	IncludeSubAccounts bool `json:"include_sub_accounts,omitempty" jsonschema:"Replace parent accounts with their subaccounts where available."`
}

// Register adds the read-only category tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetCategory(server, client, mu)
	registerListCategories(server, client, mu)
}

func registerListCategories(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_categories",
		Description: "List FreeAgent categories.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		result, err := facategories.List(ctx, client, facategories.ListOptions{IncludeSubAccounts: input.IncludeSubAccounts})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_categories", "outcome", "success")

		return nil, map[string]any{"categories": result}, nil
	})
}
