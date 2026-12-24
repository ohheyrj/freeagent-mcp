package invoices

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

type listInput struct {
	View string `json:"view,omitempty" jsonschema:"Invoice filter such as open, overdue, paid or last_3_months. Defaults to all."`
}

func registerListInvoices(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_invoices",
		Description: "List FreeAgent invoices. Use a view to narrow the results",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.List(ctx, client, fainvoices.ListOptions{View: input.View})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_invoices", "outcome", "success")

		return nil, map[string]any{"invoices": result}, nil
	})
}
