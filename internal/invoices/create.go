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

// createInvoiceInput describes a draft. Email and delivery actions are not exposed.
type createInvoiceInput struct {
	ContactID            string                            `json:"contact_id" jsonschema:"Numeric customer ID from list_contacts."`
	DatedOn              string                            `json:"dated_on" jsonschema:"Invoice date in YYYY-MM-DD format."`
	PaymentTermsInDays   int                               `json:"payment_terms_in_days" jsonschema:"Nonnegative number of days. Zero means due on receipt."`
	DueOn                string                            `json:"due_on,omitempty" jsonschema:"Explicit due date in YYYY-MM-DD format."`
	ProjectID            string                            `json:"project_id,omitempty" jsonschema:"Numeric project ID, required for project billing."`
	PropertyID           string                            `json:"property_id,omitempty"`
	Currency             string                            `json:"currency,omitempty"`
	ClientContactName    string                            `json:"client_contact_name,omitempty"`
	POReference          string                            `json:"po_reference,omitempty"`
	Reference            string                            `json:"reference,omitempty" jsonschema:"Omit to use FreeAgent's next invoice reference."`
	Comments             string                            `json:"comments,omitempty"`
	InvoiceItems         []invoiceItemInput                `json:"invoice_items,omitempty" jsonschema:"Custom lines. Supply at least one line or a project billing option."`
	IncludeTimeslips     string                            `json:"include_timeslips,omitempty" jsonschema:"billed_grouped_by_single_timeslip, billed_grouped_by_timeslip, billed_grouped_by_timeslip_task or billed_grouped_by_timeslip_date."`
	IncludeExpenses      string                            `json:"include_expenses,omitempty" jsonschema:"billed_grouped_by_single_expense or billed_grouped_by_expense. Includes billable expenses, bills and bank entries."`
	IncludeEstimates     string                            `json:"include_estimates,omitempty" jsonschema:"billed_grouped_by_single_estimate or billed_grouped_by_estimate."`
	PaymentTerms         string                            `json:"payment_terms,omitempty"`
	BankAccountID        string                            `json:"bank_account_id,omitempty" jsonschema:"FreeAgent account ID, not an account number."`
	PaymentMethods       *fainvoices.InvoicePaymentMethods `json:"payment_methods,omitempty"`
	DiscountPercent      string                            `json:"discount_percent,omitempty" jsonschema:"Decimal percentage as a string, for example 5.5."`
	ExchangeRate         string                            `json:"exchange_rate,omitempty" jsonschema:"Exchange rate as a decimal string."`
	CISRate              string                            `json:"cis_rate,omitempty"`
	ECStatus             string                            `json:"ec_status,omitempty"`
	PlaceOfSupply        string                            `json:"place_of_supply,omitempty"`
	OmitHeader           *bool                             `json:"omit_header,omitempty"`
	ShowProjectName      *bool                             `json:"show_project_name,omitempty"`
	AlwaysShowBICAndIBAN *bool                             `json:"always_show_bic_and_iban,omitempty"`
}

