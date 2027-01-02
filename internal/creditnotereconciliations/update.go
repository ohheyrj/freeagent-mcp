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

// updateInput describes a partial update. Omitted fields stay unchanged.
type updateInput struct {
	getInput
	InvoiceID    *string `json:"invoice_id,omitempty" jsonschema:"Numeric ID of a sent invoice, from list_invoices."`
	CreditNoteID *string `json:"credit_note_id,omitempty" jsonschema:"Numeric ID of a sent credit note, from list_credit_notes."`
	GrossValue   *string `json:"gross_value,omitempty" jsonschema:"Amount to apply, including tax, as a decimal string such as 120.00."`
	DatedOn      *string `json:"dated_on,omitempty" jsonschema:"Reconciliation date in YYYY-MM-DD format."`
	ExchangeRate *string `json:"exchange_rate,omitempty" jsonschema:"Rate from the invoice currency to the company's native currency, as a decimal string."`
	Currency     *string `json:"currency,omitempty" jsonschema:"Currency code such as GBP."`
}

func (in updateInput) options(client *freeagent.Client) (fareconciliations.UpdateOptions, error) {
	opts := fareconciliations.UpdateOptions{DatedOn: in.DatedOn, Currency: in.Currency}
	var err error
	if opts.InvoiceURL, err = inputs.OptionalURL(client, "invoice_id", "/invoices/", in.InvoiceID); err != nil {
		return opts, err
	}
	if opts.CreditNoteURL, err = inputs.OptionalURL(client, "credit_note_id", "/credit_notes/", in.CreditNoteID); err != nil {
		return opts, err
	}
	if opts.GrossValue, err = inputs.OptionalDecimal("gross_value", in.GrossValue); err != nil {
		return opts, err
	}
	opts.ExchangeRate, err = inputs.OptionalDecimal("exchange_rate", in.ExchangeRate)
	return opts, err
}

// registerUpdateReconciliation adds update_credit_note_reconciliation.
func registerUpdateReconciliation(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_credit_note_reconciliation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent credit note reconciliation immediately. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("credit_note_reconciliation_id", input.ReconciliationID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := fareconciliations.Update(ctx, client, input.ReconciliationID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "credit_note_reconciliation_id": input.ReconciliationID}, nil
	})
}
