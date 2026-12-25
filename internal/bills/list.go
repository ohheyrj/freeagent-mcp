package bills

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabills "github.com/ohheyrj/go-freeagent/bills"

	"freeagent-mcp/internal/dates"
	"freeagent-mcp/internal/ids"
)

// listInput filters supplier bills. Its zero value lists all bills without nested lines.
type listInput struct {
	View            string `json:"view,omitempty" jsonschema:"Filter bills by all, open, overdue, open_or_overdue, open_or_overdue_payments, open_or_overdue_refunds, paid, recurring, hire_purchase or cis. Defaults to all."`
	FromDate        string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate          string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	UpdatedSince    string `json:"updated_since,omitempty" jsonschema:"Only return bills updated since this RFC 3339 timestamp, e.g. 2026-12-01T09:00:00Z."`
	NestedBillItems bool   `json:"nested_bill_items,omitempty" jsonschema:"Include individual line items in each bill. Defaults to false."`
	ContactID       string `json:"contact_id,omitempty" jsonschema:"Numeric supplier contact ID returned by list_contacts."`
	ProjectID       string `json:"project_id,omitempty" jsonschema:"Numeric project ID returned by list_projects."`
}

// registerListBills registers a tool that lists supplier bills with optional filters and nested items.
func registerListBills(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_bills"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List supplier bills in FreeAgent, optionally filtered by status, date range, contact or project. Can include individual bill items.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}
		if input.UpdatedSince != "" {
			if _, err := time.Parse(time.RFC3339, input.UpdatedSince); err != nil {
				return nil, nil, fmt.Errorf("updated_since must be a valid RFC 3339 timestamp: %w", err)
			}
		}
		if input.ContactID != "" {
			if err := ids.ValidatePositive("contact_id", input.ContactID); err != nil {
				return nil, nil, err
			}
		}

		if input.ProjectID != "" {
			if err := ids.ValidatePositive("project_id", input.ProjectID); err != nil {
				return nil, nil, err
			}
		}

		opts := fabills.ListOptions{
			View:            input.View,
			FromDate:        input.FromDate,
			ToDate:          input.ToDate,
			UpdatedSince:    input.UpdatedSince,
			NestedBillItems: input.NestedBillItems,
			ContactID:       input.ContactID,
			ProjectID:       input.ProjectID,
		}

		mu.Lock()
		defer mu.Unlock()
		result, err := fabills.List(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"bills": result}, nil
	})
}
