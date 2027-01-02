package creditnotereconciliations

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fareconciliations "github.com/ohheyrj/go-freeagent/creditnotereconciliations"
)

// createInput applies an amount from a credit note to an invoice.
type createInput struct {
	InvoiceID    string `json:"invoice_id" jsonschema:"Numeric ID of a sent invoice, from list_invoices."`
	CreditNoteID string `json:"credit_note_id" jsonschema:"Numeric ID of a sent credit note, from list_credit_notes."`
	GrossValue   string `json:"gross_value" jsonschema:"Amount to apply, including tax, as a decimal string such as 120.00."`
	DatedOn      string `json:"dated_on,omitempty" jsonschema:"Reconciliation date in YYYY-MM-DD format."`
	ExchangeRate string `json:"exchange_rate,omitempty" jsonschema:"Rate from the invoice currency to the company's native currency, as a decimal string."`
	Currency     string `json:"currency,omitempty" jsonschema:"Currency code such as GBP."`
}

// registerCreateReconciliation adds create_credit_note_reconciliation.
// FreeAgent may return just the new reconciliation's URL.
func registerCreateReconciliation(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_credit_note_reconciliation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Apply an amount from a credit note to an invoice in FreeAgent immediately. Both must already be marked as sent. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}
		if err := ids.ValidatePositive("credit_note_id", input.CreditNoteID); err != nil {
			return nil, nil, err
		}
		opts := fareconciliations.CreateOptions{
			InvoiceURL:    client.ResourceURL("/invoices/" + input.InvoiceID),
			CreditNoteURL: client.ResourceURL("/credit_notes/" + input.CreditNoteID),
			DatedOn:       input.DatedOn,
			Currency:      input.Currency,
		}
		var err error
		if opts.GrossValue, err = inputs.Decimal("gross_value", input.GrossValue); err != nil {
			return nil, nil, err
		}
		if opts.ExchangeRate, err = inputs.Decimal("exchange_rate", input.ExchangeRate); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := fareconciliations.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_note_reconciliation": result}, nil
	})
}
