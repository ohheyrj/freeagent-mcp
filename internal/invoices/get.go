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

type getInput struct {
	InvoiceID string `json:"invoice_id" jsonschema:"Numeric ID from the end of the invoice URL returned by list_invoices. Not the invoice reference."`
}

func registerGetInvoice(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_invoice"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent invoice.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.Get(ctx, client, input.InvoiceID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"invoice": result}, nil
	})
}
