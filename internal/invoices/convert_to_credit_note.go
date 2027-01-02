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

// registerConvertInvoiceToCreditNote adds convert_invoice_to_credit_note.
func registerConvertInvoiceToCreditNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "convert_invoice_to_credit_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Convert a draft FreeAgent invoice with a negative total to a credit note immediately. Returns the credit note. Does not send it.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		creditNote, err := fainvoices.ConvertToCreditNote(ctx, client, input.InvoiceID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_note": creditNote}, nil
	})
}
