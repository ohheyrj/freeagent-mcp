package creditnotes

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

// updateCreditNoteInput describes a partial update. CreditNoteItems changes
// individual lines rather than replacing the entire list.
type updateCreditNoteInput struct {
	getInput
	ContactID          *string      `json:"contact_id,omitempty" jsonschema:"Numeric customer ID from list_contacts."`
	DatedOn            *string      `json:"dated_on,omitempty" jsonschema:"Credit note date in YYYY-MM-DD format."`
	PaymentTermsInDays *int         `json:"payment_terms_in_days,omitempty" jsonschema:"Nonnegative number of days. Zero means due on receipt."`
	CreditNoteItems    []itemChange `json:"credit_note_items,omitempty" jsonschema:"Individual line changes, not a replacement list. Omit credit_note_item_id to add a line."`
	creditNoteFields
}

func (in updateCreditNoteInput) options(client *freeagent.Client) (facreditnotes.UpdateOptions, error) {
	opts, err := in.creditNoteFields.options(client)
	if err != nil {
		return opts, err
	}
	if opts.ContactURL, err = inputs.OptionalURL(client, "contact_id", "/contacts/", in.ContactID); err != nil {
		return opts, err
	}
	opts.DatedOn = in.DatedOn
	opts.PaymentTermsInDays = in.PaymentTermsInDays
	for i, change := range in.CreditNoteItems {
		line, err := change.options(client)
		if err != nil {
			return opts, fmt.Errorf("credit note item %d: %w", i+1, err)
		}
		opts.CreditNoteItems = append(opts.CreditNoteItems, line)
	}
	return opts, nil
}

// registerUpdateCreditNote adds update_credit_note, including changes to individual lines.
func registerUpdateCreditNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_credit_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent credit note immediately. Omitted fields stay unchanged. To remove a line, supply only credit_note_item_id and delete: true on that line. Does not send the credit note.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateCreditNoteInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("credit_note_id", input.CreditNoteID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		lookup := categoryLookup{}
		for i, line := range opts.CreditNoteItems {
			if err := lookup.resolve(ctx, client, line.CategoryURL); err != nil {
				return nil, nil, fmt.Errorf("credit note item %d: %w", i+1, err)
			}
		}
		if err := facreditnotes.Update(ctx, client, input.CreditNoteID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "credit_note_id": input.CreditNoteID}, nil
	})
}
