package creditnotes

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

// createCreditNoteInput describes a draft credit note.
type createCreditNoteInput struct {
	ContactID          string         `json:"contact_id" jsonschema:"Numeric customer ID from list_contacts."`
	DatedOn            string         `json:"dated_on" jsonschema:"Credit note date in YYYY-MM-DD format."`
	PaymentTermsInDays int            `json:"payment_terms_in_days" jsonschema:"Nonnegative number of days. Zero means due on receipt."`
	CreditNoteItems    []newItemInput `json:"credit_note_items,omitempty" jsonschema:"Credit note lines."`
	creditNoteFields
}

func (in createCreditNoteInput) options(client *freeagent.Client) (facreditnotes.CreateOptions, error) {
	var opts facreditnotes.CreateOptions
	if err := ids.ValidatePositive("contact_id", in.ContactID); err != nil {
		return opts, err
	}
	fields, err := in.creditNoteFields.options(client)
	if err != nil {
		return opts, err
	}
	opts = facreditnotes.CreateOptions{
		ContactURL:         client.ResourceURL("/contacts/" + in.ContactID),
		DatedOn:            in.DatedOn,
		PaymentTermsInDays: in.PaymentTermsInDays,
		ProjectURL:         value(fields.ProjectURL),
		PropertyURL:        value(fields.PropertyURL),
		Reference:          value(fields.Reference),
		DueOn:              value(fields.DueOn),
		Currency:           value(fields.Currency),
		PaymentTerms:       value(fields.PaymentTerms),
		BankAccountURL:     value(fields.BankAccountURL),
		ClientContactName:  value(fields.ClientContactName),
		POReference:        value(fields.POReference),
		Comments:           value(fields.Comments),
		OmitHeader:         fields.OmitHeader,
		ShowProjectName:    fields.ShowProjectName,
		DiscountPercent:    value(fields.DiscountPercent),
		ExchangeRate:       value(fields.ExchangeRate),
		CISRate:            value(fields.CISRate),
		ECStatus:           value(fields.ECStatus),
		PlaceOfSupply:      value(fields.PlaceOfSupply),
	}
	for i, item := range in.CreditNoteItems {
		line, err := item.options(client)
		if err != nil {
			return opts, fmt.Errorf("credit note item %d: %w", i+1, err)
		}
		opts.CreditNoteItems = append(opts.CreditNoteItems, line)
	}
	return opts, nil
}

// registerCreateCreditNote creates a draft only. FreeAgent may return just its resource URL.
func registerCreateCreditNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_credit_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a draft FreeAgent credit note immediately. Use negative line prices to credit the customer. Does not send the credit note. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createCreditNoteInput) (*mcp.CallToolResult, any, error) {
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		lookup := categoryLookup{}
		for i := range opts.CreditNoteItems {
			if err := lookup.resolve(ctx, client, &opts.CreditNoteItems[i].CategoryURL); err != nil {
				return nil, nil, fmt.Errorf("credit note item %d: %w", i+1, err)
			}
		}
		creditNote, err := facreditnotes.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_note": creditNote}, nil
	})
}
