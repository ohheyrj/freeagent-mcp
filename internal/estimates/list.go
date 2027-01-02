package estimates

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"freeagent-mcp/internal/dates"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// listInput filters estimates. Its zero value lists all estimates without items.
type listInput struct {
	View                string `json:"view,omitempty" jsonschema:"all, recent, draft, non_draft, sent, approved, rejected or invoiced. Defaults to all."`
	FromDate            string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate              string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	UpdatedSince        string `json:"updated_since,omitempty" jsonschema:"Only return estimates updated since this RFC 3339 timestamp, e.g. 2026-12-01T09:00:00Z."`
	NestedEstimateItems bool   `json:"nested_estimate_items,omitempty" jsonschema:"Include line items in each estimate. Defaults to false."`
	ContactID           string `json:"contact_id,omitempty" jsonschema:"Numeric contact ID from list_contacts."`
	ProjectID           string `json:"project_id,omitempty" jsonschema:"Numeric project ID from list_projects."`
	InvoiceID           string `json:"invoice_id,omitempty" jsonschema:"Numeric invoice ID from list_invoices."`
}

// registerListEstimates adds the read-only list_estimates tool.
func registerListEstimates(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_estimates"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent estimates, quotes and proposals, optionally filtered by status, date, contact, project or invoice.",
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
		for _, filter := range []struct{ field, id string }{
			{"contact_id", input.ContactID}, {"project_id", input.ProjectID}, {"invoice_id", input.InvoiceID},
		} {
			if filter.id != "" {
				if err := ids.ValidatePositive(filter.field, filter.id); err != nil {
					return nil, nil, err
				}
			}
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := faestimates.List(ctx, client, faestimates.ListOptions(input))
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"estimates": result}, nil
	})
}
