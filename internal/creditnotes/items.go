package creditnotes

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
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

// newItemInput describes a new credit note line.
type newItemInput struct {
	Description string `json:"description"`
	itemFields
}

// itemChange adds a line without an ID, or edits or removes the line identified by CreditNoteItemID.
type itemChange struct {
	CreditNoteItemID *string `json:"credit_note_item_id,omitempty" jsonschema:"Numeric ID from the credit note item's URL. Required to edit or delete an existing line."`
	Delete           bool    `json:"delete,omitempty" jsonschema:"Remove this line. Supply only credit_note_item_id alongside delete."`
	Description      *string `json:"description,omitempty" jsonschema:"Required for new lines."`
	itemFields
}

// itemFields holds optional line values. Money and tax rates stay as decimal strings at the MCP boundary.
type itemFields struct {
	ItemType             *string `json:"item_type,omitempty" jsonschema:"Hours, Days, Weeks, Months, Years, Products, Services, Training, Expenses, Comment, Bills, Discount, Credit, VAT or Stock. Omit for no unit."`
	Quantity             *string `json:"quantity,omitempty" jsonschema:"Decimal string. Defaults to 1 for new priced lines."`
	Price                *string `json:"price,omitempty" jsonschema:"Unit price as a decimal string. Use a negative price to credit the customer, for example -25.00. Required for new lines, except time-based lines and comments."`
	Position             *int    `json:"position,omitempty"`
	CategoryCode         *string `json:"category_code,omitempty" jsonschema:"Nominal code from the default list_categories results. Keep leading zeros."`
	StockItemID          *string `json:"stock_item_id,omitempty" jsonschema:"Numeric stock item ID. Required for new Stock lines."`
	ProjectID            *string `json:"project_id,omitempty" jsonschema:"Numeric project ID."`
	SalesTaxRate         *string `json:"sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string."`
	SecondSalesTaxRate   *string `json:"second_sales_tax_rate,omitempty" jsonschema:"Decimal percentage as a string."`
	SalesTaxStatus       *string `json:"sales_tax_status,omitempty" jsonschema:"TAXABLE, EXEMPT or OUT_OF_SCOPE."`
	SecondSalesTaxStatus *string `json:"second_sales_tax_status,omitempty"`
}

// options converts a new line. CategoryURL holds the nominal code until category lookup.
func (in newItemInput) options(client *freeagent.Client) (facreditnotes.CreateItemOptions, error) {
	line, err := (itemChange{Description: &in.Description, itemFields: in.itemFields}).options(client)
	if err != nil {
		return facreditnotes.CreateItemOptions{}, err
	}
	return facreditnotes.CreateItemOptions{
		Position:             value(line.Position),
		Description:          in.Description,
		ItemType:             value(line.ItemType),
		Quantity:             value(line.Quantity),
		Price:                value(line.Price),
		SalesTaxRate:         value(line.SalesTaxRate),
		SecondSalesTaxRate:   value(line.SecondSalesTaxRate),
		SalesTaxStatus:       value(line.SalesTaxStatus),
		SecondSalesTaxStatus: value(line.SecondSalesTaxStatus),
		StockItemURL:         value(line.StockItemURL),
		CategoryURL:          value(line.CategoryURL),
		ProjectURL:           value(line.ProjectURL),
	}, nil
}

// options converts one line change. CategoryURL holds the nominal code until category lookup.
func (in itemChange) options(client *freeagent.Client) (facreditnotes.CreditNoteItemUpdate, error) {
	var line facreditnotes.CreditNoteItemUpdate
	if in.CreditNoteItemID != nil {
		if err := ids.ValidatePositive("credit_note_item_id", *in.CreditNoteItemID); err != nil {
			return line, err
		}
		id, err := strconv.Atoi(*in.CreditNoteItemID)
		if err != nil {
			return line, errors.New("credit_note_item_id is too large")
		}
		line.ID = id
	}
	if in.Delete {
		if in.CreditNoteItemID == nil {
			return line, errors.New("credit_note_item_id is required to delete a line")
		}
		if in != (itemChange{CreditNoteItemID: in.CreditNoteItemID, Delete: true}) {
			return line, errors.New("cannot edit and delete the same line")
		}
		line.Destroy = 1
		return line, nil
	}
	if in.CategoryCode != nil {
		if strings.TrimSpace(*in.CategoryCode) == "" {
			return line, errors.New("category_code must not be empty")
		}
		line.CategoryURL = new(*in.CategoryCode)
	}
	if in.CreditNoteItemID == nil && in.Quantity == nil && value(in.ItemType) != "Comment" {
		in.Quantity = new("1")
	}
	line.Description = in.Description
	line.ItemType = in.ItemType
	line.SalesTaxStatus = in.SalesTaxStatus
	line.SecondSalesTaxStatus = in.SecondSalesTaxStatus
	if in.Position != nil {
		line.Position = new(json.Number(strconv.Itoa(*in.Position)))
	}
	var err error
	if line.Quantity, err = inputs.OptionalDecimal("quantity", in.Quantity); err != nil {
		return line, err
	}
	if line.Price, err = inputs.OptionalDecimal("price", in.Price); err != nil {
		return line, err
	}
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

// categoryLookup caches category URLs by nominal code for a single credit note write.
type categoryLookup map[string]string

// resolve replaces a nominal code with its category URL. Nil and empty codes are
// ignored. The caller must hold the client mutex.
func (lookup categoryLookup) resolve(ctx context.Context, client *freeagent.Client, code *string) error {
	if value(code) == "" {
		return nil
	}
	url, ok := lookup[*code]
	if !ok {
		var err error
		if url, err = categories.ResolveURL(ctx, client, *code); err != nil {
			return err
		}
		lookup[*code] = url
	}
	*code = url
	return nil
}
