package selfassessmenttax

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/tax"
	"github.com/ohheyrj/go-freeagent/users"
)

// registerListMTDIncomeTaxReturns adds list_mtd_income_tax_returns.
func registerListMTDIncomeTaxReturns(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_mtd_income_tax_returns"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List the authenticated user's Making Tax Digital (MTD) income tax returns, including payments and submission deadlines.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		id, err := users.CurrentID(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		result, err := tax.ListMTDIncomeTaxReturns(ctx, client, id)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"mtd_income_tax_returns": result}, nil
	})
}
