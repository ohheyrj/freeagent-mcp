package estimates

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// newItemInput describes a new line for create_estimate and create_estimate_item.
type newItemInput struct {
	ItemType           string `json:"item_type" jsonschema:"Hours, Days, Weeks, Months, Years, -no unit-, Products, Services, Training, Expenses, Comments, Bills, Discount or Credit."`
	Description        string `json:"description"`
	Price              string `json:"price" jsonschema:"Unit price as a decimal string. Use 0 for comments."`
	Quantity           string `json:"quantity,omitempty" jsonschema:"Decimal string."`
	Position           int    `json:"position,omitempty" jsonschema:"Line position, starting at 1. Omit to let FreeAgent choose."`
	CategoryCode       string `json:"category_code,omitempty" jsonschema:"Nominal code from the default list_categories results. Keep leading zeros."`
	SalesTaxStatus     string `json:"sales_tax_status,omitempty" jsonschema:"TAXABLE or EXEMPT."`
	SalesTaxRate       string `json:"sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string, for example 20."`
	SecondSalesTaxRate string `json:"second_sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string. Universal accounts only."`
}

// options converts a line. Category lookup is deferred until the client is locked.
func (in newItemInput) options() (faestimates.CreateItemOptions, error) {
	opts := faestimates.CreateItemOptions{
		Position:       in.Position,
		ItemType:       in.ItemType,
		Description:    in.Description,
		Quantity:       in.Quantity,
		Price:          in.Price,
		SalesTaxStatus: in.SalesTaxStatus,
	}
	// The SDK requires a price but does not check that either value is a decimal.
	if _, err := inputs.Decimal("price", in.Price); err != nil {
		return opts, err
	}
	if _, err := inputs.Decimal("quantity", in.Quantity); err != nil {
		return opts, err
	}
	var err error
	if opts.SalesTaxRate, err = inputs.Decimal("sales_tax_rate", in.SalesTaxRate); err != nil {
		return opts, err
	}
	opts.SecondSalesTaxRate, err = inputs.Decimal("second_sales_tax_rate", in.SecondSalesTaxRate)
	return opts, err
}

type createEstimateItemInput struct {
	estimateIDInput
	newItemInput
}

// registerCreateEstimateItem adds create_estimate_item. FreeAgent may return only the new line's URL.
func registerCreateEstimateItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_estimate_item"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Add a line to a FreeAgent estimate immediately. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createEstimateItemInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options()
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if input.CategoryCode != "" {
			if opts.CategoryURL, err = categories.ResolveURL(ctx, client, input.CategoryCode); err != nil {
				return nil, nil, err
			}
		}
		item, err := faestimates.CreateItem(ctx, client, input.EstimateID, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"estimate_item": item}, nil
	})
}
