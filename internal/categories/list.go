// Package categories provides MCP tools for FreeAgent categories and subaccounts.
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

// Options enables individual category writes. The zero value is read-only.
type Options struct{ Create, Update, Delete bool }

// Register adds category reads and any enabled writes. mu serialises client calls.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	if opts.Create {
		registerCreateCategory(server, client, mu)
	}
	if opts.Update {
		registerUpdateCategory(server, client, mu)
	}
	if opts.Delete {
		registerDeleteCategory(server, client, mu)
	}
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
