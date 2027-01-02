package creditnotes

import (
	"freeagent-mcp/internal/inputs"

	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

// creditNoteFields holds optional details shared by creation and partial updates.
// Pointers preserve explicit false and empty strings in updates.
type creditNoteFields struct {
	DueOn             *string `json:"due_on,omitempty" jsonschema:"Explicit due date in YYYY-MM-DD format."`
	ProjectID         *string `json:"project_id,omitempty" jsonschema:"Numeric project ID."`
	PropertyID        *string `json:"property_id,omitempty" jsonschema:"Numeric property ID. Only for unincorporated landlords."`
	Currency          *string `json:"currency,omitempty" jsonschema:"Currency code such as GBP."`
	ClientContactName *string `json:"client_contact_name,omitempty"`
	POReference       *string `json:"po_reference,omitempty"`
	Reference         *string `json:"reference,omitempty" jsonschema:"Credit note reference. Omit when creating to let FreeAgent choose it."`
	Comments          *string `json:"comments,omitempty"`
	PaymentTerms      *string `json:"payment_terms,omitempty"`
	BankAccountID     *string `json:"bank_account_id,omitempty" jsonschema:"FreeAgent account ID, not an account number."`
	DiscountPercent   *string `json:"discount_percent,omitempty" jsonschema:"Decimal percentage as a string, for example 5.5."`
	ExchangeRate      *string `json:"exchange_rate,omitempty" jsonschema:"Exchange rate as a decimal string."`
	CISRate           *string `json:"cis_rate,omitempty" jsonschema:"Construction Industry Scheme band name."`
	ECStatus          *string `json:"ec_status,omitempty" jsonschema:"UK/Non-EC, EC Goods, EC Services, Reverse Charge or EC VAT MOSS."`
	PlaceOfSupply     *string `json:"place_of_supply,omitempty"`
	OmitHeader        *bool   `json:"omit_header,omitempty"`
	ShowProjectName   *bool   `json:"show_project_name,omitempty"`
}

// options validates shared fields and keeps omitted values nil.
func (in creditNoteFields) options(client *freeagent.Client) (facreditnotes.UpdateOptions, error) {
	opts := facreditnotes.UpdateOptions{
		DueOn:             in.DueOn,
		Currency:          in.Currency,
		ClientContactName: in.ClientContactName,
		POReference:       in.POReference,
		Reference:         in.Reference,
		Comments:          in.Comments,
		PaymentTerms:      in.PaymentTerms,
		CISRate:           in.CISRate,
		ECStatus:          in.ECStatus,
		PlaceOfSupply:     in.PlaceOfSupply,
		OmitHeader:        in.OmitHeader,
		ShowProjectName:   in.ShowProjectName,
	}
	var err error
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
	opts.ExchangeRate, err = inputs.OptionalDecimal("exchange_rate", in.ExchangeRate)
	return opts, err
}

// value converts an optional field to its zero value when building a create request.
func value[T any](p *T) T {
	if p != nil {
		return *p
	}
	var zero T
	return zero
}
