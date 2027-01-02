package categories

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

// createCategoryInput matches facategories.CreateOptions field for field so that it converts directly.
type createCategoryInput struct {
	Description      string             `json:"description" jsonschema:"Category name shown in FreeAgent."`
	NominalCode      string             `json:"nominal_code" jsonschema:"Unused three-digit code, keeping leading zeros. Allowed ranges: income 001-049, cost_of_sales 096-199, admin_expenses 200-399, current_assets 671-720, liabilities 731-780, equities 921-960."`
	CategoryGroup    facategories.Group `json:"category_group" jsonschema:"income, cost_of_sales, admin_expenses, current_assets, liabilities or equities."`
	TaxReportingName string             `json:"tax_reporting_name,omitempty" jsonschema:"Statutory accounts reporting key, for example purchases or debtors. Valid keys depend on company type and group. Not for income or equities."`
	AllowableForTax  *bool              `json:"allowable_for_tax,omitempty" jsonschema:"Whether the cost is tax deductible. Only for cost_of_sales and admin_expenses."`
	AutoSalesTaxRate string             `json:"auto_sales_tax_rate,omitempty" jsonschema:"Outside of the scope of VAT, Zero rate, Reduced rate or Standard rate. Only for cost_of_sales and admin_expenses. FreeAgent defaults to Standard rate."`
}

// registerCreateCategory adds create_category. FreeAgent may return only the new category's URL.
func registerCreateCategory(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_category"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a FreeAgent accounting category. Takes effect immediately.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createCategoryInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		category, err := facategories.Create(ctx, client, facategories.CreateOptions(input))
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"category": category}, nil
	})
}
