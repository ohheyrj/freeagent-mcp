package pricelistitems

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapricelistitems "github.com/ohheyrj/go-freeagent/pricelistitems"
)

type createPriceListItemInput struct {
	Code               string `json:"code" jsonschema:"Short code identifying the item."`
	Quantity           string `json:"quantity" jsonschema:"Default quantity as a decimal string."`
	ItemType           string `json:"item_type" jsonschema:"Hours, Days, Weeks, Months, Years, Products, Services, Training, Expenses, Comment, Bills, Discount, Credit, VAT or Stock."`
	Description        string `json:"description"`
	Price              string `json:"price" jsonschema:"Unit price as a decimal string."`
	VATStatus          string `json:"vat_status,omitempty" jsonschema:"UK accounts only: out_of_scope, reduced, standard or zero. Defaults to out_of_scope."`
	SalesTaxRate       string `json:"sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string. Universal and US accounts only."`
	SecondSalesTaxRate string `json:"second_sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string. Universal accounts only."`
	CategoryCode       string `json:"category_code,omitempty" jsonschema:"Income nominal code from the default list_categories results. Keep leading zeros."`
	StockItemID        string `json:"stock_item_id,omitempty" jsonschema:"Numeric stock item ID, for Stock items."`
}

// options converts the input. Category lookup is deferred until the client is locked.
func (in createPriceListItemInput) options(client *freeagent.Client) (fapricelistitems.CreateOptions, error) {
	opts := fapricelistitems.CreateOptions{
		Code:               in.Code,
		Quantity:           in.Quantity,
		ItemType:           in.ItemType,
		Description:        in.Description,
		Price:              in.Price,
		VATStatus:          in.VATStatus,
		SalesTaxRate:       in.SalesTaxRate,
		SecondSalesTaxRate: in.SecondSalesTaxRate,
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"quantity", in.Quantity}, {"price", in.Price},
		{"sales_tax_rate", in.SalesTaxRate}, {"second_sales_tax_rate", in.SecondSalesTaxRate},
	} {
		if _, err := inputs.Decimal(field.name, field.value); err != nil {
			return opts, err
		}
	}
	var err error
	opts.StockItemURL, err = inputs.URL(client, "stock_item_id", "/stock_items/", in.StockItemID)
	return opts, err
}

// registerCreatePriceListItem adds create_price_list_item. FreeAgent may return only the new item's URL.
func registerCreatePriceListItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_price_list_item"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a reusable FreeAgent price list item immediately. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createPriceListItemInput) (*mcp.CallToolResult, any, error) {
		opts, err := input.options(client)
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
		item, err := fapricelistitems.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"price_list_item": item}, nil
	})
}
