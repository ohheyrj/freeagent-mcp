package categories

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

// updateCategoryInput describes a partial update. Nil fields stay unchanged.
type updateCategoryInput struct {
	NominalCode      string  `json:"nominal_code" jsonschema:"Current three-digit nominal code from list_categories, keeping leading zeros. Subaccount codes are not supported."`
	NewNominalCode   *string `json:"new_nominal_code,omitempty" jsonschema:"Replacement three-digit code within the same category group."`
	Description      *string `json:"description,omitempty" jsonschema:"Category name shown in FreeAgent."`
	TaxReportingName *string `json:"tax_reporting_name,omitempty" jsonschema:"Statutory accounts reporting key, for example purchases or debtors. Valid keys depend on company type and group. Not for income or equities."`
	AllowableForTax  *bool   `json:"allowable_for_tax,omitempty" jsonschema:"Whether the cost is tax deductible. Only for cost_of_sales and admin_expenses."`
	AutoSalesTaxRate *string `json:"auto_sales_tax_rate,omitempty" jsonschema:"Outside of the scope of VAT, Zero rate, Reduced rate or Standard rate. Only for cost_of_sales and admin_expenses."`
}

// registerUpdateCategory adds update_category. The SDK validates the code and rejects an update with no fields.
func registerUpdateCategory(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_category"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent category immediately. Only categories containing no items can be updated. Supply at least one field to change. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateCategoryInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		category, err := facategories.Update(ctx, client, input.NominalCode, facategories.UpdateOptions{
			Description:      input.Description,
			NominalCode:      input.NewNominalCode,
			TaxReportingName: input.TaxReportingName,
			AllowableForTax:  input.AllowableForTax,
			AutoSalesTaxRate: input.AutoSalesTaxRate,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"category": category}, nil
	})
}
