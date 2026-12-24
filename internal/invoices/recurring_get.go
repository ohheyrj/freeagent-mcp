package invoices

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// getRecurringInvoiceInput identifies the recurring invoice, not an invoice it generated.
type getRecurringInvoiceInput struct {
	RecurringInvoiceID string `json:"recurring_invoice_id" jsonschema:"Numeric ID from the end of the recurring invoice URL returned by list_recurring_invoices. Not a standard invoice ID or reference."`
}

// registerGetRecurringInvoice adds the read-only get_recurring_invoice tool to server.
func registerGetRecurringInvoice(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_recurring_invoice"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a recurring FreeAgent invoice.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getRecurringInvoiceInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("recurring_invoice_id", input.RecurringInvoiceID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.GetRecurring(ctx, client, input.RecurringInvoiceID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"recurring_invoice": result}, nil
	})
}
