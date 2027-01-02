package selfassessmenttax

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/tax"
	"github.com/ohheyrj/go-freeagent/users"
)

// paymentStatusInput identifies one payment on a Self Assessment or MTD return.
type paymentStatusInput struct {
	PeriodEndsOn string `json:"period_ends_on" jsonschema:"The return's period_ends_on date in YYYY-MM-DD format. This is not the payment date."`
	PaymentDate  string `json:"payment_date" jsonschema:"The payment's due_on date in YYYY-MM-DD format, from the return's payments."`
	Status       string `json:"status" jsonschema:"Payment action: mark_as_paid or mark_as_unpaid."`
}

// action validates every field because the user lookup would otherwise send a
// request before the SDK checks them.
func (in paymentStatusInput) action() (tax.PaymentStatus, error) {
	if err := dates.Validate("period_ends_on", in.PeriodEndsOn); err != nil {
		return "", err
	}
	if err := dates.Validate("payment_date", in.PaymentDate); err != nil {
		return "", err
	}
	switch status := tax.PaymentStatus(strings.ToLower(in.Status)); status {
	case tax.MarkAsPaid, tax.MarkAsUnpaid:
		return status, nil
	default:
		return "", errors.New("status must be mark_as_paid or mark_as_unpaid")
	}
}

// registerSetPaymentStatus adds set_self_assessment_payment_status.
func registerSetPaymentStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_self_assessment_payment_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark one payment on the authenticated user's Self Assessment return as paid or unpaid in FreeAgent. Get the dates from get_self_assessment_return. This immediately changes FreeAgent's record only, without confirmation. It does not pay HMRC.",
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
		result, err := tax.SetSelfAssessmentPaymentStatus(ctx, client, id, input.PeriodEndsOn, input.PaymentDate, status)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"self_assessment_return": result}, nil
	})
}
