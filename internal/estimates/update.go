package estimates

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// updateEstimateInput uses pointers so omitted fields differ from explicit empty or false values.
type updateEstimateInput struct {
	estimateIDInput
	ContactID                   *string `json:"contact_id,omitempty" jsonschema:"Numeric customer ID from list_contacts."`
	ProjectID                   *string `json:"project_id,omitempty" jsonschema:"Numeric project ID from list_projects."`
	EstimateType                *string `json:"estimate_type,omitempty" jsonschema:"Estimate, Quote or Proposal."`
	Reference                   *string `json:"reference,omitempty"`
	DatedOn                     *string `json:"dated_on,omitempty" jsonschema:"Estimate date in YYYY-MM-DD format."`
	Currency                    *string `json:"currency,omitempty" jsonschema:"Currency code, for example GBP."`
	Notes                       *string `json:"notes,omitempty" jsonschema:"Additional text shown on the estimate. An empty string clears it."`
	ClientContactName           *string `json:"client_contact_name,omitempty" jsonschema:"An empty string clears it."`
	DiscountPercent             *string `json:"discount_percent,omitempty" jsonschema:"Decimal percentage as a string. Use 0 to remove a discount."`
	ECStatus                    *string `json:"ec_status,omitempty" jsonschema:"UK/Non-EC, EC Goods, EC Services, Reverse Charge or EC VAT MOSS. An empty string clears it."`
	PlaceOfSupply               *string `json:"place_of_supply,omitempty" jsonschema:"Applies when ec_status is EC VAT MOSS. An empty string clears it."`
	IncludeSalesTaxOnTotalValue *bool   `json:"include_sales_tax_on_total_value,omitempty"`
}

func (in updateEstimateInput) options(client *freeagent.Client) (faestimates.UpdateOptions, error) {
	opts := faestimates.UpdateOptions{
		EstimateType:                in.EstimateType,
		Reference:                   in.Reference,
		DatedOn:                     in.DatedOn,
		Currency:                    in.Currency,
		Notes:                       in.Notes,
		ClientContactName:           in.ClientContactName,
		ECStatus:                    in.ECStatus,
		PlaceOfSupply:               in.PlaceOfSupply,
		IncludeSalesTaxOnTotalValue: in.IncludeSalesTaxOnTotalValue,
	}
	var err error
	if opts.ContactURL, err = inputs.OptionalURL(client, "contact_id", "/contacts/", in.ContactID); err != nil {
		return opts, err
	}
	if opts.ProjectURL, err = inputs.OptionalURL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return opts, err
	}
	opts.DiscountPercent, err = inputs.OptionalDecimal("discount_percent", in.DiscountPercent)
	return opts, err
}

// registerUpdateEstimate adds update_estimate.
func registerUpdateEstimate(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_estimate"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent estimate immediately. Omitted fields stay unchanged. Does not change its status or line items.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateEstimateInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := faestimates.Update(ctx, client, input.EstimateID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "estimate_id": input.EstimateID}, nil
	})
}
