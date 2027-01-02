package selfassessmenttax

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/tax"
	"github.com/ohheyrj/go-freeagent/users"
)

type getMTDIncomeTaxReturnInput struct {
	PeriodEndsOn string `json:"period_ends_on" jsonschema:"UK tax year end in YYYY-MM-DD format. Use the period_ends_on value from list_mtd_income_tax_returns."`
}

// registerGetMTDIncomeTaxReturn adds get_mtd_income_tax_return.
func registerGetMTDIncomeTaxReturn(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_mtd_income_tax_return"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get one of the authenticated user's Making Tax Digital (MTD) income tax returns, including any current submission, approval and HMRC calculation.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getMTDIncomeTaxReturnInput) (*mcp.CallToolResult, any, error) {
		if err := dates.Validate("period_ends_on", input.PeriodEndsOn); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		id, err := users.CurrentID(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		result, err := tax.GetMTDIncomeTaxReturn(ctx, client, id, input.PeriodEndsOn)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"mtd_income_tax_return": result}, nil
	})
}
