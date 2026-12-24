package accounting

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faaccounting "github.com/ohheyrj/go-freeagent/accounting"
)

func registerGetProfitAndLoss(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_profit_and_loss"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the profit and loss for the business.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faaccounting.GetProfitAndLossSummary(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"profit_and_loss_summary": result}, nil
	})
}
