package invoices

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// updateInvoiceInput describes a partial update. Email preferences are not exposed.
type updateInvoiceInput struct {
	getInput
	ContactID            *string                           `json:"contact_id,omitempty" jsonschema:"Numeric customer ID from list_contacts."`
	DatedOn              *string                           `json:"dated_on,omitempty" jsonschema:"Invoice date in YYYY-MM-DD format."`
	PaymentTermsInDays   *int                              `json:"payment_terms_in_days,omitempty" jsonschema:"Nonnegative number of days. Zero means due on receipt."`
	DueOn                *string                           `json:"due_on,omitempty" jsonschema:"Explicit due date in YYYY-MM-DD format."`
	ProjectID            *string                           `json:"project_id,omitempty" jsonschema:"Numeric project ID."`
	PropertyID           *string                           `json:"property_id,omitempty" jsonschema:"Numeric property ID."`
	Currency             *string                           `json:"currency,omitempty"`
	ClientContactName    *string                           `json:"client_contact_name,omitempty"`
	POReference          *string                           `json:"po_reference,omitempty"`
	Reference            *string                           `json:"reference,omitempty"`
	Comments             *string                           `json:"comments,omitempty"`
	InvoiceItems         []itemChange                      `json:"invoice_items,omitempty" jsonschema:"Individual line changes, not a replacement list. Omit invoice_item_id to add a line."`
	IncludeTimeslips     *string                           `json:"include_timeslips,omitempty" jsonschema:"Add unbilled project timeslips: billed_grouped_by_single_timeslip, billed_grouped_by_timeslip, billed_grouped_by_timeslip_task or billed_grouped_by_timeslip_date. The invoice must have a project."`
	IncludeExpenses      *string                           `json:"include_expenses,omitempty" jsonschema:"Add unbilled project expenses, bills and bank entries: billed_grouped_by_single_expense or billed_grouped_by_expense. The invoice must have a project."`
	IncludeEstimates     *string                           `json:"include_estimates,omitempty" jsonschema:"Add project estimates: billed_grouped_by_single_estimate or billed_grouped_by_estimate. The invoice must have a project."`
	PaymentTerms         *string                           `json:"payment_terms,omitempty"`
	BankAccountID        *string                           `json:"bank_account_id,omitempty" jsonschema:"FreeAgent account ID, not an account number."`
	PaymentMethods       *fainvoices.InvoicePaymentMethods `json:"payment_methods,omitempty"`
	DiscountPercent      *string                           `json:"discount_percent,omitempty" jsonschema:"Decimal percentage as a string, for example 5.5."`
	ExchangeRate         *string                           `json:"exchange_rate,omitempty" jsonschema:"Exchange rate as a decimal string."`
	CISRate              *string                           `json:"cis_rate,omitempty"`
	ECStatus             *string                           `json:"ec_status,omitempty"`
	PlaceOfSupply        *string                           `json:"place_of_supply,omitempty"`
	OmitHeader           *bool                             `json:"omit_header,omitempty"`
	ShowProjectName      *bool                             `json:"show_project_name,omitempty"`
	AlwaysShowBICAndIBAN *bool                             `json:"always_show_bic_and_iban,omitempty"`
}

// options converts supplied fields. Omitted fields stay nil so FreeAgent leaves them unchanged.
func (in updateInvoiceInput) options(client *freeagent.Client) (fainvoices.UpdateOptions, error) {
	opts := fainvoices.UpdateOptions{
		DatedOn:              in.DatedOn,
		DueOn:                in.DueOn,
		Currency:             in.Currency,
		ClientContactName:    in.ClientContactName,
		POReference:          in.POReference,
		Reference:            in.Reference,
		Comments:             in.Comments,
		IncludeTimeslips:     in.IncludeTimeslips,
		IncludeExpenses:      in.IncludeExpenses,
		IncludeEstimates:     in.IncludeEstimates,
		PaymentTermsInDays:   in.PaymentTermsInDays,
		PaymentTerms:         in.PaymentTerms,
		PaymentMethods:       in.PaymentMethods,
		CISRate:              in.CISRate,
		ECStatus:             in.ECStatus,
		PlaceOfSupply:        in.PlaceOfSupply,
		OmitHeader:           in.OmitHeader,
		ShowProjectName:      in.ShowProjectName,
		AlwaysShowBICAndIBAN: in.AlwaysShowBICAndIBAN,
	}
	var groupings [3]string
	for i, grouping := range []*string{in.IncludeTimeslips, in.IncludeExpenses, in.IncludeEstimates} {
		if grouping == nil {
			continue
		}
		if *grouping == "" {
			return opts, errors.New("project billing groupings must not be empty")
		}
		groupings[i] = *grouping
	}
	if err := validateGroupings(groupings[0], groupings[1], groupings[2]); err != nil {
		return opts, err
	}
	var err error
	if opts.ContactURL, err = inputs.OptionalURL(client, "contact_id", "/contacts/", in.ContactID); err != nil {
		return opts, err
	}
	if opts.ProjectURL, err = inputs.OptionalURL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return opts, err
	}
	if opts.PropertyURL, err = inputs.OptionalURL(client, "property_id", "/properties/", in.PropertyID); err != nil {
		return opts, err
	}
	if opts.BankAccountURL, err = inputs.OptionalURL(client, "bank_account_id", "/bank_accounts/", in.BankAccountID); err != nil {
		return opts, err
	}
	if opts.DiscountPercent, err = inputs.OptionalDecimal("discount_percent", in.DiscountPercent); err != nil {
		return opts, err
	}
	if opts.ExchangeRate, err = inputs.OptionalDecimal("exchange_rate", in.ExchangeRate); err != nil {
		return opts, err
	}
	for i, change := range in.InvoiceItems {
		line, err := change.options(client)
		if err != nil {
			return opts, fmt.Errorf("invoice item %d: %w", i+1, err)
		}
		opts.InvoiceItems = append(opts.InvoiceItems, line)
	}
	return opts, nil
}

// registerUpdateInvoice adds update_invoice, including changes to individual lines.
func registerUpdateInvoice(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_invoice"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent invoice immediately. Omitted fields stay unchanged. To remove a line, supply only invoice_item_id and delete: true on that line. Does not send the invoice or change its email settings. Automatic emails already enabled in FreeAgent stay enabled and may use the new details.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateInvoiceInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		lookup := categoryLookup{}
		for i, change := range input.InvoiceItems {
			if change.CategoryCode == nil {
				continue
			}
			url, err := lookup.resolve(ctx, client, *change.CategoryCode)
			if err != nil {
				return nil, nil, fmt.Errorf("invoice item %d: %w", i+1, err)
			}
			opts.InvoiceItems[i].CategoryURL = &url
		}
		if err := fainvoices.Update(ctx, client, input.InvoiceID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "invoice_id": input.InvoiceID}, nil
	})
}
