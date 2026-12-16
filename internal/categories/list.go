// Package categories lists FreeAgent accounting categories and subaccounts over MCP.
package categories

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type listInput struct {
	IncludeSubAccounts bool `json:"include_sub_accounts,omitempty" jsonschema:"Replace parent accounts with their subaccounts where available."`
}

// Register adds the read-only list_categories tool to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_categories",
		Description: "List FreeAgent categories.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		result, err := client.ListCategories(freeagent.ListCategoriesOptions{IncludeSubAccounts: input.IncludeSubAccounts})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_categories", "outcome", "success")

		return nil, map[string]any{"categories": result}, nil
	})
}
