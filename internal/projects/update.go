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

// updateProjectInput describes a partial update. Nil fields stay unchanged.
type updateProjectInput struct {
	getProjectInput
	Name                               *string                   `json:"name,omitempty"`
	ContactID                          *string                   `json:"contact_id,omitempty" jsonschema:"Numeric ID from list_contacts of the contact to bill."`
	Status                             *faprojects.Status        `json:"status,omitempty" jsonschema:"Active, Completed, Cancelled or Hidden."`
	Currency                           *string                   `json:"currency,omitempty" jsonschema:"Currency code, for example GBP."`
	BudgetUnits                        *faprojects.BudgetUnits   `json:"budget_units,omitempty" jsonschema:"Hours, Days or Monetary. Monetary excludes VAT."`
	Budget                             *string                   `json:"budget,omitempty" jsonschema:"Decimal string in budget_units. Use 0 for no budget."`
	ContractPOReference                *string                   `json:"contract_po_reference,omitempty" jsonschema:"Contract or purchase order reference."`
	HoursPerDay                        *string                   `json:"hours_per_day,omitempty" jsonschema:"Decimal string, for example 7.5."`
	NormalBillingRate                  *string                   `json:"normal_billing_rate,omitempty" jsonschema:"Decimal string in the project currency, per billing_period."`
	BillingPeriod                      *faprojects.BillingPeriod `json:"billing_period,omitempty" jsonschema:"Unit for normal_billing_rate: hour or day."`
	UsesProjectInvoiceSequence         *bool                     `json:"uses_project_invoice_sequence,omitempty" jsonschema:"Number invoices separately for this project."`
	IsIR35                             *bool                     `json:"is_ir35,omitempty" jsonschema:"Whether the project falls under IR35."`
	IncludeUnbilledTimeInProfitability *bool                     `json:"include_unbilled_time_in_profitability,omitempty"`
	StartsOn                           *string                   `json:"starts_on,omitempty" jsonschema:"Start date in YYYY-MM-DD format. An empty string clears it."`
	EndsOn                             *string                   `json:"ends_on,omitempty" jsonschema:"End date in YYYY-MM-DD format. An empty string clears it."`
}

// options converts IDs and decimals, keeping omitted fields nil.
func (in updateProjectInput) options(client *freeagent.Client) (faprojects.UpdateOptions, error) {
	opts := faprojects.UpdateOptions{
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
	var err error
	if opts.ContactURL, err = inputs.OptionalURL(client, "contact_id", "/contacts/", in.ContactID); err != nil {
		return opts, err
	}
	if opts.Budget, err = inputs.OptionalDecimal("budget", in.Budget); err != nil {
		return opts, err
	}
	if opts.HoursPerDay, err = inputs.OptionalDecimal("hours_per_day", in.HoursPerDay); err != nil {
		return opts, err
	}
	opts.NormalBillingRate, err = inputs.OptionalDecimal("normal_billing_rate", in.NormalBillingRate)
	return opts, err
}

// registerUpdateProject adds update_project. The SDK rejects an update with no fields.
func registerUpdateProject(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_project"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent project immediately. Supply at least one field to change. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateProjectInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("project_id", input.ProjectID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := faprojects.Update(ctx, client, input.ProjectID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "project_id": input.ProjectID}, nil
	})
}
