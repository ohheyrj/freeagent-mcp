package vatreturns

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatax "github.com/ohheyrj/go-freeagent/tax"
)

type setPaymentStatusInput struct {
	PeriodEndsOn string `json:"period_ends_on" jsonschema:"Period end date in YYYY-MM-DD format, from list_vat_returns. This is not the payment date."`
	PaymentDate  string `json:"payment_date" jsonschema:"The payment's due_on date in YYYY-MM-DD format, from get_vat_return."`
	Status       string `json:"status" jsonschema:"Payment action: mark_as_paid or mark_as_unpaid."`
}

// registerSetPaymentStatus adds set_vat_return_payment_status.
func registerSetPaymentStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_vat_return_payment_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark one payment on a VAT return as paid or unpaid in FreeAgent. This immediately changes FreeAgent's record only, without confirmation. It does not pay HMRC.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input setPaymentStatusInput) (*mcp.CallToolResult, any, error) {
		status := fatax.PaymentStatus(strings.ToLower(input.Status))

		mu.Lock()
		defer mu.Unlock()

		result, err := fatax.SetVATPaymentStatus(ctx, client, input.PeriodEndsOn, input.PaymentDate, status)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"vat_return": result}, nil
	})
}
