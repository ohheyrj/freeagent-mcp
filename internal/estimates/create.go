package estimates

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// createEstimateInput describes a draft. Status is changed only by set_estimate_status.
type createEstimateInput struct {
	ContactID                   string         `json:"contact_id" jsonschema:"Numeric customer ID from list_contacts."`
	EstimateType                string         `json:"estimate_type" jsonschema:"Estimate, Quote or Proposal."`
	Reference                   string         `json:"reference" jsonschema:"Estimate reference. FreeAgent does not generate one."`
	DatedOn                     string         `json:"dated_on" jsonschema:"Estimate date in YYYY-MM-DD format."`
	Currency                    string         `json:"currency" jsonschema:"Currency code, for example GBP."`
	ProjectID                   string         `json:"project_id,omitempty" jsonschema:"Numeric project ID from list_projects."`
	Notes                       string         `json:"notes,omitempty" jsonschema:"Additional text shown on the estimate."`
	ClientContactName           string         `json:"client_contact_name,omitempty"`
	DiscountPercent             string         `json:"discount_percent,omitempty" jsonschema:"Decimal percentage as a string, for example 5.5."`
	ECStatus                    string         `json:"ec_status,omitempty" jsonschema:"UK/Non-EC, EC Goods, EC Services, Reverse Charge or EC VAT MOSS. Reverse Charge requires a date from 2021-01-01."`
	PlaceOfSupply               string         `json:"place_of_supply,omitempty" jsonschema:"Applies when ec_status is EC VAT MOSS."`
	IncludeSalesTaxOnTotalValue *bool          `json:"include_sales_tax_on_total_value,omitempty" jsonschema:"Defaults to true in FreeAgent."`
	EstimateItems               []newItemInput `json:"estimate_items,omitempty" jsonschema:"Lines to create with the estimate. Use create_estimate_item to add more later."`
}

func (in createEstimateInput) options(client *freeagent.Client) (faestimates.CreateOptions, error) {
	opts := faestimates.CreateOptions{
		EstimateType:                in.EstimateType,
		Status:                      "Draft",
		Reference:                   in.Reference,
		DatedOn:                     in.DatedOn,
		Currency:                    in.Currency,
		Notes:                       in.Notes,
		ClientContactName:           in.ClientContactName,
		ECStatus:                    in.ECStatus,
		PlaceOfSupply:               in.PlaceOfSupply,
		IncludeSalesTaxOnTotalValue: in.IncludeSalesTaxOnTotalValue,
	}
	if err := ids.ValidatePositive("contact_id", in.ContactID); err != nil {
		return opts, err
	}
	opts.ContactURL = client.ResourceURL("/contacts/" + in.ContactID)
	var err error
	if opts.ProjectURL, err = inputs.URL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return opts, err
	}
	if opts.DiscountPercent, err = inputs.Decimal("discount_percent", in.DiscountPercent); err != nil {
		return opts, err
	}
	for i, line := range in.EstimateItems {
		item, err := line.options()
		if err != nil {
			return opts, fmt.Errorf("estimate item %d: %w", i+1, err)
		}
		opts.EstimateItems = append(opts.EstimateItems, item)
	}
	return opts, nil
}

// registerCreateEstimate adds create_estimate. FreeAgent may return only the new estimate's URL.
func registerCreateEstimate(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_estimate"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a draft FreeAgent estimate, quote or proposal immediately. Does not email the customer. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createEstimateInput) (*mcp.CallToolResult, any, error) {
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		resolved := make(map[string]string)
		for i, line := range input.EstimateItems {
			if line.CategoryCode == "" {
				continue
			}
			if _, ok := resolved[line.CategoryCode]; !ok {
				url, err := categories.ResolveURL(ctx, client, line.CategoryCode)
				if err != nil {
					return nil, nil, fmt.Errorf("estimate item %d: %w", i+1, err)
				}
				resolved[line.CategoryCode] = url
			}
			opts.EstimateItems[i].CategoryURL = resolved[line.CategoryCode]
		}
		estimate, err := faestimates.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"estimate": estimate}, nil
	})
}
