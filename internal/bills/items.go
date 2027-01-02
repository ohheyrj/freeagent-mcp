package bills

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"freeagent-mcp/internal/inputs"

	"github.com/ohheyrj/go-freeagent"
	fabills "github.com/ohheyrj/go-freeagent/bills"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

// newItemInput describes a new line using a nominal code rather than a category URL.
type newItemInput struct {
	CategoryCode string `json:"category_code" jsonschema:"Nominal code from list_categories. Preserve leading zeros."`
	itemFields
}

// itemChange adds a line without an ID, or edits or removes a line identified by BillItemID.
type itemChange struct {
	BillItemID   *string `json:"bill_item_id,omitempty" jsonschema:"Numeric ID from the bill item's URL. Required to edit or delete an existing line."`
	Delete       bool    `json:"delete,omitempty" jsonschema:"Remove this line. Supply only bill_item_id alongside delete."`
	CategoryCode *string `json:"category_code,omitempty" jsonschema:"Nominal code from list_categories. Required for new lines."`
	itemFields
}

// itemFields holds optional line values shared by creation and partial updates.
type itemFields struct {
	Description           *string `json:"description,omitempty"`
	TotalValue            *string `json:"total_value,omitempty" jsonschema:"Decimal string. New lines require total_value or total_value_ex_tax."`
	TotalValueExTax       *string `json:"total_value_ex_tax,omitempty" jsonschema:"Decimal string excluding tax."`
	ManualSalesTaxAmount  *string `json:"manual_sales_tax_amount,omitempty"`
	SalesTaxRate          *string `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate    *string `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus        *string `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus  *string `json:"second_sales_tax_status,omitempty"`
	Unit                  *string `json:"unit,omitempty"`
	Quantity              *string `json:"quantity,omitempty"`
	StockItemID           *string `json:"stock_item_id,omitempty"`
	StockAlteringQuantity *string `json:"stock_altering_quantity,omitempty"`
	ProjectID             *string `json:"project_id,omitempty"`
}

// options validates a new line and retains its nominal code until category lookup.
func (in newItemInput) options(client *freeagent.Client) (fabills.BillItemOptions, error) {
	line, err := (itemChange{CategoryCode: &in.CategoryCode, itemFields: in.itemFields}).options(client)
	if err != nil {
		return fabills.BillItemOptions{}, err
	}
	return fabills.BillItemOptions{
		CategoryURL:           value(line.CategoryURL),
		Description:           value(line.Description),
		TotalValue:            value(line.TotalValue),
		TotalValueExTax:       value(line.TotalValueExTax),
		ManualSalesTaxAmount:  value(line.ManualSalesTaxAmount),
		SalesTaxRate:          value(line.SalesTaxRate),
		SecondSalesTaxRate:    value(line.SecondSalesTaxRate),
		SalesTaxStatus:        value(line.SalesTaxStatus),
		SecondSalesTaxStatus:  value(line.SecondSalesTaxStatus),
		Unit:                  value(line.Unit),
		Quantity:              value(line.Quantity),
		StockItemURL:          value(line.StockItemURL),
		StockAlteringQuantity: value(line.StockAlteringQuantity),
		ProjectURL:            value(line.ProjectURL),
	}, nil
}

// options builds one line change. Deletion and field edits are mutually exclusive.
func (in itemChange) options(client *freeagent.Client) (fabills.UpdateBillItemOptions, error) {
	var line fabills.UpdateBillItemOptions
	u, err := inputs.OptionalURL(client, "bill_item_id", "/bill_items/", in.BillItemID)
	if err != nil {
		return line, err
	}
	line.URL = value(u)
	if in.Delete {
		if in.BillItemID == nil {
			return line, errors.New("bill_item_id is required to delete a line")
		}
		if in.CategoryCode != nil || in.itemFields != (itemFields{}) {
			return line, errors.New("cannot edit and delete the same line")
		}
		line.Destroy = 1
		return line, nil
	}
	if in.BillItemID == nil && in.TotalValue == nil && in.TotalValueExTax == nil {
		return line, errors.New("total_value or total_value_ex_tax is required")
	}
	if in.BillItemID == nil || in.CategoryCode != nil {
		code := strings.TrimSpace(value(in.CategoryCode))
		if code == "" {
			return line, errors.New("category_code is required")
		}
		line.CategoryURL = &code
	}
	for field, amount := range map[string]*string{"total_value": in.TotalValue, "total_value_ex_tax": in.TotalValueExTax, "manual_sales_tax_amount": in.ManualSalesTaxAmount} {
		if _, err := inputs.OptionalDecimal(field, amount); err != nil {
			return line, err
		}
	}
	line.Description = in.Description
	line.TotalValue = in.TotalValue
	line.TotalValueExTax = in.TotalValueExTax
	line.ManualSalesTaxAmount = in.ManualSalesTaxAmount
	line.SalesTaxStatus = in.SalesTaxStatus
	line.SecondSalesTaxStatus = in.SecondSalesTaxStatus
	line.Unit = in.Unit
	line.Quantity = in.Quantity
	line.StockAlteringQuantity = in.StockAlteringQuantity
	if line.ProjectURL, err = inputs.OptionalURL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return line, err
	}
	if line.StockItemURL, err = inputs.OptionalURL(client, "stock_item_id", "/stock_items/", in.StockItemID); err != nil {
		return line, err
	}
	if line.SalesTaxRate, err = inputs.OptionalDecimal("sales_tax_rate", in.SalesTaxRate); err != nil {
		return line, err
	}
	line.SecondSalesTaxRate, err = inputs.OptionalDecimal("second_sales_tax_rate", in.SecondSalesTaxRate)
	return line, err
}

// categoryLookup caches the default category list for a single bill write.
type categoryLookup map[string]string

// resolve replaces a supplied nominal code with its category URL. The caller must hold the client mutex.
func (lookup categoryLookup) resolve(ctx context.Context, client *freeagent.Client, code *string) error {
	if code == nil {
		return nil
	}
	if len(lookup) == 0 {
		groups, err := facategories.List(ctx, client, facategories.ListOptions{})
		if err != nil {
			return fmt.Errorf("list categories: %w", err)
		}
		for _, group := range [][]facategories.Category{groups.AdminExpenses, groups.CostOfSales, groups.Income, groups.General} {
			for _, cat := range group {
				if cat.URL != "" {
					lookup[cat.NominalCode] = cat.URL
				}
			}
		}
	}
	url := lookup[*code]
	if url == "" {
		return fmt.Errorf("no category URL found for nominal code %q", *code)
	}
	*code = url
	return nil
}
