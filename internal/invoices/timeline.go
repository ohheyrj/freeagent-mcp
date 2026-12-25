package invoices

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// registerGetInvoiceTimeline adds the read-only get_invoice_timeline tool to server.
func registerGetInvoiceTimeline(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_invoice_timeline"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's invoice timeline, including invoice references, event descriptions, dates and amounts.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.GetTimeline(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"timeline_items": result}, nil
	})
}
