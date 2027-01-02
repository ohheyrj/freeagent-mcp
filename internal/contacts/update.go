package contacts

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facontacts "github.com/ohheyrj/go-freeagent/contacts"
)

// updateContactInput describes a partial update of one contact.
type updateContactInput struct {
	getContactInput
	contactChanges
}

// contactChanges matches facontacts.UpdateOptions field for field so that it
// converts directly. Nil fields stay unchanged.
type contactChanges struct {
	FirstName                       *string                      `json:"first_name,omitempty"`
	LastName                        *string                      `json:"last_name,omitempty"`
	OrganisationName                *string                      `json:"organisation_name,omitempty"`
	Email                           *string                      `json:"email,omitempty"`
	BillingEmail                    *string                      `json:"billing_email,omitempty"`
	PhoneNumber                     *string                      `json:"phone_number,omitempty"`
	Mobile                          *string                      `json:"mobile,omitempty"`
	Address1                        *string                      `json:"address1,omitempty"`
	Address2                        *string                      `json:"address2,omitempty"`
	Address3                        *string                      `json:"address3,omitempty"`
	Town                            *string                      `json:"town,omitempty"`
	Region                          *string                      `json:"region,omitempty" jsonschema:"Region or state."`
	Postcode                        *string                      `json:"postcode,omitempty"`
	Country                         *string                      `json:"country,omitempty" jsonschema:"Country name, for example United Kingdom."`
	UsesContactInvoiceSequence      *bool                        `json:"uses_contact_invoice_sequence,omitempty" jsonschema:"Number invoices separately for this contact."`
	ContactNameOnInvoices           *bool                        `json:"contact_name_on_invoices,omitempty" jsonschema:"Show the contact name as well as the organisation name on invoices."`
	ChargeSalesTax                  *facontacts.SalesTaxMode     `json:"charge_sales_tax,omitempty" jsonschema:"When to charge sales tax on invoices: Auto, Always or Never."`
	SalesTaxRegistrationNumber      *string                      `json:"sales_tax_registration_number,omitempty"`
	Status                          *facontacts.Status           `json:"status,omitempty" jsonschema:"Active or Hidden."`
	DefaultPaymentTermsInDays       *int                         `json:"default_payment_terms_in_days,omitempty" jsonschema:"Whole number of days, zero or more."`
	Locale                          *string                      `json:"locale,omitempty" jsonschema:"Invoice and estimate language code, for example en or fr."`
	IsCISSubcontractor              *bool                        `json:"is_cis_subcontractor,omitempty" jsonschema:"Requires CIS for Contractors to be enabled."`
	CISDeductionRate                *facontacts.CISDeductionRate `json:"cis_deduction_rate,omitempty" jsonschema:"cis_gross, cis_standard or cis_higher."`
	UniqueTaxReference              *string                      `json:"unique_tax_reference,omitempty" jsonschema:"Exactly 10 digits."`
	SubcontractorVerificationNumber *string                      `json:"subcontractor_verification_number,omitempty" jsonschema:"V followed by 10 digits and up to two letters."`
}

// registerUpdateContact adds update_contact. The SDK rejects an update with no fields.
func registerUpdateContact(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_contact"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent contact immediately. Supply at least one field to change. Omitted fields stay unchanged and an empty string clears a free-text field.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateContactInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("contact_id", input.ContactID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := facontacts.Update(ctx, client, input.ContactID, facontacts.UpdateOptions(input.contactChanges)); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "contact_id": input.ContactID}, nil
	})
}
