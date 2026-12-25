package payroll

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapayroll "github.com/ohheyrj/go-freeagent/payroll"
)

// setPayrollPaymentStatusInput identifies a payroll payment by tax year and due date.
type setPayrollPaymentStatusInput struct {
	Year        int    `json:"year" jsonschema:"Four-digit ending year of the UK tax year. For example, use 2026 for the 2025/26 tax year."`
	PaymentDate string `json:"payment_date" jsonschema:"Payment due date in YYYY-MM-DD format."`
	Status      string `json:"status" jsonschema:"Payment action: mark_as_paid or mark_as_unpaid."`
}

// registerSetPayrollPaymentStatus adds the set_payroll_payment_status tool.
// It returns confirmation without exposing the updated payroll data.
func registerSetPayrollPaymentStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_payroll_payment_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark a UK payroll payment as paid or unpaid in FreeAgent. This changes the payment record immediately without asking for confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input setPayrollPaymentStatusInput) (*mcp.CallToolResult, any, error) {
		status := fapayroll.PaymentStatus(strings.ToLower(input.Status))
		mu.Lock()
		defer mu.Unlock()

		_, err := fapayroll.SetPaymentStatus(
			ctx,
			client,
			input.Year,
			input.PaymentDate,
			status,
		)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{
			"updated":      true,
			"year":         input.Year,
			"payment_date": input.PaymentDate,
			"action":       status,
		}, nil
	})
}
