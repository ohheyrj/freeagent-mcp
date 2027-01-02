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

// registerListIncomeTaxReturns adds list_income_tax_returns, covering both return types.
func registerListIncomeTaxReturns(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_income_tax_returns"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List summaries of the authenticated user's UK income tax returns, both Self Assessment and Making Tax Digital (MTD), oldest first. The first call may be slower while FreeAgent prepares missing returns.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		id, err := users.CurrentID(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		result, err := tax.ListIncomeTaxReturns(ctx, client, id)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"income_tax_returns": result}, nil
	})
}
