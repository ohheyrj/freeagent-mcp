package contacts

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facontacts "github.com/ohheyrj/go-freeagent/contacts"
)

// createContactInput matches facontacts.CreateOptions field for field so that it converts directly.
type createContactInput struct {
	FirstName                       string                      `json:"first_name,omitempty" jsonschema:"Required with last_name unless organisation_name is given."`
	LastName                        string                      `json:"last_name,omitempty" jsonschema:"Required with first_name unless organisation_name is given."`
	OrganisationName                string                      `json:"organisation_name,omitempty" jsonschema:"Required unless first_name and last_name are both given."`
	Email                           string                      `json:"email,omitempty"`
	BillingEmail                    string                      `json:"billing_email,omitempty"`
	PhoneNumber                     string                      `json:"phone_number,omitempty"`
	Mobile                          string                      `json:"mobile,omitempty"`
	Address1                        string                      `json:"address1,omitempty"`
	Address2                        string                      `json:"address2,omitempty"`
	Address3                        string                      `json:"address3,omitempty"`
	Town                            string                      `json:"town,omitempty"`
	Region                          string                      `json:"region,omitempty" jsonschema:"Region or state."`
	Postcode                        string                      `json:"postcode,omitempty"`
	Country                         string                      `json:"country,omitempty" jsonschema:"Country name, for example United Kingdom."`
	UsesContactInvoiceSequence      *bool                       `json:"uses_contact_invoice_sequence,omitempty" jsonschema:"Number invoices separately for this contact."`
	ContactNameOnInvoices           *bool                       `json:"contact_name_on_invoices,omitempty" jsonschema:"Show the contact name as well as the organisation name on invoices."`
	ChargeSalesTax                  facontacts.SalesTaxMode     `json:"charge_sales_tax,omitempty" jsonschema:"When to charge sales tax on invoices: Auto, Always or Never."`
	SalesTaxRegistrationNumber      string                      `json:"sales_tax_registration_number,omitempty"`
	Status                          facontacts.Status           `json:"status,omitempty" jsonschema:"Active or Hidden."`
	DefaultPaymentTermsInDays       *int                        `json:"default_payment_terms_in_days,omitempty" jsonschema:"Whole number of days, zero or more."`
	Locale                          string                      `json:"locale,omitempty" jsonschema:"Invoice and estimate language code, for example en or fr."`
	IsCISSubcontractor              *bool                       `json:"is_cis_subcontractor,omitempty" jsonschema:"Requires CIS for Contractors to be enabled. If true, cis_deduction_rate is required."`
	CISDeductionRate                facontacts.CISDeductionRate `json:"cis_deduction_rate,omitempty" jsonschema:"cis_gross, cis_standard or cis_higher."`
	UniqueTaxReference              string                      `json:"unique_tax_reference,omitempty" jsonschema:"Exactly 10 digits."`
	SubcontractorVerificationNumber string                      `json:"subcontractor_verification_number,omitempty" jsonschema:"V followed by 10 digits and up to two letters."`
}

// registerCreateContact adds create_contact. FreeAgent may return only the new contact's URL.
func registerCreateContact(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_contact"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a FreeAgent contact. Takes effect immediately. Supply organisation_name or both first_name and last_name.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createContactInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		contact, err := facontacts.Create(ctx, client, facontacts.CreateOptions(input))
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"contact": contact}, nil
	})
}
