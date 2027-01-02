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

// createBillInput requires supplier and date details plus 1–40 new lines.
type createBillInput struct {
	ContactID string         `json:"contact_id" jsonschema:"Numeric supplier ID from list_contacts."`
	Reference string         `json:"reference" jsonschema:"Supplier's bill reference."`
	DatedOn   string         `json:"dated_on" jsonschema:"Bill date in YYYY-MM-DD format."`
	DueOn     string         `json:"due_on" jsonschema:"Payment due date in YYYY-MM-DD format."`
	BillItems []newItemInput `json:"bill_items" jsonschema:"Between 1 and 40 bill lines."`
	billFields
}

// registerCreateBill adds create_bill. FreeAgent may return only the new bill's URL.
func registerCreateBill(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_bill"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a supplier bill in FreeAgent immediately, with 1 to 40 line items and an optional attachment.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createBillInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("contact_id", input.ContactID); err != nil {
			return nil, nil, err
		}
		if len(input.BillItems) < 1 || len(input.BillItems) > 40 {
			return nil, nil, fmt.Errorf("a bill requires between 1 and 40 bill items")
		}
		fields, err := input.billFields.options(client)
		if err != nil {
			return nil, nil, err
		}
		opts := fabills.CreateOptions{
			ContactURL:             client.ResourceURL("/contacts/" + input.ContactID),
			Reference:              input.Reference,
			DatedOn:                input.DatedOn,
			DueOn:                  input.DueOn,
			PaymentReference:       value(fields.PaymentReference),
			Currency:               value(fields.Currency),
			ExchangeRate:           value(fields.ExchangeRate),
			InputTotalValuesIncTax: fields.InputTotalValuesIncTax,
			IsPaidByHirePurchase:   value(fields.IsPaidByHirePurchase),
			ECStatus:               value(fields.ECStatus),
			Comments:               value(fields.Comments),
			ProjectURL:             value(fields.ProjectURL),
			PropertyURL:            value(fields.PropertyURL),
			RebillType:             value(fields.RebillType),
			RebillFactor:           value(fields.RebillFactor),
			Recurring:              value(fields.Recurring),
			RecurringEndDate:       value(fields.RecurringEndDate),
			Attachment:             fields.Attachment,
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
		for i := range opts.BillItems {
			if err := lookup.resolve(ctx, client, &opts.BillItems[i].CategoryURL); err != nil {
				return nil, nil, err
			}
		}
		bill, err := fabills.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"bill": bill}, nil
	})
}
