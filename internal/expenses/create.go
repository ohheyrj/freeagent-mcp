package expenses

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/dates"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faexpenses "github.com/ohheyrj/go-freeagent/expenses"
)

var grossValuePattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// Keep data a string in the MCP schema: the SDK's []byte would infer an array.
type receiptInput struct {
	Data        string `json:"data" jsonschema:"Base64-encoded receipt contents (maximum 5000000 decoded bytes)."`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type" jsonschema:"Use image/png, image/x-png, image/jpeg, image/jpg, image/gif or application/x-pdf."`
	Description string `json:"description,omitempty"`
}

// attachment decodes the receipt for the SDK, which checks its size and type.
// A nil receipt returns nil.
func (in *receiptInput) attachment() (*faexpenses.ExpenseAttachment, error) {
	if in == nil {
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(in.Data)
	if err != nil {
		return nil, errors.New("attachment.data must be valid base64")
	}
	return &faexpenses.ExpenseAttachment{
		Data: data, FileName: in.FileName, ContentType: in.ContentType, Description: in.Description,
	}, nil
}

type createExpenseInput struct {
	UserID       string        `json:"user_id"`
	CategoryCode string        `json:"category_code"`
	DatedOn      string        `json:"dated_on"`
	Description  string        `json:"description"`
	GrossValue   string        `json:"gross_value" jsonschema:"Signed decimal string. Use a negative amount for a payment to the claimant and a positive amount for a refund from them."`
	Currency     string        `json:"currency,omitempty"`
	ProjectID    string        `json:"project_id,omitempty"`
	ReceiptRef   string        `json:"receipt_reference,omitempty"`
	Attachment   *receiptInput `json:"attachment,omitempty"`

	Recurring        string `json:"recurring,omitempty" jsonschema:"Frequency: Weekly, Two Weekly, Four Weekly, Two Monthly, Quarterly, Biannually, Annually or 2-Yearly. Omit for a one-off expense."`
	NextRecursOn     string `json:"next_recurs_on,omitempty" jsonschema:"Next occurrence in YYYY-MM-DD format. Requires recurring."`
	RecurringEndDate string `json:"recurring_end_date,omitempty" jsonschema:"Stop date in YYYY-MM-DD format. Requires recurring."`
}

// applyRecurrence validates the schedule before changing the expense options.
func (in createExpenseInput) applyRecurrence(opts *faexpenses.CreateOptions) error {
	switch in.Recurring {
	case "":
		if in.NextRecursOn != "" || in.RecurringEndDate != "" {
			return errors.New("recurring is required with next_recurs_on or recurring_end_date")
		}
	case "Weekly", "Two Weekly", "Four Weekly", "Two Monthly", "Quarterly", "Biannually", "Annually", "2-Yearly":
	default:
		return fmt.Errorf("unsupported recurring frequency %q", in.Recurring)
	}
	if in.NextRecursOn != "" {
		if err := dates.Validate("next_recurs_on", in.NextRecursOn); err != nil {
			return err
		}
	}
	if in.RecurringEndDate != "" {
		if err := dates.Validate("recurring_end_date", in.RecurringEndDate); err != nil {
			return err
		}
		if in.NextRecursOn > in.RecurringEndDate {
			return errors.New("next_recurs_on must be on or before recurring_end_date")
		}
	}
	opts.Recurring = in.Recurring
	opts.NextRecursOn = in.NextRecursOn
	opts.RecurringEndDate = in.RecurringEndDate
	return nil
}

// registerCreateExpense adds create_expense for one-off and recurring expenses.
// It resolves the supplied nominal code before submitting the expense.
func registerCreateExpense(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_expense"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a one-off or recurring FreeAgent expense with an optional receipt.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createExpenseInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("user_id", input.UserID); err != nil {
			return nil, nil, err
		}
		if err := dates.Validate("dated_on", input.DatedOn); err != nil {
			return nil, nil, err
		}
		if !grossValuePattern.MatchString(input.GrossValue) {
			return nil, nil, errors.New("gross_value must be a decimal amount")
		}
		code := strings.TrimSpace(input.CategoryCode)
		if code == "" || strings.TrimSpace(input.Description) == "" {
			return nil, nil, errors.New("category_code and description must not be blank")
		}

		opts := faexpenses.CreateOptions{
			ExpenseFields: faexpenses.ExpenseFields{
				UserURL:          client.ResourceURL("/users/" + input.UserID),
				DatedOn:          input.DatedOn,
				Description:      input.Description,
				GrossValue:       json.Number(input.GrossValue),
				Currency:         input.Currency,
				ReceiptReference: input.ReceiptRef,
			},
		}
		var err error
		if opts.Attachment, err = input.Attachment.attachment(); err != nil {
			return nil, nil, err
		}
		if input.ProjectID != "" {
			if err := ids.ValidatePositive("project_id", input.ProjectID); err != nil {
				return nil, nil, err
			}
			opts.ProjectURL = client.ResourceURL("/projects/" + input.ProjectID)
		}
		if err := input.applyRecurrence(&opts); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		categoryURL, err := categories.ResolveURL(ctx, client, code)
		if err != nil {
			return nil, nil, err
		}
		opts.CategoryURL = categoryURL
		expense, err := faexpenses.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"expense": expense}, nil
	})
}
