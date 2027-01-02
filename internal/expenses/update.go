package expenses

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faexpenses "github.com/ohheyrj/go-freeagent/expenses"
)

// updateExpenseInput describes a partial update. Pointers preserve explicit
// false, zero and empty values.
type updateExpenseInput struct {
	getExpenseInput
	UserID           *string       `json:"user_id,omitempty" jsonschema:"Numeric ID of the claimant."`
	CategoryCode     *string       `json:"category_code,omitempty" jsonschema:"Nominal code from list_categories."`
	Attachment       *receiptInput `json:"attachment,omitempty" jsonschema:"New receipt to upload."`
	DatedOn          *string       `json:"dated_on,omitempty" jsonschema:"Expense date in YYYY-MM-DD format."`
	Description      *string       `json:"description,omitempty" jsonschema:"Cannot be blank."`
	GrossValue       *string       `json:"gross_value,omitempty" jsonschema:"Signed decimal string. Use a negative amount for a payment to the claimant and a positive amount for a refund from them."`
	NativeGrossValue *string       `json:"native_gross_value,omitempty" jsonschema:"Decimal string in the company's native currency."`
	Currency         *string       `json:"currency,omitempty"`
	ProjectID        *string       `json:"project_id,omitempty" jsonschema:"Numeric project ID from list_projects."`
	ReceiptRef       *string       `json:"receipt_reference,omitempty"`

	Recurring        *string `json:"recurring,omitempty" jsonschema:"Frequency: Weekly, Two Weekly, Four Weekly, Two Monthly, Quarterly, Biannually, Annually or 2-Yearly."`
	NextRecursOn     *string `json:"next_recurs_on,omitempty" jsonschema:"Next occurrence in YYYY-MM-DD format."`
	RecurringEndDate *string `json:"recurring_end_date,omitempty" jsonschema:"Stop date in YYYY-MM-DD format."`

	SalesTaxStatus       *string `json:"sales_tax_status,omitempty" jsonschema:"TAXABLE, EXEMPT or OUT_OF_SCOPE."`
	SalesTaxRate         *string `json:"sales_tax_rate,omitempty" jsonschema:"Percentage as a decimal string."`
	SalesTaxValue        *string `json:"sales_tax_value,omitempty" jsonschema:"Decimal string."`
	NativeSalesTaxValue  *string `json:"native_sales_tax_value,omitempty" jsonschema:"Decimal string in the company's native currency."`
	ManualSalesTaxAmount *string `json:"manual_sales_tax_amount,omitempty" jsonschema:"Decimal string."`
	SecondSalesTaxStatus *string `json:"second_sales_tax_status,omitempty" jsonschema:"TAXABLE, EXEMPT or OUT_OF_SCOPE."`
	SecondSalesTaxRate   *string `json:"second_sales_tax_rate,omitempty" jsonschema:"Percentage as a decimal string."`
	ECStatus             *string `json:"ec_status,omitempty" jsonschema:"UK/Non-EC, EC Goods, EC Services or Reverse Charge."`

	RebillType        *string `json:"rebill_type,omitempty" jsonschema:"cost, markup or price."`
	RebillFactor      *string `json:"rebill_factor,omitempty" jsonschema:"Decimal string for a markup or price rebill."`
	RebillToProjectID *string `json:"rebill_to_project_id,omitempty" jsonschema:"Numeric ID of the project to rebill."`

	StockItemID           *string `json:"stock_item_id,omitempty" jsonschema:"Numeric stock item ID."`
	StockItemDescription  *string `json:"stock_item_description,omitempty"`
	StockAlteringQuantity *string `json:"stock_altering_quantity,omitempty" jsonschema:"Decimal string."`

	Mileage            *string `json:"mileage,omitempty" jsonschema:"Decimal string."`
	VehicleType        *string `json:"vehicle_type,omitempty" jsonschema:"Car, Motorcycle or Bicycle."`
	EngineType         *string `json:"engine_type,omitempty" jsonschema:"An engine type from get_mileage_settings."`
	EngineSize         *string `json:"engine_size,omitempty" jsonschema:"An engine size from get_mileage_settings."`
	ReclaimMileage     *string `json:"reclaim_mileage,omitempty" jsonschema:"0 to not reclaim mileage or 1 to reclaim it."`
	InitialRateMileage *string `json:"initial_rate_mileage,omitempty" jsonschema:"Decimal string."`
	ReclaimMileageRate *string `json:"reclaim_mileage_rate,omitempty" jsonschema:"Decimal string."`
	RebillMileageRate  *string `json:"rebill_mileage_rate,omitempty" jsonschema:"Decimal string."`
	HaveVATReceipt     *bool   `json:"have_vat_receipt,omitempty"`

	PropertyID          *string   `json:"property_id,omitempty" jsonschema:"Numeric property ID from list_properties."`
	TrackingGroupLabels *[]string `json:"tracking_group_labels,omitempty" jsonschema:"Replaces all existing labels. An empty list removes them."`
}

