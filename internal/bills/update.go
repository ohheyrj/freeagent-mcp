package bills

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabills "github.com/ohheyrj/go-freeagent/bills"
)

// updateBillInput describes a partial update. BillItems changes individual lines
// rather than replacing the entire list.
type updateBillInput struct {
	billIDInput
	ContactID *string      `json:"contact_id,omitempty" jsonschema:"Numeric supplier ID from list_contacts."`
	Reference *string      `json:"reference,omitempty"`
	DatedOn   *string      `json:"dated_on,omitempty" jsonschema:"Bill date in YYYY-MM-DD format."`
	DueOn     *string      `json:"due_on,omitempty" jsonschema:"Payment due date in YYYY-MM-DD format."`
	BillItems []itemChange `json:"bill_items,omitempty" jsonschema:"Up to 40 individual changes, not a replacement list. Omit bill_item_id to add a line."`
	billFields
}

// registerUpdateBill adds update_bill, including changes to individual bill lines.
func registerUpdateBill(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_bill"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a supplier bill immediately. Omitted fields stay unchanged. To remove a line, supply only bill_item_id and delete: true on that line.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateBillInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("bill_id", input.BillID); err != nil {
			return nil, nil, err
		}
		opts, err := input.billFields.options(client)
		if err != nil {
			return nil, nil, err
		}
		if input.ContactID != nil {
			if err := ids.ValidatePositive("contact_id", *input.ContactID); err != nil {
				return nil, nil, err
			}
			opts.ContactURL = new(client.ResourceURL("/contacts/" + *input.ContactID))
		}
		opts.Reference, opts.DatedOn, opts.DueOn = input.Reference, input.DatedOn, input.DueOn
		if len(input.BillItems) > 40 {
			return nil, nil, fmt.Errorf("a bill update accepts at most 40 bill items")
		}
		for i, item := range input.BillItems {
			line, err := item.options(client)
			if err != nil {
				return nil, nil, fmt.Errorf("bill item %d: %w", i+1, err)
			}
			opts.BillItems = append(opts.BillItems, line)
		}
		mu.Lock()
		defer mu.Unlock()
		lookup := categoryLookup{}
		for _, item := range opts.BillItems {
			if err := lookup.resolve(ctx, client, item.CategoryURL); err != nil {
				return nil, nil, err
			}
		}
		if err := fabills.Update(ctx, client, input.BillID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "bill_id": input.BillID}, nil
	})
}
