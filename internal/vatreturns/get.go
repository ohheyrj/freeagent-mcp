package vatreturns

import (
	"context"
	"freeagent-mcp/internal/dates"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatax "github.com/ohheyrj/go-freeagent/tax"
)

type getVATReturnInput struct {
	PeriodEndsOn string `json:"period_ends_on" jsonschema:"Period end date in YYYY-MM-DD format. Use the period_ends_on value from list_vat_returns."`
}

func registerGetVATReturn(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_vat_return"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a VAT return.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getVATReturnInput) (*mcp.CallToolResult, any, error) {
		if err := dates.Validate("period_ends_on", input.PeriodEndsOn); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fatax.GetVATReturn(ctx, client, input.PeriodEndsOn)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"vat_return": result}, nil
	})
}