// options converts every field except the category, which needs a lookup.
func (in updateExpenseInput) options(client *freeagent.Client) (faexpenses.UpdateOptions, error) {
	opts := faexpenses.UpdateOptions{
		DatedOn:              in.DatedOn,
		Description:          in.Description,
		Currency:             in.Currency,
		ReceiptReference:     in.ReceiptRef,
		Recurring:            in.Recurring,
		NextRecursOn:         in.NextRecursOn,
		RecurringEndDate:     in.RecurringEndDate,
		SalesTaxStatus:       in.SalesTaxStatus,
		SecondSalesTaxStatus: in.SecondSalesTaxStatus,
		ECStatus:             in.ECStatus,
		RebillType:           in.RebillType,
		StockItemDescription: in.StockItemDescription,
		VehicleType:          in.VehicleType,
		EngineType:           in.EngineType,
		EngineSize:           in.EngineSize,
		HaveVATReceipt:       in.HaveVATReceipt,
		TrackingGroupLabels:  in.TrackingGroupLabels,
	}
	if in.NextRecursOn != nil && in.RecurringEndDate != nil && *in.NextRecursOn > *in.RecurringEndDate {
		return opts, errors.New("next_recurs_on must be on or before recurring_end_date")
	}
	var err error
	for _, ref := range []struct {
		field, path string
		id          *string
		url         **string
	}{
		{"user_id", "/users/", in.UserID, &opts.UserURL},
		{"project_id", "/projects/", in.ProjectID, &opts.ProjectURL},
		{"rebill_to_project_id", "/projects/", in.RebillToProjectID, &opts.RebillToProjectURL},
		{"stock_item_id", "/stock_items/", in.StockItemID, &opts.StockItemURL},
		{"property_id", "/properties/", in.PropertyID, &opts.PropertyURL},
	} {
		if *ref.url, err = inputs.OptionalURL(client, ref.field, ref.path, ref.id); err != nil {
			return opts, err
		}
	}
	for _, number := range []struct {
		field string
		value *string
		out   **json.Number
	}{
		{"gross_value", in.GrossValue, &opts.GrossValue},
		{"native_gross_value", in.NativeGrossValue, &opts.NativeGrossValue},
		{"sales_tax_rate", in.SalesTaxRate, &opts.SalesTaxRate},
		{"sales_tax_value", in.SalesTaxValue, &opts.SalesTaxValue},
		{"native_sales_tax_value", in.NativeSalesTaxValue, &opts.NativeSalesTaxValue},
		{"manual_sales_tax_amount", in.ManualSalesTaxAmount, &opts.ManualSalesTaxAmount},
		{"second_sales_tax_rate", in.SecondSalesTaxRate, &opts.SecondSalesTaxRate},
		{"rebill_factor", in.RebillFactor, &opts.RebillFactor},
		{"stock_altering_quantity", in.StockAlteringQuantity, &opts.StockAlteringQuantity},
		{"mileage", in.Mileage, &opts.Mileage},
		{"reclaim_mileage", in.ReclaimMileage, &opts.ReclaimMileage},
		{"initial_rate_mileage", in.InitialRateMileage, &opts.InitialRateMileage},
		{"reclaim_mileage_rate", in.ReclaimMileageRate, &opts.ReclaimMileageRate},
		{"rebill_mileage_rate", in.RebillMileageRate, &opts.RebillMileageRate},
	} {
		if *number.out, err = inputs.OptionalDecimal(number.field, number.value); err != nil {
			return opts, err
		}
	}
	opts.Attachment, err = in.Attachment.attachment()
	return opts, err
}

// registerUpdateExpense adds update_expense. The SDK rejects an empty update.
func registerUpdateExpense(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_expense"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent expense immediately without confirmation. Supply at least one field to change. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateExpenseInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("expense_id", input.ExpenseID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		if input.CategoryCode != nil && strings.TrimSpace(*input.CategoryCode) == "" {
			return nil, nil, errors.New("category_code must not be blank")
		}

		mu.Lock()
		defer mu.Unlock()

		if input.CategoryCode != nil {
			categoryURL, err := categories.ResolveURL(ctx, client, strings.TrimSpace(*input.CategoryCode))
			if err != nil {
				return nil, nil, err
			}
			opts.CategoryURL = &categoryURL
		}
		if err := faexpenses.Update(ctx, client, input.ExpenseID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "expense_id": input.ExpenseID}, nil
	})
}
