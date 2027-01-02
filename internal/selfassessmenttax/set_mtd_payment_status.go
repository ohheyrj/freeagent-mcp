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

// registerSetMTDPaymentStatus adds set_mtd_income_tax_payment_status.
func registerSetMTDPaymentStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_mtd_income_tax_payment_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark one payment on the authenticated user's Making Tax Digital (MTD) income tax return as paid or unpaid in FreeAgent. Get the dates from get_mtd_income_tax_return. This immediately changes FreeAgent's record only, without confirmation. It does not pay HMRC.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input paymentStatusInput) (*mcp.CallToolResult, any, error) {
		status, err := input.action()
		if err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		id, err := users.CurrentID(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		result, err := tax.SetMTDIncomeTaxPaymentStatus(ctx, client, id, input.PeriodEndsOn, input.PaymentDate, status)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"mtd_income_tax_return": result}, nil
	})
}
