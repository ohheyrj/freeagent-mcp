package invoices

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// invoiceItemInput keeps money and tax rates as decimal strings at the MCP boundary.
type invoiceItemInput struct {
	Description          string `json:"description"`
	ItemType             string `json:"item_type,omitempty" jsonschema:"Hours, Days, Weeks, Months, Years, Products, Services, Training, Expenses, Comment, Bills, Discount, Credit, VAT or Stock. Omit for no unit."`
	Quantity             string `json:"quantity,omitempty" jsonschema:"Decimal string. Defaults to 1 for priced lines."`
	Price                string `json:"price,omitempty" jsonschema:"Unit price as a decimal string. Only time-based lines and comments can omit this."`
	Position             *int   `json:"position,omitempty"`
	CategoryCode         string `json:"category_code,omitempty" jsonschema:"Nominal code from the default list_categories results. Keep leading zeros."`
	StockItemID          string `json:"stock_item_id,omitempty" jsonschema:"Required for Stock lines."`
	ProjectID            string `json:"project_id,omitempty"`
	SalesTaxRate         string `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate   string `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus       string `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus string `json:"second_sales_tax_status,omitempty"`
}

// item converts a custom line. Category lookup is deferred until the client is locked.
func (in invoiceItemInput) item(client *freeagent.Client) (fainvoices.InvoiceItem, error) {
	item := fainvoices.InvoiceItem{
		Description:          in.Description,
		ItemType:             in.ItemType,
		Quantity:             in.Quantity,
		Price:                in.Price,
		SalesTaxStatus:       in.SalesTaxStatus,
		SecondSalesTaxStatus: in.SecondSalesTaxStatus,
	}
	if item.Quantity == "" && item.ItemType != "Comment" {
		item.Quantity = "1"
	}
	if in.Position != nil {
		item.Position = json.Number(strconv.Itoa(*in.Position))
	}
	if _, err := inputs.Decimal("quantity", item.Quantity); err != nil {
		return item, err
	}
	if _, err := inputs.Decimal("price", item.Price); err != nil {
		return item, err
	}
	var err error
	if item.ProjectURL, err = inputs.URL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return item, err
	}
	if item.StockItemURL, err = inputs.URL(client, "stock_item_id", "/stock_items/", in.StockItemID); err != nil {
		return item, err
	}
	if item.SalesTaxRate, err = inputs.Decimal("sales_tax_rate", in.SalesTaxRate); err != nil {
		return item, err
	}
	item.SecondSalesTaxRate, err = inputs.Decimal("second_sales_tax_rate", in.SecondSalesTaxRate)
	return item, err
}

// itemChange adds a line without an ID, or edits or removes the line identified by InvoiceItemID.
type itemChange struct {
	InvoiceItemID        *string `json:"invoice_item_id,omitempty" jsonschema:"Numeric ID from the invoice item's URL. Required to edit or delete an existing line."`
	Delete               bool    `json:"delete,omitempty" jsonschema:"Remove this line. Supply only invoice_item_id alongside delete."`
	Description          *string `json:"description,omitempty" jsonschema:"Required for new lines."`
	ItemType             *string `json:"item_type,omitempty" jsonschema:"Hours, Days, Weeks, Months, Years, Products, Services, Training, Expenses, Comment, Bills, Discount, Credit, VAT or Stock."`
	Quantity             *string `json:"quantity,omitempty" jsonschema:"Decimal string. Defaults to 1 for new priced lines."`
	Price                *string `json:"price,omitempty" jsonschema:"Unit price as a decimal string. Required for new lines, except time-based lines and comments."`
	Position             *int    `json:"position,omitempty"`
	CategoryCode         *string `json:"category_code,omitempty" jsonschema:"Nominal code from the default list_categories results. Keep leading zeros."`
	StockItemID          *string `json:"stock_item_id,omitempty" jsonschema:"Numeric stock item ID. Required for new Stock lines."`
	ProjectID            *string `json:"project_id,omitempty" jsonschema:"Numeric project ID."`
	SalesTaxRate         *string `json:"sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string."`
	SecondSalesTaxRate   *string `json:"second_sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string."`
	SalesTaxStatus       *string `json:"sales_tax_status,omitempty" jsonschema:"TAXABLE or EXEMPT."`
	SecondSalesTaxStatus *string `json:"second_sales_tax_status,omitempty" jsonschema:"TAXABLE or EXEMPT."`
}

// options converts one line change. Category lookup is deferred until the client is locked.
func (in itemChange) options(client *freeagent.Client) (fainvoices.InvoiceItemUpdate, error) {
	var line fainvoices.InvoiceItemUpdate
	if in.InvoiceItemID != nil {
		if err := ids.ValidatePositive("invoice_item_id", *in.InvoiceItemID); err != nil {
			return line, err
		}
		id, err := strconv.Atoi(*in.InvoiceItemID)
		if err != nil {
			return line, errors.New("invoice_item_id is too large")
		}
		line.ID = id
	}
	if in.Delete {
		if in.InvoiceItemID == nil {
			return line, errors.New("invoice_item_id is required to delete a line")
		}
		if in != (itemChange{InvoiceItemID: in.InvoiceItemID, Delete: true}) {
			return line, errors.New("cannot edit and delete the same line")
		}
		line.Destroy = 1
		return line, nil
	}
	if in.CategoryCode != nil && strings.TrimSpace(*in.CategoryCode) == "" {
		return line, errors.New("category_code must not be empty")
	}
	if in.InvoiceItemID == nil && in.Quantity == nil && (in.ItemType == nil || *in.ItemType != "Comment") {
		in.Quantity = new("1")
	}
	if _, err := inputs.OptionalDecimal("quantity", in.Quantity); err != nil {
		return line, err
	}
	if _, err := inputs.OptionalDecimal("price", in.Price); err != nil {
		return line, err
	}
	line.Description = in.Description
	line.ItemType = in.ItemType
	line.Quantity = in.Quantity
	line.Price = in.Price
	line.SalesTaxStatus = in.SalesTaxStatus
	line.SecondSalesTaxStatus = in.SecondSalesTaxStatus
	if in.Position != nil {
		line.Position = new(json.Number(strconv.Itoa(*in.Position)))
	}
	var err error
	if line.StockItemURL, err = inputs.OptionalURL(client, "stock_item_id", "/stock_items/", in.StockItemID); err != nil {
		return line, err
	}
	if line.ProjectURL, err = inputs.OptionalURL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return line, err
	}
	if line.SalesTaxRate, err = inputs.OptionalDecimal("sales_tax_rate", in.SalesTaxRate); err != nil {
		return line, err
	}
	line.SecondSalesTaxRate, err = inputs.OptionalDecimal("second_sales_tax_rate", in.SecondSalesTaxRate)
	return line, err
}

// categoryLookup caches category URLs by nominal code for a single invoice write.
type categoryLookup map[string]string

// resolve returns the category URL for code. The caller must hold the client mutex.
func (lookup categoryLookup) resolve(ctx context.Context, client *freeagent.Client, code string) (string, error) {
	if url, ok := lookup[code]; ok {
		return url, nil
	}
	url, err := categories.ResolveURL(ctx, client, code)
	if err != nil {
		return "", err
	}
	lookup[code] = url
	return url, nil
}
