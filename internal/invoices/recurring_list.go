package invoices

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// listRecurringInput filters recurring invoices by status and contact.
type listRecurringInput struct {
	View      string `json:"view,omitempty" jsonschema:"Filter recurring invoices by draft, active or inactive. Omit to use FreeAgent's default view."`
	ContactID string `json:"contact_id,omitempty" jsonschema:"Numeric contact ID returned by list_contacts."`
}

// registerListRecurringInvoices adds the read-only list_recurring_invoices tool to server.
func registerListRecurringInvoices(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_recurring_invoices"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List recurring invoices in FreeAgent, optionally filtered by status and contact.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listRecurringInput) (*mcp.CallToolResult, any, error) {
		if input.ContactID != "" {
			if err := ids.ValidatePositive("contact_id", input.ContactID); err != nil {
				return nil, nil, err
			}
		}

		opts := fainvoices.ListRecurringOptions{
			View:      input.View,
			ContactID: input.ContactID,
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.ListRecurring(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"recurring_invoices": result}, nil
	})
}
