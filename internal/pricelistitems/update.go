package pricelistitems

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
	fapricelistitems "github.com/ohheyrj/go-freeagent/pricelistitems"
)

// updatePriceListItemInput uses pointers so omitted fields stay unchanged.
type updatePriceListItemInput struct {
	priceListItemIDInput
	Code               *string `json:"code,omitempty"`
	Quantity           *string `json:"quantity,omitempty" jsonschema:"Default quantity as a decimal string."`
	ItemType           *string `json:"item_type,omitempty" jsonschema:"Hours, Days, Weeks, Months, Years, Products, Services, Training, Expenses, Comment, Bills, Discount, Credit, VAT or Stock."`
	Description        *string `json:"description,omitempty"`
	Price              *string `json:"price,omitempty" jsonschema:"Unit price as a decimal string."`
	VATStatus          *string `json:"vat_status,omitempty" jsonschema:"UK accounts only: out_of_scope, reduced, standard or zero."`
	SalesTaxRate       *string `json:"sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string. Universal and US accounts only."`
	SecondSalesTaxRate *string `json:"second_sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string. Universal accounts only."`
	CategoryCode       *string `json:"category_code,omitempty" jsonschema:"Income nominal code from the default list_categories results. Keep leading zeros."`
	StockItemID        *string `json:"stock_item_id,omitempty" jsonschema:"Numeric stock item ID, for Stock items."`
}

// options converts the supplied fields. Category lookup is deferred until the client is locked.
func (in updatePriceListItemInput) options(client *freeagent.Client) (fapricelistitems.UpdateOptions, error) {
	opts := fapricelistitems.UpdateOptions{
		Code:               in.Code,
		Quantity:           in.Quantity,
		ItemType:           in.ItemType,
		Description:        in.Description,
		Price:              in.Price,
		VATStatus:          in.VATStatus,
		SalesTaxRate:       in.SalesTaxRate,
		SecondSalesTaxRate: in.SecondSalesTaxRate,
	}
	if in.CategoryCode != nil && *in.CategoryCode == "" {
		return opts, errors.New("category_code cannot be empty")
	}
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"quantity", in.Quantity}, {"price", in.Price},
		{"sales_tax_rate", in.SalesTaxRate}, {"second_sales_tax_rate", in.SecondSalesTaxRate},
	} {
		if _, err := inputs.OptionalDecimal(field.name, field.value); err != nil {
			return opts, err
		}
	}
	var err error
	opts.StockItemURL, err = inputs.OptionalURL(client, "stock_item_id", "/stock_items/", in.StockItemID)
	return opts, err
}

// registerUpdatePriceListItem adds update_price_list_item.
func registerUpdatePriceListItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_price_list_item"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent price list item immediately. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updatePriceListItemInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("price_list_item_id", input.PriceListItemID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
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
		if err := fapricelistitems.Update(ctx, client, input.PriceListItemID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "price_list_item_id": input.PriceListItemID}, nil
	})
}
