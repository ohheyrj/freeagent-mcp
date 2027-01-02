package projects

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faprojects "github.com/ohheyrj/go-freeagent/projects"
)

// createProjectInput requires the details FreeAgent needs for every project.
type createProjectInput struct {
	Name                               string                   `json:"name"`
	ContactID                          string                   `json:"contact_id" jsonschema:"Numeric ID from list_contacts of the contact to bill."`
	Status                             faprojects.Status        `json:"status" jsonschema:"Active, Completed, Cancelled or Hidden."`
	Currency                           string                   `json:"currency" jsonschema:"Currency code, for example GBP."`
	BudgetUnits                        faprojects.BudgetUnits   `json:"budget_units" jsonschema:"Hours, Days or Monetary. Monetary excludes VAT. Required even without a budget."`
	Budget                             string                   `json:"budget,omitempty" jsonschema:"Decimal string in budget_units. Omit or use 0 for no budget."`
	ContractPOReference                string                   `json:"contract_po_reference,omitempty" jsonschema:"Contract or purchase order reference."`
	HoursPerDay                        string                   `json:"hours_per_day,omitempty" jsonschema:"Decimal string, for example 7.5."`
	NormalBillingRate                  string                   `json:"normal_billing_rate,omitempty" jsonschema:"Decimal string in the project currency, per billing_period."`
	BillingPeriod                      faprojects.BillingPeriod `json:"billing_period,omitempty" jsonschema:"Unit for normal_billing_rate: hour or day."`
	UsesProjectInvoiceSequence         *bool                    `json:"uses_project_invoice_sequence,omitempty" jsonschema:"Number invoices separately for this project."`
	IsIR35                             *bool                    `json:"is_ir35,omitempty" jsonschema:"Whether the project falls under IR35."`
	IncludeUnbilledTimeInProfitability *bool                    `json:"include_unbilled_time_in_profitability,omitempty"`
	StartsOn                           string                   `json:"starts_on,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	EndsOn                             string                   `json:"ends_on,omitempty" jsonschema:"End date in YYYY-MM-DD format, on or after starts_on."`
}

// options converts IDs and decimals. The SDK validates the remaining fields.
func (in createProjectInput) options(client *freeagent.Client) (faprojects.CreateOptions, error) {
	opts := faprojects.CreateOptions{
		Name:                               in.Name,
		Status:                             in.Status,
		Currency:                           in.Currency,
		ContractPOReference:                in.ContractPOReference,
		BudgetUnits:                        in.BudgetUnits,
		BillingPeriod:                      in.BillingPeriod,
		UsesProjectInvoiceSequence:         in.UsesProjectInvoiceSequence,
		IsIR35:                             in.IsIR35,
		IncludeUnbilledTimeInProfitability: in.IncludeUnbilledTimeInProfitability,
		StartsOn:                           in.StartsOn,
		EndsOn:                             in.EndsOn,
	}
	if err := ids.ValidatePositive("contact_id", in.ContactID); err != nil {
		return opts, err
	}
	opts.ContactURL = client.ResourceURL("/contacts/" + in.ContactID)
	var err error
	if opts.Budget, err = inputs.Decimal("budget", in.Budget); err != nil {
		return opts, err
	}
	if opts.HoursPerDay, err = inputs.Decimal("hours_per_day", in.HoursPerDay); err != nil {
		return opts, err
	}
	opts.NormalBillingRate, err = inputs.Decimal("normal_billing_rate", in.NormalBillingRate)
	return opts, err
}

// registerCreateProject adds create_project. FreeAgent may return only the new project's URL.
func registerCreateProject(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_project"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a FreeAgent project for an existing contact. Takes effect immediately.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createProjectInput) (*mcp.CallToolResult, any, error) {
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		project, err := faprojects.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"project": project}, nil
	})
}
