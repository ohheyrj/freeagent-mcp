package bills

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/ohheyrj/go-freeagent"
	fabills "github.com/ohheyrj/go-freeagent/bills"

	"freeagent-mcp/internal/ids"
)

// billFields holds optional bill details. Pointers preserve explicit false and empty strings during partial updates.
type billFields struct {
	PaymentReference       *string          `json:"payment_reference,omitempty" jsonschema:"Up to 18 letters, numbers or spaces."`
	Currency               *string          `json:"currency,omitempty"`
	ExchangeRate           *string          `json:"exchange_rate,omitempty" jsonschema:"Decimal string."`
	InputTotalValuesIncTax *bool            `json:"input_total_values_inc_tax,omitempty"`
	IsPaidByHirePurchase   *bool            `json:"is_paid_by_hire_purchase,omitempty"`
	ECStatus               *string          `json:"ec_status,omitempty"`
	Comments               *string          `json:"comments,omitempty"`
	ProjectID              *string          `json:"project_id,omitempty"`
	PropertyID             *string          `json:"property_id,omitempty"`
	RebillType             *string          `json:"rebill_type,omitempty" jsonschema:"cost, markup or price. markup and price require rebill_factor."`
	RebillFactor           *string          `json:"rebill_factor,omitempty" jsonschema:"Decimal string."`
	Recurring              *string          `json:"recurring,omitempty" jsonschema:"Bill recurrence frequency."`
	RecurringEndDate       *string          `json:"recurring_end_date,omitempty" jsonschema:"YYYY-MM-DD."`
	Attachment             *attachmentInput `json:"attachment,omitempty"`
}

// attachmentInput carries a base64 document in the MCP request. The SDK expects raw bytes.
type attachmentInput struct {
	Data        string `json:"data" jsonschema:"Base64 file contents, maximum 5000000 decoded bytes."`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type" jsonschema:"image/png, image/x-png, image/jpeg, image/jpg, image/gif or application/x-pdf."`
	Description string `json:"description,omitempty"`
}

// value converts an optional field to its zero value when building a create request.
func value[T any](p *T) T {
	if p != nil {
		return *p
	}
	var zero T
	return zero
}

var decimal = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// number validates an optional decimal without rounding it through a float.
func number(field string, s *string) (*json.Number, error) {
	if s == nil {
		return nil, nil
	}
	if !decimal.MatchString(*s) {
		return nil, fmt.Errorf("%s must be a decimal string", field)
	}
	return new(json.Number(*s)), nil
}

// resourceURL expands a supplied numeric ID using the configured FreeAgent environment.
func resourceURL(client *freeagent.Client, field, path string, id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}
	if err := ids.ValidatePositive(field, *id); err != nil {
		return nil, err
	}
	return new(client.ResourceURL(path + *id)), nil
}

// options validates shared fields and preserves omitted values for partial updates.
func (in billFields) options(client *freeagent.Client) (fabills.UpdateOptions, error) {
	opts := fabills.UpdateOptions{
		PaymentReference:       in.PaymentReference,
		Currency:               in.Currency,
		InputTotalValuesIncTax: in.InputTotalValuesIncTax,
		IsPaidByHirePurchase:   in.IsPaidByHirePurchase,
		ECStatus:               in.ECStatus,
		Comments:               in.Comments,
		RebillType:             in.RebillType,
		Recurring:              in.Recurring,
		RecurringEndDate:       in.RecurringEndDate,
	}
	var err error
	if opts.Project, err = resourceURL(client, "project_id", "/projects/", in.ProjectID); err != nil {
		return opts, err
	}
	if opts.PropertyURL, err = resourceURL(client, "property_id", "/properties/", in.PropertyID); err != nil {
		return opts, err
	}
	if opts.ExchangeRate, err = number("exchange_rate", in.ExchangeRate); err != nil {
		return opts, err
	}
	if opts.RebillFactor, err = number("rebill_factor", in.RebillFactor); err != nil {
		return opts, err
	}
	if a := in.Attachment; a != nil {
		if len(a.Data) > base64.StdEncoding.EncodedLen(5_000_000) {
			return opts, errors.New("bill attachment exceeds the 5 MB limit")
		}
		data, err := base64.StdEncoding.DecodeString(a.Data)
		if err != nil {
			return opts, errors.New("attachment.data must be valid base64")
		}
		opts.Attachment = &fabills.BillAttachment{Data: data,
			FileName:    a.FileName,
			ContentType: a.ContentType,
			Description: a.Description}
	}
	return opts, nil
}
