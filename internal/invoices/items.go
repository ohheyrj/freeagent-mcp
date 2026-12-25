package invoices

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"

	"freeagent-mcp/internal/ids"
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

var invoiceDecimal = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// invoiceNumber preserves decimal precision and omits unspecified SDK fields.
func invoiceNumber(name, s string) (json.Number, error) {
	if s != "" && !invoiceDecimal.MatchString(s) {
		return "", fmt.Errorf("%s must be a decimal string", name)
	}
	return json.Number(s), nil
}

// invoiceURL converts an optional resource ID using the configured FreeAgent environment.
func invoiceURL(client *freeagent.Client, field, path, id string) (string, error) {
	if id == "" {
		return "", nil
	}
	if err := ids.ValidatePositive(field, id); err != nil {
		return "", err
	}
	return client.ResourceURL(path + id), nil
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
	if _, err := invoiceNumber("quantity", item.Quantity); err != nil {
		return item, err
	}
	if _, err := invoiceNumber("price", item.Price); err != nil {
		return item, err
	}
	var err error
	if item.ProjectURL, err = invoiceURL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return item, err
	}
	if item.StockItemURL, err = invoiceURL(client, "stock_item_id", "/stock_items/", in.StockItemID); err != nil {
		return item, err
	}
	if item.SalesTaxRate, err = invoiceNumber("sales_tax_rate", in.SalesTaxRate); err != nil {
		return item, err
	}
	item.SecondSalesTaxRate, err = invoiceNumber("second_sales_tax_rate", in.SecondSalesTaxRate)
	return item, err
}
