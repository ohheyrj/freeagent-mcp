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

// registerDuplicateInvoice adds duplicate_invoice. FreeAgent may return just the new invoice's URL.
func registerDuplicateInvoice(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "duplicate_invoice"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Duplicate a FreeAgent invoice immediately. Creates a new draft dated today with the next invoice reference. Does not send the invoice. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		invoice, err := fainvoices.Duplicate(ctx, client, input.InvoiceID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"invoice": invoice}, nil
	})
}
