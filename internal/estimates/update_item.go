package estimates

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

type estimateItemIDInput struct {
	EstimateItemID string `json:"estimate_item_id" jsonschema:"Numeric ID from the end of the item URL returned by get_estimate. Not the estimate ID."`
}

// updateEstimateItemInput uses pointers so omitted fields stay unchanged.
type updateEstimateItemInput struct {
	estimateItemIDInput
	ItemType           *string `json:"item_type,omitempty" jsonschema:"Hours, Days, Weeks, Months, Years, -no unit-, Products, Services, Training, Expenses, Comments, Bills, Discount or Credit."`
	Description        *string `json:"description,omitempty"`
	Price              *string `json:"price,omitempty" jsonschema:"Unit price as a decimal string."`
	Quantity           *string `json:"quantity,omitempty" jsonschema:"Decimal string."`
	Position           *int    `json:"position,omitempty" jsonschema:"Line position, starting at 1."`
	CategoryCode       *string `json:"category_code,omitempty" jsonschema:"Nominal code from the default list_categories results. Keep leading zeros."`
	SalesTaxStatus     *string `json:"sales_tax_status,omitempty" jsonschema:"TAXABLE or EXEMPT. An empty string clears it."`
	SalesTaxRate       *string `json:"sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string, for example 20."`
	SecondSalesTaxRate *string `json:"second_sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string. Universal accounts only."`
}

// options converts the supplied fields. Category lookup is deferred until the client is locked.
func (in updateEstimateItemInput) options() (faestimates.UpdateItemOptions, error) {
	opts := faestimates.UpdateItemOptions{
		Position:       in.Position,
		ItemType:       in.ItemType,
		Description:    in.Description,
		Quantity:       in.Quantity,
		Price:          in.Price,
		SalesTaxStatus: in.SalesTaxStatus,
	}
	if in.CategoryCode != nil && *in.CategoryCode == "" {
		return opts, errors.New("category_code cannot be empty")
	}
	// The SDK does not check that price and quantity are decimals.
	if _, err := inputs.OptionalDecimal("price", in.Price); err != nil {
		return opts, err
	}
	if _, err := inputs.OptionalDecimal("quantity", in.Quantity); err != nil {
		return opts, err
	}
	var err error
	if opts.SalesTaxRate, err = inputs.OptionalDecimal("sales_tax_rate", in.SalesTaxRate); err != nil {
		return opts, err
	}
	opts.SecondSalesTaxRate, err = inputs.OptionalDecimal("second_sales_tax_rate", in.SecondSalesTaxRate)
	return opts, err
}

// registerUpdateEstimateItem adds update_estimate_item.
func registerUpdateEstimateItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_estimate_item"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update one FreeAgent estimate line immediately. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateEstimateItemInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_item_id", input.EstimateItemID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options()
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if input.CategoryCode != nil {
			url, err := categories.ResolveURL(ctx, client, *input.CategoryCode)
			if err != nil {
				return nil, nil, err
			}
			opts.CategoryURL = &url
		}
		if err := faestimates.UpdateItem(ctx, client, input.EstimateItemID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "estimate_item_id": input.EstimateItemID}, nil
	})
}
