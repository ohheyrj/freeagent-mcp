package invoices

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

type setInvoiceStatusInput struct {
	getInput
	Status string `json:"status" jsonschema:"mark_as_sent issues the invoice or reopens a cancelled one. mark_as_draft returns it to draft. mark_as_cancelled writes off a sent, overdue invoice as unpaid."`
}

// registerSetInvoiceStatus adds set_invoice_status. Scheduling is rejected because
// it can send email. Marking as sent is refused while automatic emails are enabled.
func registerSetInvoiceStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_invoice_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark a FreeAgent invoice as sent, draft or cancelled immediately. Only records the status and does not email the invoice. Refuses to mark an invoice as sent if automatic emails are enabled on it. Scheduling is not supported.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input setInvoiceStatusInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}
		status := fainvoices.InvoiceStatus(input.Status)
		switch status {
		case fainvoices.MarkAsSent, fainvoices.MarkAsDraft, fainvoices.MarkAsCancelled:
		default:
			return nil, nil, errors.New("status must be mark_as_sent, mark_as_draft or mark_as_cancelled")
		}
		mu.Lock()
		defer mu.Unlock()
		if status == fainvoices.MarkAsSent {
			invoice, err := fainvoices.Get(ctx, client, input.InvoiceID)
			if err != nil {
				return nil, nil, err
			}
			if invoice.SendNewInvoiceEmails || invoice.SendReminderEmails || invoice.SendThankYouEmails {
				return nil, nil, errors.New("automatic emails are enabled on this invoice, so marking it as sent could email the customer. Turn them off in FreeAgent first")
			}
		}
		if err := fainvoices.SetStatus(ctx, client, input.InvoiceID, status); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "invoice_id": input.InvoiceID, "status": status}, nil
	})
}