// options validates project billing choices before any category lookup or write.
func (in createInvoiceInput) options(client *freeagent.Client) (fainvoices.CreateOptions, error) {
	var opts fainvoices.CreateOptions
	if err := ids.ValidatePositive("contact_id", in.ContactID); err != nil {
		return opts, err
	}
	if in.IncludeTimeslips != "" || in.IncludeExpenses != "" || in.IncludeEstimates != "" {
		if in.ProjectID == "" {
			return opts, errors.New("project_id is required for project billing")
		}
	} else if len(in.InvoiceItems) == 0 {
		return opts, errors.New("supply invoice_items or a project billing option")
	}
	if err := validateGroupings(in.IncludeTimeslips, in.IncludeExpenses, in.IncludeEstimates); err != nil {
		return opts, err
	}
	if in.IncludeExpenses != "" {
		opts.IncludeExpenses = new(fainvoices.ExpenseGrouping(in.IncludeExpenses))
	}
	if in.IncludeEstimates != "" {
		opts.IncludeEstimates = new(fainvoices.EstimateGrouping(in.IncludeEstimates))
	}
	opts.ContactURL = client.ResourceURL("/contacts/" + in.ContactID)
	opts.DatedOn = in.DatedOn
	opts.DueOn = in.DueOn
	opts.Currency = in.Currency
	opts.ClientContactName = in.ClientContactName
	opts.POReference = in.POReference
	opts.Reference = in.Reference
	opts.Comments = in.Comments
	opts.IncludeTimeslips = in.IncludeTimeslips
	opts.PaymentTermsInDays = in.PaymentTermsInDays
	opts.PaymentTerms = in.PaymentTerms
	opts.PaymentMethods = in.PaymentMethods
	opts.CISRate = in.CISRate
	opts.ECStatus = in.ECStatus
	opts.PlaceOfSupply = in.PlaceOfSupply
	opts.OmitHeader = in.OmitHeader
	opts.ShowProjectName = in.ShowProjectName
	opts.AlwaysShowBICAndIBAN = in.AlwaysShowBICAndIBAN
	opts.SendNewInvoiceEmails = false
	opts.SendReminderEmails = new(false)
	opts.SendThankYouEmails = new(false)
	var err error
	if opts.ProjectURL, err = inputs.URL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return opts, err
	}
	if opts.PropertyURL, err = inputs.URL(client, "property_id", "/properties/", in.PropertyID); err != nil {
		return opts, err
	}
	if opts.BankAccountURL, err = inputs.URL(client, "bank_account_id", "/bank_accounts/", in.BankAccountID); err != nil {
		return opts, err
	}
	if opts.DiscountPercent, err = inputs.Decimal("discount_percent", in.DiscountPercent); err != nil {
		return opts, err
	}
	if opts.ExchangeRate, err = inputs.Decimal("exchange_rate", in.ExchangeRate); err != nil {
		return opts, err
	}
	for i, line := range in.InvoiceItems {
		item, err := line.item(client)
		if err != nil {
			return opts, fmt.Errorf("invoice item %d: %w", i+1, err)
		}
		opts.InvoiceItems = append(opts.InvoiceItems, item)
	}
	return opts, nil
}

// validateGroupings checks project billing choices. An empty grouping is not requested.
func validateGroupings(timeslips, expenses, estimates string) error {
	switch timeslips {
	case "", "billed_grouped_by_single_timeslip", "billed_grouped_by_timeslip", "billed_grouped_by_timeslip_task", "billed_grouped_by_timeslip_date":
	default:
		return errors.New("invalid include_timeslips grouping")
	}
	switch expenses {
	case "", "billed_grouped_by_single_expense", "billed_grouped_by_expense":
	default:
		return errors.New("invalid include_expenses grouping")
	}
	switch estimates {
	case "", "billed_grouped_by_single_estimate", "billed_grouped_by_estimate":
	default:
		return errors.New("invalid include_estimates grouping")
	}
	return nil
}

// registerCreateInvoice creates a draft only. FreeAgent may return just its resource URL.
func registerCreateInvoice(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_invoice"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a draft FreeAgent invoice immediately, using custom lines or project billing. Does not send the invoice or enable automatic emails. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createInvoiceInput) (*mcp.CallToolResult, any, error) {
		opts, err := input.options(client)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		lookup := categoryLookup{}
		for i, line := range input.InvoiceItems {
			if line.CategoryCode == "" {
				continue
			}
			url, err := lookup.resolve(ctx, client, line.CategoryCode)
			if err != nil {
				return nil, nil, fmt.Errorf("invoice item %d: %w", i+1, err)
			}
			opts.InvoiceItems[i].CategoryURL = url
		}
		invoice, err := fainvoices.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"invoice": invoice}, nil
	})
}
